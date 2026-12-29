package guilan

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/ogudf/guilan/antibot"
	"github.com/ogudf/guilan/auth"
	mcnet "github.com/ogudf/guilan/net"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/world"
)

// Accounts turns on logins and skins: original players are verified by Mojang,
// the others register and log in inside a separate room before playing.
type Accounts struct {
	DB     auth.DBConfig
	Mojang auth.MojangConfig // zero = the official endpoints
	Online bool              // verify original nicks with Mojang
	// Room is where players log in; nil = a flat world. It must be a new
	// world on every Start.
	Room *world.World

	// The callbacks below are optional.

	// Admitted runs when a player held back (login or falling check) may
	// play, right before moving to the default world. Goroutine of the
	// player's world.
	Admitted func(*server.Player)
	// PasswordInvite reports that an original player should be offered a
	// password, or no longer. Coordinator.
	PasswordInvite func(id protocol.UUID, show bool)
	// CanChangeSkin refuses skin changes, such as during a match.
	CanChangeSkin func(*server.Player) bool
}

const loginWorld, verifyWorld = "login", "verify"

type gateKey struct{}
type registeredKey struct{}
type enteredKey struct{}

// InLogin reports the login room.
func InLogin(w *server.World) bool { return w != nil && strings.HasSuffix(w.Name(), ":"+loginWorld) }

// InVerify reports the room of the falling check.
func InVerify(w *server.World) bool { return w != nil && strings.HasSuffix(w.Name(), ":"+verifyWorld) }

// LoginState of a player: pending is true until it has logged in; registered
// and remaining describe a pending one.
func LoginState(p *server.Player) (pending, registered bool, remaining time.Duration) {
	g, _ := p.Value(gateKey{}).(*auth.Gate)
	if g == nil {
		return false, false, 0
	}
	registered, _ = p.Value(registeredKey{}).(bool)
	return true, registered, g.Remaining()
}

type accounts struct {
	cfg      Accounts
	store    *auth.Store
	accounts *auth.Accounts
	skins    *auth.Skins
}

func (h *Host) openAccounts(cfg Accounts) mcnet.Authenticator {
	mojang := auth.NewMojang(cfg.Mojang)
	store := auth.OpenStore(cfg.DB, h.log)
	h.accounts = &accounts{cfg: cfg, store: store, accounts: auth.NewAccounts(store, mojang, h.log), skins: auth.NewSkins(mojang, h.log)}
	if cfg.Online {
		return auth.NewAuthenticator(mojang, store, h.log)
	}
	return mcnet.Offline{}
}

// rooms creates the worlds of the guilan, after the game's own.
func (h *Host) rooms() error {
	if h.accounts != nil {
		room := h.accounts.cfg.Room
		if room == nil {
			room = world.NewFlat(8, 64)
		}
		if _, err := h.addRoom(loginWorld, room, &h.login); err != nil {
			return err
		}
	}
	if h.Guard != nil {
		if _, err := h.addRoom(verifyWorld, newVerifyWorld(), &h.verify); err != nil {
			return err
		}
	}
	return nil
}

func (h *Host) addRoom(name string, blocks *world.World, to **server.World) (*server.World, error) {
	w, err := h.Server.NewWorld(name, blocks)
	*to = w
	return w, err
}

// admission holds players back until they pass the falling check and log in.
// It runs before Setup.
func (h *Host) admission() {
	hooks := &h.Server.Hooks
	hooks.PreJoin = append(hooks.PreJoin, func(e *server.JoinEvent) {
		p := e.Player
		if p.Virtual() {
			return
		}
		if p.Resumed() { // checked and logged in by the previous process
			if h.Guard != nil {
				h.Guard.Verified(addrOf(p))
			}
			return
		}
		switch {
		case h.Guard != nil && (p.Passport().Verify || h.Guard.NeedsVerification(addrOf(p))):
			e.World, e.Restricted = h.verify, true // lifted on arrival
		case h.accounts != nil && !p.Online():
			p.SetValue(gateKey{}, h.accounts.accounts.Gate(p.Name()))
			e.World, e.Restricted, e.Allowed = h.login, true, []string{"login", "registrar"}
		}
	})
	hooks.EnterWorld = append(hooks.EnterWorld, h.entered)
	hooks.Tick = append(hooks.Tick, func(w *server.World) {
		for _, p := range w.Players() {
			switch w {
			case h.verify:
				if g := watch(p); g != nil && g.verifier != nil && time.Since(g.since) > verifyTimeout {
					p.Kick(protocol.C("red", "Verificação expirada. Tente entrar novamente."))
				}
			case h.login:
				if pending, _, left := LoginState(p); pending && left == 0 {
					p.Kick(protocol.C("red", "Tempo de login esgotado."))
				}
			}
		}
	})
}

func (h *Host) entered(p *server.Player, w *server.World) {
	switch {
	case h.isLogin() && w == h.Server.DefaultWorld() && !p.Virtual() && !p.Restricted():
		h.forward(p) // done here
	case w == h.verify:
		p.SetRestricted(false)
		if g := watch(p); g != nil {
			g.verifier, g.since = &antibot.Verifier{}, time.Now()
		}
	case w == h.login:
		if gate, _ := p.Value(gateKey{}).(*auth.Gate); gate != nil {
			p.Async(func(ctx context.Context) func() {
				msg := gate.Prompt(ctx)
				return func() {
					p.SetValue(registeredKey{}, strings.Contains(msg.Plain(), "/login"))
					p.Title(protocol.C("gold", "Faça login"), msg, 10, 100, 20)
					p.Message(msg)
				}
			})
		}
	case h.accounts != nil && w == h.Server.DefaultWorld() && !p.Virtual() && p.Value(enteredKey{}) == nil:
		p.SetValue(enteredKey{}, true)
		h.arrived(p)
	}
}

// arrived runs once per session, when an authenticated player first reaches the
// default world: password invitation and automatic skin.
func (h *Host) arrived(p *server.Player) {
	a := h.accounts
	name, own, id := p.Name(), p.Properties(), p.ID()
	if p.Online() {
		if a.cfg.PasswordInvite == nil {
			return
		}
		profile := mcnet.Profile{Name: name, UUID: id, Properties: own, Online: true}
		p.Async(func(ctx context.Context) func() {
			invite, err := a.accounts.Invite(ctx, profile)
			if err == nil && invite {
				h.Server.Post(func() { a.cfg.PasswordInvite(id, true) })
			}
			return nil
		})
		return
	}
	p.Async(func(ctx context.Context) func() {
		props := a.skins.Resolve(ctx, name, own)
		if len(props) == 0 || len(own) > 0 && props[0].Value == own[0].Value {
			return nil
		}
		return func() {
			if a.canChangeSkin(p) {
				p.SetSkin(props)
			}
		}
	})
}

func (a *accounts) canChangeSkin(p *server.Player) bool {
	return a.cfg.CanChangeSkin == nil || a.cfg.CanChangeSkin(p)
}

// verified releases a player from the falling check. World goroutine.
func (h *Host) verified(p *server.Player) {
	if h.accounts != nil && !p.Online() {
		p.SetValue(gateKey{}, h.accounts.accounts.Gate(p.Name()))
		p.SetRestricted(true, "login", "registrar")
		p.Teleport(h.login, h.login.Blocks.Spawn)
		return
	}
	h.admit(p)
}

// admit moves a player that was held back to the default world. World goroutine
// of the player.
func (h *Host) admit(p *server.Player) {
	p.SetRestricted(false)
	p.SetValue(gateKey{}, (*auth.Gate)(nil))
	if h.accounts != nil && h.accounts.cfg.Admitted != nil {
		h.accounts.cfg.Admitted(p)
	}
	def := h.Server.DefaultWorld()
	p.Teleport(def, def.Blocks.Spawn)
}

func (h *Host) isLogin() bool { return h.cfg.LoginServer != "" && h.cfg.Name == h.cfg.LoginServer }

// route sends to the login server whoever still has something to prove. It runs
// on the connection's goroutine.
func (h *Host) route(p *server.Player) (*server.Server, server.Passport) {
	if p.Resumed() {
		return nil, server.Passport{}
	}
	verify := h.Guard != nil && h.Guard.NeedsVerification(addrOf(p))
	if !verify && (h.accounts == nil || p.Online()) {
		return nil, server.Passport{}
	}
	login := h.cfg.Group.Host(h.cfg.LoginServer)
	if login == nil {
		return nil, server.Passport{}
	}
	return login.Server, server.Passport{Home: h.cfg.Name, Verify: verify}
}

// forward takes a player that passed the login server to where it was going.
// World goroutine of the player.
func (h *Host) forward(p *server.Player) {
	home := p.Passport().Home
	if home == "" {
		home = h.cfg.LoginHome
	}
	p.Passport().Verify = false
	var err error
	to := h.cfg.Group.Host(home)
	if to == nil { // turned off meanwhile
		to = h.cfg.Group.Host(h.cfg.LoginHome)
	}
	if to == nil {
		err = errors.New("Esse servidor está fora do ar. Tente daqui a pouco.")
	} else {
		err = p.MoveTo(to.Server)
	}
	if err != nil {
		p.Kick(red(err.Error()))
	}
}

func red(s string) protocol.Text { return protocol.C("red", s) }

// accountCommands registers /login, /registrar, /senha and /skin.
func (h *Host) accountCommands() {
	reg := h.Server.Commands.Register
	for _, c := range [][2]string{{"login", "Entrar na conta"}, {"registrar", "Criar uma senha"}, {"senha", "Trocar a senha"}} {
		reg(server.Command{Name: c[0], Help: c[1], Secret: true, Run: func(cc *server.CommandContext) { h.account(cc, c[0]) }})
	}
	reg(server.Command{Name: "skin", Help: "Muda a skin: /skin <nick|reset|atualizar>", Run: h.skin})
}

// account runs /login, /registrar and /senha. The line holds a password and is
// never logged.
func (h *Host) account(c *server.CommandContext, name string) {
	p := c.Player
	if p == nil {
		c.Reply(red("Só jogadores."))
		return
	}
	a := h.accounts
	line := "/" + name + " " + c.Line
	gate, _ := p.Value(gateKey{}).(*auth.Gate)
	switch {
	case gate != nil:
		args := c.Args
		if name == "registrar" && len(args) == 2 && args[0] == args[1] && h.Guard != nil && !h.Guard.Register(addrOf(p)) {
			p.Message(red("Muitos registros deste endereço. Tente mais tarde."))
			return
		}
		p.Async(func(ctx context.Context) func() {
			r := gate.Command(ctx, line)
			return func() {
				if r.Kick {
					p.Kick(r.Message)
					return
				}
				if r.Message.Plain() != "" {
					p.Message(r.Message)
				}
				if r.Authenticated && p.Restricted() {
					h.admit(p)
				}
			}
		})
	case p.Online() && name != "login":
		profile := mcnet.Profile{Name: p.Name(), UUID: p.ID(), Properties: p.Properties(), Online: true}
		p.Async(func(ctx context.Context) func() {
			r := a.accounts.Owner(ctx, profile, line)
			return func() {
				p.Message(r.Message)
				if r.Registered && a.cfg.PasswordInvite != nil {
					h.Server.Post(func() { a.cfg.PasswordInvite(profile.UUID, false) })
				}
			}
		})
	default:
		p.Message(red("Você já está conectado."))
	}
}

func (h *Host) skin(c *server.CommandContext) {
	a, p := h.accounts, c.Player
	switch {
	case p == nil:
		c.Reply(red("Só jogadores."))
	case !a.canChangeSkin(p):
		c.Reply(red("Não é possível trocar de skin agora."))
	case len(c.Args) != 1:
		c.Reply(red("Uso: /skin <nick|reset|atualizar>"))
	default:
		name, own, arg := p.Name(), p.Properties(), c.Args[0]
		p.Async(func(ctx context.Context) func() {
			r := a.skins.Command(ctx, name, own, arg)
			return func() {
				p.Message(r.Message)
				if r.Apply && a.canChangeSkin(p) {
					p.SetSkin(r.Properties)
				}
			}
		})
	}
}

// AccountsReady is closed once the account database answers; nil without
// accounts.
func (h *Host) AccountsReady() <-chan struct{} {
	if h.accounts == nil {
		return nil
	}
	return h.accounts.store.Ready()
}

// DB is the account database, for what the game persists next to the accounts;
// nil without accounts or until AccountsReady is closed.
func (h *Host) DB() *gorm.DB {
	if h.accounts == nil {
		return nil
	}
	return h.accounts.store.DB()
}
