package plugin

import (
	"reflect"
	"slices"
)

// Priority orders the listeners of one event, as in Bukkit: lowest first, so
// that the higher ones have the last word on Cancelled and other fields.
type Priority int

const (
	Lowest Priority = iota - 2
	Low
	Normal // the default
	High
	Highest
	Monitor // only to watch the outcome: change nothing
)

type listener struct {
	owner *Context
	kind  reflect.Type
	level Priority
	call  func(any)
}

// Listen runs fn on every event of type E given to Call, the server's ones
// included (see the types of this package). E is any type, normally a pointer
// to a struct, so that listeners can change it; a plugin declares its own and
// exports it for the others. Listeners run by priority and, within one, those
// of the game and then of the plugins in load order. E is matched exactly, not
// by interface.
func Listen[E any](c *Context, fn func(E), at ...Priority) {
	p := Normal
	if len(at) > 0 {
		p = min(max(at[0], Lowest), Monitor)
	}
	c.mu.Lock()
	if c.off {
		c.mu.Unlock()
		return
	}
	c.listeners = append(c.listeners, &listener{owner: c, kind: reflect.TypeFor[E](), level: p,
		call: func(ev any) { fn(ev.(E)) }})
	live := c.live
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
		l.owner.guard(func() { l.call(ev) })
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
	slices.SortStableFunc(all, func(a, b *listener) int { return int(a.level - b.level) })
	table := map[reflect.Type][]*listener{}
	for _, l := range all {
		table[l.kind] = append(table[l.kind], l)
	}
	m.table.Store(&table)
}
