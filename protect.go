package guilan

import (
	"fmt"
	"net/netip"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ogudf/guilan/antibot"
	"github.com/ogudf/guilan/anticheat"
	"github.com/ogudf/guilan/items"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/world"
)

type guardKey struct{}

// watched is the protection state of one player. Except for gate, it belongs to
// the goroutine of the player's world.
type watched struct {
	ac      *anticheat.Player
	history anticheat.History
	last    protocol.PlayerMove // the packet behind the next Move hook
	gate    antibot.Gate
	monitor antibot.Monitor
	dig     oldDig

	verifier *antibot.Verifier // non nil while the falling check runs
	since    time.Time
}

func watch(p *server.Player) *watched {
	w, _ := p.Value(guardKey{}).(*watched)
	return w
}

// verifyY is where the falling check starts, over an empty world.
const verifyY, verifyTimeout = 200.0, 10 * time.Second

func newVerifyWorld() *world.World {
	w := world.New()
	w.Spawn = protocol.Location{Vec3: protocol.Vec3{X: 0.5, Y: verifyY, Z: 0.5}}
	return w
}

// protect registers the anticheat and the behaviour checks of the antibot. It
// runs before Setup, so a game's hooks only see what passed.
func (h *Host) protect() {
	hooks := &h.Server.Hooks
	hooks.Join.Always(server.Pass(func(p *server.Player) {
		w := &watched{}
		w.ac = anticheat.NewPlayer(func() anticheat.Config { return h.antiCheat() }, func(v anticheat.Violation) { h.violation(p, v) })
		if p.Moved() && p.Passport().Walked {
			w.gate.Open()
		}
		p.SetValue(guardKey{}, w)
	}))
	hooks.Quit.Always(server.Pass(func(p *server.Player) {
		if w := watch(p); w != nil {
			p.Passport().Walked = w.gate.IsOpen()
		}
	}))
	hooks.Packet.Always(h.inspect)
	hooks.Move.Always(server.Pass(h.move))
	hooks.Teleport.Always(server.Pass2(func(p *server.Player, l protocol.Location) {
		if w := watch(p); w != nil {
			w.ac.Teleport(l.Vec3, 0)
			w.monitor.Reset()
		}
	}))
	hooks.Velocity.Always(server.Pass2(func(p *server.Player, v protocol.Vec3) {
		if w := watch(p); w != nil {
			w.ac.Velocity(time.Now(), v)
			w.monitor.Push(time.Now(), ping(p))
		}
	}))
	hooks.EnterWorld.Always(server.Pass2(func(p *server.Player, _ *server.World) {
		if w := watch(p); w != nil {
			w.history = anticheat.History{}
			w.ac.Teleport(p.Location().Vec3, 0)
			w.monitor.Reset()
			w.monitor.Hold(time.Now().Add(worldGrace))
			w.monitor.Seen(time.Now())
		}
	}))
	hooks.Tick.Always(server.Pass(func(sw *server.World) {
		now := time.Now()
		for _, p := range sw.Players() {
			w := watch(p)
			if w == nil {
				continue
			}
			w.history.Add(now, p.Location().Vec3)
			w.ac.SetPing(ping(p))
			w.ac.SetMovement(h.movement(p))
			h.monitorTick(sw, p, w, now)
		}
	}))
}

// movement tells the anticheat what the player is currently able to do.
func (h *Host) movement(p *server.Player) (out anticheat.Movement) {
	defer func() { out.Using = out.Using || p.Using() }()
	if h.cfg.Movement != nil {
		if m, ok := h.cfg.Movement(p); ok {
			return m
		}
	}
	return effectMovement(p)
}

// effectMovement is what the server's own abilities and effects let p do.
func effectMovement(p *server.Player) anticheat.Movement {
	level := func(name string) int {
		if a, ok := p.Effect(name); ok {
			return int(a) + 1
		}
		return 0
	}
	return anticheat.Movement{Flying: p.CanFly(), SpeedFactor: items.SpeedFactor(level("speed"), level("slowness")),
		JumpBoost: level("jump_boost"), SlowFall: level("slow_falling") > 0, Levitating: level("levitation") > 0}
}

func (h *Host) violation(p *server.Player, v anticheat.Violation) {
	p.SetInfo("violacoes", strconv.Itoa(int(v.Level))+" "+v.Check.String())
	h.log.Debug("anticheat", "name", p.Name(), "check", v.Check.String(), "level", v.Level, "detail", v.Detail)
	if v.Alert || v.Kick {
		h.log.Warn("anticheat", "name", p.Name(), "check", v.Check.String(), "level", v.Level, "detail", v.Detail)
		if h.cfg.OnViolation != nil {
			h.cfg.OnViolation(p, v)
		}
		msg := protocol.C("red", fmt.Sprintf("[AC] %s: %s (%.0f) %s", p.Name(), v.Check, v.Level, v.Detail))
		for _, o := range h.Server.Players() {
			if h.Roles.IsStaff(o) && !o.Restricted() {
				o.Message(msg)
			}
		}
	}
	if v.Kick {
		p.Kick(protocol.C("red", "Expulso pelo anticheat."))
	}
}

func (h *Host) move(e *server.MoveEvent) {
	p := e.Player
	w := watch(p)
	if w == nil || p.Virtual() || e.Cancelled {
		return
	}
	w.ac.TeleportConfirm(0) // the server only moves players with no teleport pending
	mv := w.last
	if mv.HasPos && h.monitored(p) && !h.monitorMove(p, w, e.To.Vec3) {
		e.Cancelled = true
		return
	}
	res := w.ac.Move(time.Now(), p.World().Blocks, &mv)
	if res.Action != anticheat.OK || res.Ignore {
		if res.Hover {
			resendAround(p, e.To.Vec3) // erases ghost blocks under the client
		}
		if res.Dropped {
			to := e.From
			to.Vec3 = res.SetBack
			p.Teleport(nil, to)
			return
		}
		e.Cancelled = true // the server sends the player back to From
		w.ac.Teleport(e.From.Vec3, 0)
		w.monitor.Reset()
		return
	}
	e.OnGround = res.OnGround // the client's flag is not trusted
}

// worldGrace is the time a client may take to load a world.
const worldGrace = 3 * time.Second

func ping(p *server.Player) time.Duration { return time.Duration(p.Ping()) * time.Millisecond }

// monitored reports whether the antibot follows the movement of p.
func (h *Host) monitored(p *server.Player) bool {
	return h.Guard != nil && !p.Virtual() && !h.Guard.Exempt(addrOf(p))
}

// monitorMove feeds one position; false means the player was removed.
func (h *Host) monitorMove(p *server.Player, w *watched, at protocol.Vec3) bool {
	sw, mv := p.World(), h.movement(p)
	free := p.CanFly() || p.Health() <= 0 || mv.Flying || mv.Gliding || mv.SlowFall || mv.Levitating
	held := func() bool { // boats, shulkers and the like
		box := world.Box(protocol.Vec3{X: at.X, Y: at.Y - 1, Z: at.Z}, 1, 1.1)
		return slices.ContainsFunc(sw.EntitiesIn(box), func(e *server.Entity) bool { return e.Player() == nil })
	}
	switch w.monitor.Move(h.cfg.AntiBot(), time.Now(), sw.Blocks, at, free, held) {
	case antibot.Suspect:
		resendAround(p, at)
	case antibot.Bot:
		h.removeBot(p, "gravidade")
		return false
	}
	return true
}

// monitorTick runs the antibot checks that depend on time.
func (h *Host) monitorTick(sw *server.World, p *server.Player, w *watched, now time.Time) {
	if !h.monitored(p) {
		w.monitor.Idle(now)
		return
	}
	if sw.Manual || p.Restricted() || p.Vehicle() != nil || p.Health() <= 0 {
		w.monitor.Idle(now)
		return
	}
	c := h.cfg.AntiBot()
	if w.monitor.Check(c, now, ping(p)) == antibot.Bot {
		h.removeBot(p, "sem resposta de movimento")
		return
	}
	if p.CanFly() || !h.Guard.Attack() {
		return
	}
	if v, ok := w.monitor.Probe(c, now, ping(p), sw.Blocks); ok {
		p.SetVelocity(v)
	}
}

func (h *Host) removeBot(p *server.Player, why string) {
	h.log.Warn("antibot", "name", p.Name(), "ip", p.IP(), "reason", why)
	h.Guard.Failed(addrOf(p))
	p.Kick(protocol.C("red", "Verificação de movimento falhou. Entre novamente."))
}

// resendAround sends the real blocks at and below the feet.
func resendAround(p *server.Player, at protocol.Vec3) {
	sw, feet := p.World(), at.Block()
	for x := feet.X - 1; x <= feet.X+1; x++ {
		for y := feet.Y - 2; y <= feet.Y; y++ {
			for z := feet.Z - 1; z <= feet.Z+1; z++ {
				b := protocol.BlockPos{X: x, Y: y, Z: z}
				p.Send(&protocol.BlockChange{Pos: b, State: sw.Block(b)})
			}
		}
	}
}

// inspect sees every packet first; false drops it.
func (h *Host) inspect(p *server.Player, pk protocol.Packet) bool {
	w := watch(p)
	if w == nil || p.Virtual() {
		return true
	}
	if w.verifier != nil {
		return h.falling(p, w, pk)
	}
	now := time.Now()
	sw := p.World()
	restore := func(ps ...protocol.BlockPos) {
		for _, b := range ps {
			p.Send(&protocol.BlockChange{Pos: b, State: sw.Block(b)})
		}
	}
	checked := h.cfg.CheckBlocks == nil || h.cfg.CheckBlocks(sw)
	switch v := pk.(type) {
	case *protocol.PlayerMove:
		w.last = *v
		if v.HasPos {
			w.monitor.Seen(now)
			w.gate.Move(v.Pos.X, v.Pos.Y, v.Pos.Z)
		}
	case *protocol.ChatMessage:
		return h.mayTalk(p, w, v.Message)
	case *protocol.EntityAction:
		switch v.Action {
		case protocol.StartSprinting:
			w.ac.SetSprinting(true)
		case protocol.StopSprinting:
			w.ac.SetSprinting(false)
		}
	case *protocol.ArmSwing:
		w.ac.Swing(now)
	case *protocol.UseItem:
		if w.ac.Use(now) != anticheat.OK {
			h.resync(p)
			return false
		}
	case *protocol.UseEntity:
		t := sw.Entity(v.Target)
		if t == nil {
			// Entities of the game, unknown to the server.
			if h.cfg.Target == nil || v.Action != protocol.UseAttack {
				break
			}
			if a, ok := h.cfg.Target(p, v.Target); ok {
				a.Target, a.Eye = v.Target, p.Eye()
				return w.ac.Attack(now, sw.Blocks, a) == anticheat.OK
			}
			break
		}
		width, height := t.Size()
		if v.Action != protocol.UseAttack {
			return w.ac.Interact(now, sw.Blocks, p.Eye(), world.Box(t.Location().Vec3, width, height)) == anticheat.OK
		}
		if t.Player() == nil || watch(t.Player()) == nil {
			break
		}
		return w.ac.Attack(now, sw.Blocks, anticheat.Attack{Target: v.Target, Eye: p.Eye(), History: &watch(t.Player()).history,
			Width: width, Height: height}) == anticheat.OK
	case *protocol.PlayerDig:
		switch v.Status {
		case protocol.DigStart:
			state := sw.Block(v.Pos)
			need := h.breakTime(p, state)
			if client, ok := clientBreakTime(p.Protocol(), state, p.Inventory().HeldItem(), need); ok {
				w.dig.begin(now, v.Pos, state, need, ping(p))
				need = client // all the anticheat may ask of one attempt
			}
			if checked && w.ac.DigStart(now, sw.Blocks, p.Eye(), p.Location().Direction(), v.Pos, need) != anticheat.OK {
				restore(v.Pos)
				return false
			}
		case protocol.DigCancel:
			w.dig.cancel(v.Pos)
			if checked {
				w.ac.DigCancel()
			}
		case protocol.DigFinish:
			if checked && w.ac.DigFinish(now, sw.Blocks, p.Eye(), p.Location().Direction(), v.Pos) != anticheat.OK {
				restore(v.Pos)
				return false
			}
			if left, ok := w.dig.finish(now, v.Pos, sw.Block(v.Pos)); ok {
				if left > 0 {
					// The refusal ends the prediction of newer clients.
					p.Send(&protocol.DigAck{Pos: v.Pos, State: sw.Block(v.Pos), Status: v.Status})
					restore(v.Pos)
					p.ActionBar(timeLeft(left))
					return false
				}
				p.ActionBar(protocol.T(""))
			}
		}
	case *protocol.PlayerPlace:
		if checked && w.ac.Place(now, sw.Blocks, p.Eye(), p.Location().Direction(), v.Pos, v.Face) != anticheat.OK {
			restore(v.Pos, v.Pos.Offset(v.Face))
			h.resync(p) // the client already spent the item
			return false
		}
	case *protocol.ClickWindow:
		if w.ac.Click(now, v) != anticheat.OK {
			h.resync(p)
			return false
		}
	}
	return true
}

// resync undoes what the client did to its inventory on its own.
func (h *Host) resync(p *server.Player) {
	if h.cfg.Resync == nil || !h.cfg.Resync(p) {
		p.SyncInventory()
	}
}

// mayTalk is the behaviour layer of the antibot.
func (h *Host) mayTalk(p *server.Player, w *watched, line string) bool {
	if h.Guard == nil || !h.cfg.AntiBot().Enabled || p.Restricted() {
		return true
	}
	if !w.gate.Allows(line) {
		p.Message(protocol.C("red", "Ande um pouco antes de falar ou usar comandos."))
		return false
	}
	text := line
	if strings.HasPrefix(line, "/") {
		name, rest, _ := strings.Cut(line[1:], " ")
		switch strings.ToLower(name) {
		case "g":
			text = rest
		case "tell":
			_, text, _ = strings.Cut(rest, " ")
		default:
			return true
		}
	}
	if !h.Guard.Chat(addrOf(p), p.Name(), text) {
		p.Message(protocol.C("red", "Mensagem bloqueada: muitas contas repetindo o mesmo texto."))
		return false
	}
	return true
}

// falling feeds the verifier; nothing else gets through meanwhile.
func (h *Host) falling(p *server.Player, w *watched, pk protocol.Packet) bool {
	switch v := pk.(type) {
	case *protocol.TeleportConfirm, *protocol.KeepAliveResponse, *protocol.ClientSettings:
		return true
	case *protocol.PlayerMove:
		if !v.HasPos {
			return false
		}
		switch w.verifier.Move(v.Pos.Y) {
		case antibot.Passed:
			w.verifier = nil
			h.Guard.Verified(addrOf(p))
			h.verified(p)
		case antibot.Failed:
			p.Kick(protocol.C("red", "Verificação falhou. Tente entrar novamente."))
		}
	}
	return false
}

// breakTime is the least a player needs to mine a block.
func (h *Host) breakTime(p *server.Player, state uint16) time.Duration {
	if p.GameMode() == protocol.Creative {
		return 0
	}
	if h.cfg.BreakTime != nil {
		return h.cfg.BreakTime(p, state)
	}
	return time.Duration(max(0, items.BreakTicks(state, p.Inventory().HeldItem()))) * time.Second / server.TickRate
}

// antiCheat is the current configuration; disabled when the game gave none.
func (h *Host) antiCheat() anticheat.Config {
	if h.cfg.AntiCheat != nil {
		return h.cfg.AntiCheat()
	}
	c := anticheat.DefaultConfig()
	c.Enabled = false
	return c
}

func addrOf(p *server.Player) netip.Addr {
	ip, _ := netip.ParseAddr(p.IP())
	return ip.Unmap()
}
