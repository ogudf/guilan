package edit

import (
	"fmt"
	"math/rand/v2"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/world"
)

const (
	maxGhosts = 6000    // blocks shown one by one; above it only the frame
	maxExact  = 200_000 // volume above which the preview is not computed
	maxFrame  = 160     // ghosts per edge of a frame
)

// preview is an operation shown as ghost blocks until confirmed.
type preview struct {
	label string
	world *server.World
	op    operation
	after func() // runs when completed
}

// frame adds the edges of b to ghosts, over air. Long edges are dotted.
func frame(ghosts map[pos]uint16, w *server.World, b box, state uint16) {
	b = b.clampY()
	if b.min.Y > b.max.Y {
		return
	}
	edge := func(at pos) {
		if w.Block(at) == 0 {
			ghosts[at] = state
		}
	}
	along := func(lo, hi int32, f func(int32)) {
		step := max(1, (int64(hi)-int64(lo))/maxFrame)
		for i := int64(lo); i <= int64(hi); i += step {
			f(int32(i))
		}
		f(hi)
	}
	for _, y := range []int32{b.min.Y, b.max.Y} {
		for _, z := range []int32{b.min.Z, b.max.Z} {
			along(b.min.X, b.max.X, func(x int32) { edge(pos{X: x, Y: y, Z: z}) })
		}
	}
	for _, x := range []int32{b.min.X, b.max.X} {
		for _, z := range []int32{b.min.Z, b.max.Z} {
			along(b.min.Y, b.max.Y, func(y int32) { edge(pos{X: x, Y: y, Z: z}) })
		}
		for _, y := range []int32{b.min.Y, b.max.Y} {
			along(b.min.Z, b.max.Z, func(z int32) { edge(pos{X: x, Y: y, Z: z}) })
		}
	}
}

// ghosts is what an operation would change: every block, or only frames if the
// region or the changes are too big. Removed blocks show as red glass. n is -1
// when not computed.
func ghosts(w *server.World, op operation) (out map[pos]uint16, n int) {
	out = map[pos]uint16{}
	gone := mcdata.State("red_stained_glass")
	if op.volume() <= maxExact {
		for _, b := range op.boxes {
			b = b.clampY()
			if b.min.Y > b.max.Y {
				continue
			}
			for i := range b.volume() {
				at := b.at(i)
				old := w.Block(at)
				if state := op.set(at, old); state != old {
					out[at] = state
					if state == 0 {
						out[at] = gone
					}
				}
			}
		}
		if n = len(out); n <= maxGhosts {
			return out, n
		}
		out = map[pos]uint16{}
	} else {
		n = -1
	}
	for _, b := range op.boxes {
		frame(out, w, b, mcdata.State("yellow_stained_glass"))
	}
	return out, n
}

// draw replaces the ghost blocks p sees. World goroutine of p.
func (m *Manager) draw(p *server.Player, s *session, next map[pos]uint16) {
	w := p.World()
	send := map[pos]uint16{}
	for at := range s.ghost {
		if _, ok := next[at]; !ok {
			send[at] = w.Block(at)
		}
	}
	clear(s.ghost)
	for at, state := range next {
		send[at] = state
		s.ghost[at] = true
	}
	sections := map[pos][]protocol.BlockChange{}
	for at, state := range send {
		if at.Y >= 0 && at.Y < world.Height {
			k := pos{X: at.X >> 4, Y: at.Y >> 4, Z: at.Z >> 4}
			sections[k] = append(sections[k], protocol.BlockChange{Pos: at, State: state})
		}
	}
	for _, list := range sections {
		if len(list) == 1 {
			p.Send(&list[0])
		} else {
			p.Send(&protocol.MultiBlockChange{Changes: list})
		}
	}
}

// redraw shows the pending operation, or else the selection. World goroutine
// of p.
func (m *Manager) redraw(p *server.Player, s *session) {
	w := p.World()
	m.mu.Lock()
	building, pending, hidden := s.building, s.pending, s.hidden
	sel, has, same := s.sel, s.has, s.world == w
	m.mu.Unlock()
	if !building {
		return
	}
	next := map[pos]uint16{}
	switch {
	case hidden: // ghosts would get in the way of building
	case pending != nil && pending.world == w:
		next, _ = ghosts(w, pending.op)
	case same:
		if has[0] && has[1] {
			frame(next, w, newBox(sel[0], sel[1]), mcdata.State("white_stained_glass"))
		}
		for i, name := range [2]string{"lime_stained_glass", "blue_stained_glass"} {
			if has[i] {
				next[sel[i]] = mcdata.State(name)
			}
		}
	}
	m.draw(p, s, next)
}

// redrawSoon redraws after the corrections and block changes of this tick. World
// goroutine of p.
func (m *Manager) redrawSoon(p *server.Player, s *session) {
	w := p.World()
	w.After(1, func() {
		if p.World() == w {
			m.redraw(p, s)
		}
	})
}

// show makes op the pending operation.
func (m *Manager) show(p *server.Player, s *session, label string, op operation, after func()) {
	w := p.World()
	g, n := ghosts(w, op)
	if n == 0 {
		p.Message(red(label + ": nada mudaria."))
		return
	}
	m.mu.Lock()
	s.pending = &preview{label, w, op, after}
	m.mu.Unlock()
	m.draw(p, s, g)
	size := fmt.Sprintf("%d bloco(s)", n)
	if n < 0 {
		size = fmt.Sprintf("região de %d blocos", op.volume())
	}
	p.Message(protocol.C("aqua", fmt.Sprintf("Prévia de %s: %s. Confirme com o corante verde (agachado cancela).", label, size)))
}

func (m *Manager) clearPreview(p *server.Player, s *session) {
	m.mu.Lock()
	s.pending = nil
	m.mu.Unlock()
	m.redraw(p, s)
}

func (m *Manager) confirm(p *server.Player, s *session) {
	m.mu.Lock()
	pending, busy := s.pending, m.busy[p.World()] != nil
	if pending != nil && !busy {
		s.pending = nil
	}
	m.mu.Unlock()
	switch {
	case pending == nil || pending.world != p.World():
		p.Message(red("Nada para confirmar."))
	case busy:
		p.Message(red("Há outra edição em andamento neste mundo."))
	default:
		m.draw(p, s, nil) // before the real changes arrive
		m.run(p.World(), p, pending.label, newKeys(pending.op), func(err error) {
			if err == nil && pending.after != nil {
				pending.after()
			}
		})
	}
}

// cancel drops the preview; without one it stops the running edit, and without
// that it clears the selection.
func (m *Manager) cancel(p *server.Player, s *session) {
	m.mu.Lock()
	job := m.busy[p.World()]
	switch {
	case s.pending != nil:
		s.pending = nil
	case job != nil:
		job.cancelled.Store(true)
	default:
		s.has = [2]bool{}
	}
	m.mu.Unlock()
	m.redraw(p, s)
	p.Message(gray("Cancelado."))
}

func seed() uint64 { return rand.Uint64() }
