package plugin

import (
	"cmp"
	"reflect"
	"slices"
	"sync/atomic"

	"github.com/ogudf/guilan/server"
)

// Priority orders the listeners of one event: the highest runs first. See
// server.Hook.
type Priority = server.Priority

// The ten levels.
const (
	Lowest      = server.Lowest // the default
	VeryLow     = server.VeryLow
	Low         = server.Low
	BelowNormal = server.BelowNormal
	Normal      = server.Normal
	AboveNormal = server.AboveNormal
	High        = server.High
	VeryHigh    = server.VeryHigh
	Highest     = server.Highest
	Max         = server.Max
)

type listener struct {
	owner *Context
	kind  reflect.Type
	level Priority
	order uint64 // of registration
	call  func(any) bool
}

var registrations atomic.Uint64

// Listen runs fn on every event of type E given to Call, the server's ones
// included (see the types of this package). E is any type, normally a pointer
// to a struct, so that listeners can change it; a plugin declares its own and
// exports it for the others. E is matched exactly, not by interface.
//
// Listeners run from Max to Lowest (the default) and, within one priority, the
// last registered first. One that returns false stops the chain: the ones after
// it do not run, and neither does the server's behaviour, for an event with
// server.Cancel is cancelled and a click is handled. Events that only tell what
// happened just stop reaching the other listeners.
func Listen[E any](c *Context, fn func(E) bool, at ...Priority) {
	p := Lowest
	if len(at) > 0 {
		p = min(max(at[0], Lowest), Max)
	}
	c.mu.Lock()
	if c.off {
		c.mu.Unlock()
		return
	}
	c.listeners = append(c.listeners, &listener{owner: c, kind: reflect.TypeFor[E](), level: p,
		order: registrations.Add(1), call: func(ev any) bool { return fn(ev.(E)) }})
	live := c.live
	if join := c.manager.joins[reflect.TypeFor[E]()]; join != nil {
		c.removers = append(c.removers, join(c, func(ev any) bool { return fn(ev.(E)) }, p))
	}
	c.mu.Unlock()
	if live {
		c.manager.index()
	}
}

// Call hands ev to its listeners on this goroutine and returns it, to check
// what they did with it:
//
//	if plugin.Call(c, &SellEvent{Player: p, Price: 10}).Cancelled {
//		return
//	}
//
// Calling an event of the server only tells the listeners: it does not do what
// the event is about.
func Call[E any](c *Context, ev E) E {
	c.manager.fire(ev)
	return ev
}

func (m *Manager) listening(t reflect.Type) []*listener {
	if table := m.table.Load(); table != nil {
		return (*table)[t]
	}
	return nil
}

func (m *Manager) fire(ev any) {
	for _, l := range m.listening(reflect.TypeOf(ev)) {
		next := true // a listener that panics does not stop the chain
		l.owner.guard(func() {
			if next = l.call(ev); !next {
				stop(ev)
			}
		})
		if !next {
			return
		}
	}
}

// stop refuses what ev is about.
func stop(ev any) {
	switch e := ev.(type) {
	case *ClickEvent:
		e.Handled = true
	case interface{ SetCancelled() }:
		e.SetCancelled()
	}
}

// emit fires a server event, building it only if someone listens.
func emit[E any](m *Manager, build func() E) {
	if len(m.listening(reflect.TypeFor[E]())) > 0 {
		m.fire(build())
	}
}

// index rebuilds the table read by fire. No Context.mu may be held.
func (m *Manager) index() {
	m.indexMu.Lock()
	defer m.indexMu.Unlock()
	var all []*listener
	for _, c := range append([]*Context{m.game}, *m.enabled.Load()...) {
		c.mu.RLock()
		if c.live {
			all = append(all, c.listeners...)
		}
		c.mu.RUnlock()
	}
	slices.SortFunc(all, func(a, b *listener) int {
		return cmp.Or(cmp.Compare(b.level, a.level), cmp.Compare(b.order, a.order))
	})
	table := map[reflect.Type][]*listener{}
	for _, l := range all {
		table[l.kind] = append(table[l.kind], l)
	}
	m.table.Store(&table)
}
