// Package guilan runs a Minecraft server for a game built on it.
//
// The guilan (the packages below guilan/) knows nothing about any game. A game
// receives the *server.Server in Config.Setup, where it builds worlds with
// NewWorld, extends behaviour through Hooks and registers Commands. See
// cmd/guilan for the smallest complete server.
package guilan

import (
	"context"
	"errors"
	"log/slog"
	"net/netip"
	"time"

	"github.com/ogudf/guilan/antibot"
	"github.com/ogudf/guilan/anticheat"
	"github.com/ogudf/guilan/auth"
	"github.com/ogudf/guilan/containers"
	"github.com/ogudf/guilan/drops"
	"github.com/ogudf/guilan/edit"
	"github.com/ogudf/guilan/moderation"
	mcnet "github.com/ogudf/guilan/net"
	"github.com/ogudf/guilan/plugin"
	"github.com/ogudf/guilan/protocol"
	_ "github.com/ogudf/guilan/protocol/all" // every client version
	"github.com/ogudf/guilan/server"
)

// Config describes a server to start.
type Config struct {
	Addr string // TCP address, such as ":25565"
	// ReusePort lets a newer process take over the port; see Host.Drain.
	ReusePort bool
	// Server configures the game loop. Threads and Log are filled in when unset.
	Server server.Options
	// Net is read on every connection and ping; nil uses the zero Options.
	Net func() mcnet.Options
	// Containers makes chests, furnaces, hoppers and the player's own
	// inventory work.
	Containers bool
	// Group and Name let players move between servers of this process, with
	// Links.
	Group *Group
	Name  string
	Links []Link
	// LoginServer names the server of Group where players log in and pass the
	// falling check: whoever needs it is sent there on arrival, and back once
	// done. While it is not running, this server does it itself. The server of
	// that Name is the login server, and sends to LoginHome whoever connected
	// to it directly.
	LoginServer, LoginHome string
	// Fallback names the server of Group that takes the players of this one
	// when it is turned off while the process stays up.
	Fallback string
	// TransferAddr is where Drain sends clients: "host", "host:port" or
	// ":port"; what is missing stays as the client used it (the port, as this
	// server listens).
	TransferAddr string
	// Drops puts items on the ground: broken blocks, thrown items and the
	// contents of broken containers.
	Drops bool
	// Accounts turns on logins and skins; nil lets anyone play under any nick.
	Accounts *Accounts
	// NickSkins, without Accounts, dresses each player in the skin of the
	// original account with their nick. Nothing is verified: it is only looks.
	// Accounts already does this.
	NickSkins bool
	// AntiBot turns on connection limits, the falling check and chat spam
	// control; it is read on every use, so it can change while running.
	AntiBot func() antibot.Config
	// AntiCheat turns on movement, combat and block checks; read on every use.
	AntiCheat func() anticheat.Config
	// Movement tells the anticheat what the game lets a player do (effects,
	// flight); false falls back to the server's own abilities.
	Movement func(*server.Player) (anticheat.Movement, bool)
	// CheckBlocks selects the worlds whose digging and placing the anticheat
	// verifies; nil = all.
	CheckBlocks func(*server.World) bool
	// BreakTime is the least a player needs to mine a block; nil uses the
	// vanilla time of the held tool. Set it if the game grants haste or has
	// its own tools.
	BreakTime func(*server.Player, uint16) time.Duration
	// OnViolation hears every anticheat alert and kick; it must not block.
	OnViolation func(*server.Player, anticheat.Violation)
	// Target describes an attacked entity that the game runs by itself, so
	// that reach and aim are checked against it too; History, Width, Height and
	// Reach are what it has to fill. Called on the player's world goroutine.
	Target func(*server.Player, int32) (anticheat.Attack, bool)
	// Resync resends an inventory that the game keeps by itself; false leaves
	// it to the server.
	Resync func(*server.Player) bool
	Log    *slog.Logger // nil = slog.Default
	// Roles configures moderation (console, admin, mod and punishments), which
	// is on by default; nil uses the defaults. See Host.Roles.
	Roles *moderation.Roles
	// NoModeration turns the moderation commands and punishments off; ranks
	// keep working.
	NoModeration bool
	// NoBuild leaves the building tools (/build) out.
	NoBuild bool
	// Setup builds the game before anyone can connect. It must create at least
	// one world (the first is where players join) and is the place to append
	// Hooks.
	Setup func(*server.Server) error
	// Build adjusts the building tools (/build), on unless NoBuild; nil
	// uses the defaults. Server, and Log when unset, are filled in, and a nil
	// IsAdmin means the admins of Roles.
	Build *edit.Options
	// OnBuild, if set, receives the building tools before anyone can connect,
	// for a game that intercepts packets (see edit.Manager.Passthrough).
	OnBuild func(*edit.Manager)
	// Plugins are loaded before anyone can connect. Host.LoadPlugin also loads
	// them later.
	Plugins []plugin.Api
	// PluginDir holds the data and config of the plugins; "" = "plugins".
	PluginDir string
}

// Host is a running server.
type Host struct {
	Server *server.Server
	// Drops is nil when off.
	Drops *drops.Manager
	// Build is the building tools, nil when off.
	Build *edit.Manager
	// Containers is nil when off.
	Containers *containers.Manager
	// Guard is the antibot, nil when off.
	Guard *antibot.Guard
	// Roles says who is admin or moderator. A game that asks during Setup or
	// its commands keeps the value it gave in Config.Roles.
	Roles *moderation.Roles
	// API adds events, commands and timers to the running server without
	// writing a plugin: h.API.OnJoin, h.API.Command...
	API *plugin.Context

	rolesDB *auth.Store // own database of Roles, without accounts
	plugins *plugin.Manager

	cfg           Config
	parked        bool // the listener went to the Group
	log           *slog.Logger
	listener      *mcnet.Listener
	accounts      *accounts // nil when off
	login, verify *server.World
}

// Start builds the game and begins accepting players.
func Start(cfg Config) (*Host, error) {
	if cfg.Log == nil {
		cfg.Log = slog.Default()
	}
	if cfg.Net == nil {
		cfg.Net = func() mcnet.Options { return mcnet.Options{} }
	}
	h := &Host{cfg: cfg, log: cfg.Log}
	opt := cfg.Server
	if opt.Log == nil {
		opt.Log = cfg.Log
	}
	if opt.Threads == nil {
		opt.Threads = func() mcnet.ThreadStats {
			if h.listener == nil {
				return mcnet.ThreadStats{}
			}
			return h.listener.Threads()
		}
	}
	if h.Roles = cfg.Roles; h.Roles == nil {
		h.Roles = moderation.New(moderation.Config{})
	}
	if cfg.Group != nil {
		opt.Claim, opt.EntityIDs = cfg.Group.claim, &cfg.Group.eid
		if cfg.LoginServer != "" && !h.isLogin() {
			opt.Route = h.route
		}
	}
	if cfg.NoModeration {
		h.Roles.Disable()
	}
	h.Server = server.New(h.Roles.Options(opt))
	fail := func(err error) (*Host, error) {
		h.Stop(protocol.Text{}, time.Second)
		return nil, err
	}
	var authenticator mcnet.Authenticator
	var guard mcnet.Guard
	if cfg.AntiBot != nil {
		h.Guard = antibot.New(cfg.AntiBot)
		guard = h.Guard
	}
	if cfg.Accounts != nil {
		authenticator = h.openAccounts(*cfg.Accounts)
		h.accountCommands()
	} else if cfg.NickSkins {
		authenticator = newNickSkins(auth.MojangConfig{}, cfg.Log)
	}
	// Order matters: the guilan's hooks run before the game's.
	h.protect()
	h.admission()
	h.Roles.Attach(h.Server)
	if cfg.Setup != nil {
		if err := cfg.Setup(h.Server); err != nil {
			return fail(err)
		}
	}
	if h.Server.DefaultWorld() == nil {
		return fail(errors.New("guilan: Setup created no world"))
	}
	// After the game's hooks and before those of the features below, so that
	// plugins can cancel what these would do.
	h.plugins = plugin.New(plugin.Env{Server: h.Server, DataDir: cfg.PluginDir})
	h.API = h.plugins.Game()
	h.linkCommands()
	if !cfg.NoBuild {
		h.attachBuild() // after Setup, so the game's hooks decide first
	}
	if cfg.Containers { // after Setup, so the game's hooks decide first
		h.Containers = containers.Attach(h.Server)
	}
	if cfg.Drops {
		h.Drops = drops.Attach(h.Server)
		if h.Containers != nil {
			h.Containers.Drop = h.Drops.Drop
			h.Drops.Skip = containers.DropsItself
		}
	}
	if err := h.rooms(); err != nil {
		return fail(err)
	}
	h.plugins.SetServices(plugin.Env{Roles: h.Roles, Build: h.Build, Containers: h.Containers, Drops: h.Drops, DB: h.DB, DataDir: cfg.PluginDir})
	if err := h.plugins.Load(cfg.Plugins...); err != nil {
		return fail(err)
	}
	// Started before listening: with a shared port, players arrive at once.
	if err := h.Server.Start(); err != nil {
		return fail(err)
	}
	ln, err := mcnet.ListenFrom(cfg.Addr, cfg.ReusePort)
	if err != nil {
		return fail(err)
	}
	net := mcnet.Config{Listener: ln, Backend: h.Server, Auth: authenticator, Guard: guard, Log: cfg.Log, Options: cfg.Net,
		ReusePort: cfg.ReusePort}
	if h.accounts != nil {
		// A process about to take over must know the handoffs from the start.
		if cfg.ReusePort {
			select {
			case <-h.accounts.store.Ready():
			case <-time.After(30 * time.Second):
				cfg.Log.Warn("database not ready, transferred players will log in again")
			}
		}
		net.Resume = func(ctx context.Context, name string, ip netip.Addr) (bool, bool) {
			return h.accounts.store.TakeHandOff(ctx, handoffKey(ln.Addr().String()), name, ip)
		}
	}
	l, err := mcnet.Listen(cfg.Addr, net)
	if err != nil {
		return fail(err)
	}
	h.listener = l
	h.startRoles()
	if cfg.Group != nil {
		cfg.Group.set(cfg.Name, h)
	}
	return h, nil
}

func (h *Host) attachBuild() {
	var opt edit.Options
	if h.cfg.Build != nil {
		opt = *h.cfg.Build
	}
	opt.Server = h.Server
	if opt.Log == nil {
		opt.Log = h.log
	}
	if opt.IsAdmin == nil {
		opt.IsAdmin = h.Roles.IsAdmin
	}
	h.Build = edit.Attach(opt)
	if h.cfg.OnBuild != nil {
		h.cfg.OnBuild(h.Build)
	}
}

// LoadPlugin loads a plugin into the running server.
func (h *Host) LoadPlugin(api plugin.Api) error { return h.plugins.Load(api) }

// LoadPlugins loads several (see plugin.Manager.Load).
func (h *Host) LoadPlugins(apis ...plugin.Api) error { return h.plugins.Load(apis...) }

// UnloadPlugin removes a plugin by name (see plugin.Manager.Unload).
func (h *Host) UnloadPlugin(name string) error { return h.plugins.Unload(name) }

// ReloadPlugin unloads a plugin and loads it again.
func (h *Host) ReloadPlugin(name string) error { return h.plugins.Reload(name) }

// Addr is the address being listened on.
func (h *Host) Addr() string { return h.listener.Addr().String() }

// Stop refuses new connections, kicks everyone with reason and shuts down,
// waiting at most timeout for each step. In a Group that is not shutting down,
// see Evacuate.
func (h *Host) Stop(reason protocol.Text, timeout time.Duration) {
	// Turned off with the process still up: the players go to the Fallback, and
	// no connection made to this port is cut.
	if g := h.cfg.Group; g != nil && !g.ending.Load() && h.listener != nil {
		h.Evacuate(timeout)
	}
	if h.cfg.Group != nil {
		h.cfg.Group.remove(h)
	}
	if h.listener != nil {
		h.listener.StopAccepting()
	}
	h.Server.Stop(reason, timeout)
	if h.plugins != nil {
		h.plugins.Close() // before the databases close
	}
	if h.listener != nil && !h.parked {
		h.listener.Close(timeout)
	}
	h.Roles.Close() // before the database closes
	if h.rolesDB != nil {
		h.rolesDB.Close()
	}
	if h.accounts != nil {
		h.accounts.store.Close()
	}
}

// startRoles persists the roles in the accounts' database, or in their own.
func (h *Host) startRoles() {
	switch {
	case h.accounts != nil:
		h.Roles.Start(h.accounts.store.Ready(), h.accounts.store.DB)
	case h.cfg.Roles != nil && h.cfg.Roles.Database() != nil:
		h.rolesDB = auth.OpenStore(*h.cfg.Roles.Database(), h.log)
		h.Roles.Start(h.rolesDB.Ready(), h.rolesDB.DB)
	}
}

// Evacuate closes the port and moves everyone to Config.Fallback, keeping the
// connections made through it; those that cannot move stay, for Stop to
// disconnect. It does nothing without a Group or while it is shutting down, and
// Stop does it anyway: call it to still have the game running as they leave.
func (h *Host) Evacuate(timeout time.Duration) {
	g := h.cfg.Group
	if g == nil || g.ending.Load() || h.parked || h.listener == nil {
		return
	}
	g.remove(h) // nobody is sent here any more
	g.park(h.listener)
	h.parked = true
	to := g.Host(h.cfg.Fallback)
	if to == nil {
		return
	}
	for end := time.Now().Add(timeout); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		left := false
		for _, p := range h.Server.Players() {
			if p.Virtual() {
				continue
			}
			left = true
			p.Do(func() {
				// Who has not logged in goes nowhere.
				if !p.Restricted() && p.MoveTo(to.Server) == nil {
					p.Message(protocol.C("yellow", "Esse servidor foi desligado. Você foi movido para outro servidor."))
				}
			})
		}
		if !left {
			return
		}
	}
}
