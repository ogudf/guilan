package store

import (
	"context"
	"strings"
	"sync/atomic"
	"time"

	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

// Binding ties a store to the players of a server.
type Binding[T any] struct {
	// Key of a player's record; nil uses the nick in lower case.
	Key func(*server.Player) string
	// New is the record of a player never seen; nil uses the zero value.
	New func(*server.Player) T
	// Loaded gives the game the record. It runs on the player's world goroutine.
	Loaded func(*server.Player, T)
	// Snapshot builds the record from the player as it is now, with new slices
	// and maps; false saves nothing. Same goroutine.
	Snapshot func(*server.Player) (T, bool)
	// Busy, if set, refuses to hand a player over to another process (in
	// combat, carrying something). Same goroutine.
	Busy func(*server.Player) bool
	// World, if set, selects the worlds of the game: records are loaded on
	// entering one and saved on leaving. Nil means every world but the login
	// ones.
	World func(*server.World) bool
}

// Players loads each player's record on arrival and saves it on leaving and
// now and then.
type Players[T any] struct {
	store *Store[T]
	b     Binding[T]
}

type playerKey struct{ p any }

type record struct{ loaded, handed bool }

// Every is how often the records of those online are saved.
const every = 30 * server.TickRate

// Bind registers the hooks; call it in Setup.
func Bind[T any](s *server.Server, st *Store[T], b Binding[T]) *Players[T] {
	if b.Key == nil {
		b.Key = func(p *server.Player) string { return strings.ToLower(p.Name()) }
	}
	if b.World == nil {
		b.World = func(w *server.World) bool {
			return !strings.HasSuffix(w.Name(), ":login") && !strings.HasSuffix(w.Name(), ":verify")
		}
	}
	m := &Players[T]{store: st, b: b}
	s.Hooks.EnterWorld.Always(server.Pass2(m.enter))
	s.Hooks.LeaveWorld.Always(server.Pass2(func(p *server.Player, w *server.World) {
		if b.World(w) {
			m.save(p)
			p.SetValue(playerKey{m}, nil)
		}
	}))
	s.Hooks.Tick.Always(server.Pass(func(w *server.World) {
		if w.Age()%every == 0 && b.World(w) {
			for _, p := range w.Players() {
				m.save(p)
			}
		}
	}))
	return m
}

func (m *Players[T]) of(p *server.Player) *record {
	r, _ := p.Value(playerKey{m}).(*record)
	return r
}

func (m *Players[T]) enter(p *server.Player, w *server.World) {
	if !m.b.World(w) {
		return
	}
	r := &record{}
	p.SetValue(playerKey{m}, r)
	key := m.b.Key(p)
	var v T
	var found bool
	var err error
	queued := p.Async(func(context.Context) func() {
		v, found, err = m.store.Load(key)
		return func() {
			if m.of(p) != r || p.World() != w {
				return
			}
			if err != nil {
				p.Server().Log().Error("store: load", "key", key, "err", err)
				p.Kick(protocol.C("red", "Não foi possível carregar seu progresso. Entre de novo."))
				return
			}
			if !found && m.b.New != nil {
				v = m.b.New(p)
			}
			r.loaded = true
			if m.b.Loaded != nil {
				m.b.Loaded(p, v)
			}
		}
	})
	if !queued {
		p.Kick(protocol.C("red", "Servidor ocupado. Entre de novo."))
	}
}

// save queues p's record, if it is loaded and still ours.
func (m *Players[T]) save(p *server.Player) {
	if r := m.of(p); r != nil && r.loaded && !r.handed && m.b.Snapshot != nil {
		if v, ok := m.b.Snapshot(p); ok {
			m.store.Save(m.b.Key(p), v)
		}
	}
}

// Save queues p's record now, after a purchase for instance. Call it on the
// player's world goroutine.
func (m *Players[T]) Save(p *server.Player) { m.save(p) }

// Ready reports whether p's record arrived.
func (m *Players[T]) Ready(p *server.Player) bool {
	r := m.of(p)
	return r != nil && r.loaded && !r.handed
}

// Handover writes p's record and stops saving it, so that another process can
// take the player; false means not now. It is a guilan.Host.Drain ready
// function: do not call it from a world goroutine.
func (m *Players[T]) Handover(p *server.Player) bool {
	reply := make(chan *record, 1)
	// Whoever claims first wins: a request given up on must not run later, or
	// the player would never be saved again.
	var claimed atomic.Bool
	p.Do(func() {
		if !claimed.CompareAndSwap(false, true) {
			return
		}
		var answer *record
		defer func() { reply <- answer }() // also if Snapshot panics
		r := m.of(p)
		if r == nil || !r.loaded {
			answer = &record{}
			return
		}
		if m.b.Busy != nil && m.b.Busy(p) {
			return
		}
		m.save(p)
		r.handed = true
		answer = r
	})
	var r *record
	select {
	case r = <-reply:
	case <-time.After(5 * time.Second):
		if claimed.CompareAndSwap(false, true) {
			return false
		}
		r = <-reply // already running
	}
	if r == nil {
		return false
	}
	if !m.store.Flush() {
		p.Do(func() { r.handed = false })
		return false
	}
	return true
}
