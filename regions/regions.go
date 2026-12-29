// Package regions watches boxes in worlds: who may get in or out, who did, and
// which block they step on.
package regions

import (
	"slices"
	"sync"

	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/world"
)

// Region is a box of a world. All fields but Box are optional; the functions
// run on the goroutine of that world.
type Region struct {
	Box world.AABB
	// CanEnter and CanLeave refuse walking across the border; why, if not
	// empty, is shown above the hotbar. Teleports are never refused.
	CanEnter, CanLeave func(p *server.Player) (ok bool, why protocol.Text)
	Enter, Leave       func(p *server.Player)
	// Step runs once for each block inside the region the player stands on.
	Step func(p *server.Player, block protocol.BlockPos)
}

// Set holds the regions of a server.
type Set struct {
	mu     sync.RWMutex
	worlds map[*server.World][]*Region
}

type key struct{ s *Set }

type at struct {
	inside []*Region
	block  protocol.BlockPos
	stood  bool
}

// Attach registers the hooks; call it in Setup.
func Attach(s *server.Server) *Set {
	set := &Set{worlds: map[*server.World][]*Region{}}
	h := &s.Hooks
	h.Move = append(h.Move, set.move)
	h.Teleport = append(h.Teleport, func(p *server.Player, l protocol.Location) { set.update(p, p.World(), l.Vec3) })
	h.EnterWorld = append(h.EnterWorld, func(p *server.Player, w *server.World) { set.update(p, w, p.Location().Vec3) })
	h.LeaveWorld = append(h.LeaveWorld, func(p *server.Player, _ *server.World) {
		st := set.of(p)
		for _, r := range st.inside {
			if r.Leave != nil {
				r.Leave(p)
			}
		}
		p.SetValue(key{set}, nil)
	})
	h.WorldRemoved = append(h.WorldRemoved, func(w *server.World) {
		set.mu.Lock()
		defer set.mu.Unlock()
		delete(set.worlds, w)
	})
	return set
}

// Add watches a region of w until remove is called.
func (s *Set) Add(w *server.World, r Region) (remove func()) {
	p := &r
	s.mu.Lock()
	defer s.mu.Unlock()
	s.worlds[w] = append(slices.Clone(s.worlds[w]), p)
	return func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.worlds[w] = slices.DeleteFunc(slices.Clone(s.worlds[w]), func(o *Region) bool { return o == p })
	}
}

// Contains reports whether v is in the region.
func (r *Region) Contains(v protocol.Vec3) bool {
	return v.X >= r.Box.Min.X && v.X < r.Box.Max.X && v.Y >= r.Box.Min.Y && v.Y < r.Box.Max.Y &&
		v.Z >= r.Box.Min.Z && v.Z < r.Box.Max.Z
}

func (s *Set) list(w *server.World) []*Region {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.worlds[w]
}

func (s *Set) of(p *server.Player) *at {
	st, _ := p.Value(key{s}).(*at)
	if st == nil {
		st = &at{}
		p.SetValue(key{s}, st)
	}
	return st
}

// update runs Enter and Leave for where p now is.
func (s *Set) update(p *server.Player, w *server.World, v protocol.Vec3) {
	st := s.of(p)
	var now []*Region
	for _, r := range s.list(w) {
		if r.Contains(v) {
			now = append(now, r)
		}
	}
	before := st.inside
	st.inside = now
	for _, r := range before {
		if r.Leave != nil && !slices.Contains(now, r) {
			r.Leave(p)
		}
	}
	for _, r := range now {
		if r.Enter != nil && !slices.Contains(before, r) {
			r.Enter(p)
		}
	}
}

func (s *Set) move(e *server.MoveEvent) {
	if e.Cancelled {
		return
	}
	p := e.Player
	list := s.list(p.World())
	for _, r := range list {
		from, to := r.Contains(e.From.Vec3), r.Contains(e.To.Vec3)
		var check func(*server.Player) (bool, protocol.Text)
		switch {
		case !from && to:
			check = r.CanEnter
		case from && !to:
			check = r.CanLeave
		}
		if check == nil {
			continue
		}
		if ok, why := check(p); !ok {
			e.Cancelled = true
			if why.Text != "" || len(why.Extra) > 0 {
				p.ActionBar(why)
			}
			return
		}
	}
	s.update(p, p.World(), e.To.Vec3)
	if !e.OnGround {
		return
	}
	below := e.To.Block()
	below.Y--
	st := s.of(p)
	if st.stood && st.block == below {
		return
	}
	st.block, st.stood = below, true
	for _, r := range st.inside {
		if r.Step != nil {
			r.Step(p, below)
		}
	}
}
