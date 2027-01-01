package edit

import (
	"strings"
	"time"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

type (
	stepKey     struct{} // last block stepped on
	cooldownKey struct{}
)

func (m *Manager) hooks() {
	h := &m.srv.Hooks
	h.Dig.Default(server.Pass(m.dig))
	h.Broken.Default(server.Pass3(m.broken))
	h.Place.Default(server.Pass(m.place))
	h.Use.Default(server.Pass(m.use))
	h.Move.Default(server.Pass(m.move))
	h.Click.Always(func(p *server.Player, c *protocol.ClickWindow) bool { return !m.click(p, c) })
	h.Closed.Always(server.Pass2(func(p *server.Player, id byte) {
		if s := m.peek(p); s != nil {
			s.menu.Closed(p, id)
		}
	}))
	h.Packet.Always(m.answer)
	h.Packet.Always(m.guard)
	h.Item.Always(server.Pass(func(e *server.ItemEvent) {
		if m.Building(e.Player) {
			e.Cancelled = true // the tools cannot be thrown or swapped away
		}
	}))
	h.EnterWorld.Always(server.Pass2(func(p *server.Player, w *server.World) {
		p.SetValue(stepKey{}, nil)
		if s := m.peek(p); s != nil {
			m.mu.Lock()
			target := s.switching
			s.switching = nil
			m.mu.Unlock()
			if target == w {
				m.redrawSoon(p, s)
				return
			} else if target != nil {
				m.leaveBuild(p, false) // ended up somewhere else
			}
		}
		if IsCustom(w) && m.rules.survival(m.ruleName(w)) {
			p.SetGameMode(protocol.Survival)
		}
	}))
	h.LeaveWorld.Always(server.Pass2(func(p *server.Player, w *server.World) {
		if !m.Editable(w) {
			return
		}
		if s := m.peek(p); s != nil {
			m.mu.Lock()
			switching := s.switching != nil
			m.mu.Unlock()
			if switching {
				return
			}
		}
		if !m.leaveBuild(p, false) && IsCustom(w) && p.GameMode() == protocol.Survival {
			p.SetGameMode(protocol.Adventure)
		}
	}))
	// Whoever loses the role or dies stops building.
	h.Tick.Always(server.Pass(func(w *server.World) {
		if w.Age()%server.TickRate != 0 || !m.Editable(w) {
			return
		}
		for _, p := range w.Players() {
			if m.Building(p) && (!m.allowed(p) || p.Health() <= 0) {
				m.leaveBuild(p, true)
			}
		}
	}))
	h.Quit.Always(server.Pass(func(p *server.Player) {
		m.mu.Lock()
		var records []*record
		if s := m.sessions[p.ID()]; s != nil {
			records = append(append(records, s.undo...), s.redo...)
		}
		delete(m.sessions, p.ID())
		m.mu.Unlock()
		for _, r := range records {
			r.remove()
		}
	}))
}

// builder reports a moderator in build mode, who bypasses permissions.
func (m *Manager) builder(p *server.Player) bool { return m.Building(p) && m.allowed(p) }

// resend corrects what the client predicted.
func resend(p *server.Player, at ...pos) {
	w := p.World()
	for _, b := range at {
		p.Send(&protocol.BlockChange{Pos: b, State: w.Block(b)})
	}
}

// otherHalf is the second block of a door.
func otherHalf(at pos, state uint16) (pos, bool) {
	if !strings.HasSuffix(mcdata.BlockName(state), "_door") {
		return at, false
	}
	if mcdata.Property(state, "half") == "upper" {
		return at.Add(0, -1, 0), true
	}
	return at.Add(0, 1, 0), true
}

func (m *Manager) dig(e *server.DigEvent) {
	p := e.Player
	w := p.World()
	if !m.Editable(w) {
		return
	}
	if t, ok := m.tool(p); ok {
		e.Cancelled = true // tools never break blocks
		if t == toolWand && e.Status == protocol.DigStart {
			m.setPos(p, m.session(p), 0, e.Pos)
		}
		m.redrawSoon(p, m.session(p))
		return
	}
	if m.builder(p) {
		return
	}
	v := m.rules.decide(m.ruleName(w), evBreak, e.Pos, e.State)
	// Nobody breaks anything here unless a rule says so.
	if !v.allow {
		e.Cancelled = true
	}
	if e.Status == protocol.DigStart {
		m.act(p, v, e.Pos, e.State)
	}
	if other, ok := otherHalf(e.Pos, e.State); ok && e.Cancelled {
		resend(p, other)
	}
}

func (m *Manager) broken(p *server.Player, at pos, state uint16) {
	w := p.World()
	if other, ok := otherHalf(at, state); ok && m.Editable(w) && mcdata.BlockName(w.Block(other)) == mcdata.BlockName(state) {
		w.SetBlock(other, 0)
	}
}

func (m *Manager) place(e *server.PlaceEvent) {
	p := e.Player
	w := p.World()
	if !m.Editable(w) || e.Cancelled {
		return
	}
	if !m.builder(p) {
		v := m.rules.decide(m.ruleName(w), evPlace, e.Pos, e.State)
		e.Cancelled = !v.allow
		m.act(p, v, e.Pos, e.State)
	}
	if e.Cancelled || !strings.HasSuffix(mcdata.BlockName(e.State), "_door") {
		return
	}
	// The server places single blocks: complete the door.
	up := e.Pos.Add(0, 1, 0)
	if up.Y > 255 || w.Block(up) != 0 {
		e.Cancelled = true
		return
	}
	d := p.Location().Direction()
	facing := "south"
	switch {
	case max(d.X, -d.X) > max(d.Z, -d.Z) && d.X > 0:
		facing = "east"
	case max(d.X, -d.X) > max(d.Z, -d.Z):
		facing = "west"
	case d.Z < 0:
		facing = "north"
	}
	e.State = mcdata.With(mcdata.With(e.State, "facing", facing), "half", "lower")
	w.SetBlock(up, mcdata.With(e.State, "half", "upper"))
}

// use handles the right click on a block: the wand and the click rules.
func (m *Manager) use(e *server.UseEvent) {
	p := e.Player
	w := p.World()
	if e.Cancelled || !m.Editable(w) {
		return
	}
	if t, ok := m.tool(p); ok {
		e.Cancelled = true
		if e.Hand == protocol.MainHand {
			m.useTool(p, t, e.Block)
		}
		return
	}
	if e.Block == nil {
		return
	}
	at := e.Block.Pos
	state := w.Block(at)
	// As in vanilla, sneaking with an item in hand places it instead.
	if state == 0 || !e.Item.Empty() && p.Meta().Flags&protocol.FlagSneaking != 0 {
		return
	}
	v := m.rules.decide(m.ruleName(w), evClick, at, state)
	if m.builder(p) {
		v.deny = false
	}
	other, door := otherHalf(at, state)
	if !v.deny && len(v.actions) == 0 {
		// Clients open doors by themselves: undo that, nothing opens without a rule.
		if mcdata.Property(state, "open") != "" {
			resend(p, at)
			if door {
				resend(p, other)
			}
		}
		return
	}
	e.Cancelled = true
	if e.Hand != protocol.MainHand {
		return
	}
	m.act(p, v, at, state)
	resend(p, at)
	if door {
		resend(p, other)
	}
}

func (m *Manager) move(e *server.MoveEvent) {
	p := e.Player
	if e.Cancelled || !m.rules.has(evStep) {
		return
	}
	w := p.World()
	if !m.Editable(w) {
		return
	}
	feet := e.To.Vec3
	feet.Y += 0.01
	at := feet.Block()
	// Carpets and plates are at the feet; full blocks are under them.
	if w.Block(at) == 0 {
		below := e.To.Vec3
		below.Y -= 0.2
		at = below.Block()
	}
	state := w.Block(at)
	last, ok := p.Value(stepKey{}).(pos)
	if state == 0 {
		p.SetValue(stepKey{}, nil)
		return
	}
	if ok && last == at {
		return
	}
	p.SetValue(stepKey{}, at)
	v := m.rules.decide(m.ruleName(w), evStep, at, state)
	if v.deny && !m.builder(p) {
		e.Cancelled = true
		p.SetValue(stepKey{}, nil)
	}
	m.act(p, v, at, state)
}

// act runs the actions of a verdict on the player's world goroutine.
func (m *Manager) act(p *server.Player, v verdict, at pos, state uint16) {
	w := p.World()
	for _, r := range v.actions {
		switch r.Action {
		case actOpen:
			if v.deny && !m.builder(p) {
				continue
			}
			target := at
			if r.At != nil {
				target = pos{X: int32(r.At[0]), Y: int32(r.At[1]), Z: int32(r.At[2])}
			}
			m.toggle(w, target, r.Seconds)
		case actTeleport:
			// One jump per second, so two teleporters cannot bounce forever.
			if last, _ := p.Value(cooldownKey{}).(time.Time); time.Since(last) < time.Second || r.At == nil {
				continue
			}
			p.SetValue(cooldownKey{}, time.Now())
			dest := protocol.At(r.At[0], r.At[1], r.At[2])
			dest.Yaw, dest.Pitch = p.Location().Yaw, p.Location().Pitch
			if r.Dest == "" || r.Dest == m.shortName(w) {
				p.Teleport(nil, dest)
			} else if to := m.find(r.Dest); to != nil {
				p.Teleport(to, dest)
			} else {
				p.Message(red("Destino não carregado: " + r.Dest))
			}
		case actMessage:
			p.Message(protocol.C("yellow", r.Text))
		case actSound:
			w.Sound(r.Text, at.Center(), 1, 1)
		case actLaunch:
			if last, _ := p.Value(cooldownKey{}).(time.Time); time.Since(last) < time.Second/2 || r.At == nil {
				continue
			}
			p.SetValue(cooldownKey{}, time.Now())
			p.SetVelocity(protocol.Vec3{X: r.At[0], Y: r.At[1], Z: r.At[2]})
		case actBlock:
			if s, err := mcdata.ParseSpec(r.Text); err == nil && r.At != nil {
				w.SetBlock(pos{X: int32(r.At[0]), Y: int32(r.At[1]), Z: int32(r.At[2])}, s)
			}
		}
	}
}

// toggle opens or closes a door, trapdoor or gate; seconds > 0 closes it back.
func (m *Manager) toggle(w *server.World, at pos, seconds int) {
	state := w.Block(at)
	open := mcdata.Property(state, "open")
	if open == "" {
		return
	}
	set := func(value string) {
		s := w.Block(at)
		if mcdata.Property(s, "open") == "" {
			return
		}
		w.SetBlock(at, mcdata.With(s, "open", value))
		if other, ok := otherHalf(at, s); ok && mcdata.BlockName(w.Block(other)) == mcdata.BlockName(s) {
			w.SetBlock(other, mcdata.With(w.Block(other), "open", value))
		}
		sound := "block.wooden_door."
		if value == "true" {
			sound += "open"
		} else {
			sound += "close"
		}
		w.Sound(sound, at.Center(), 1, 1)
	}
	if open == "true" {
		set("false")
		return
	}
	set("true")
	if seconds > 0 {
		w.After(seconds*server.TickRate, func() { set("false") })
	}
}

func (m *Manager) click(p *server.Player, c *protocol.ClickWindow) bool {
	s := m.peek(p)
	if s == nil || !m.allowed(p) {
		return false
	}
	return s.menu.Click(p, c)
}
