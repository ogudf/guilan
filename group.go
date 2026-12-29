package guilan

import (
	"strings"
	"sync"
	"sync/atomic"
	"time"

	mcnet "github.com/ogudf/guilan/net"
)

// Group joins servers of one process: players go from one to another with the
// commands of Config.Links, staying on the connection they made. Each server
// keeps its own port, configuration, hooks, commands and events.
type Group struct {
	eid   atomic.Int32
	mu    sync.Mutex
	hosts map[string]*Host // by Config.Name
	names map[string]bool  // nicks connected to any of them
	// ending: the process is shutting down, nothing is kept.
	ending atomic.Bool
	parked []*mcnet.Listener // of servers turned off, with connections still up
}

// Shutdown says the whole process is ending: servers stopped from now on
// disconnect everyone instead of keeping their connections. Call it before
// stopping them, and Close after.
func (g *Group) Shutdown() { g.ending.Store(true) }

// Ending reports Shutdown.
func (g *Group) Ending() bool { return g.ending.Load() }

// Close cuts the connections left by servers that were turned off, waiting at
// most timeout for each.
func (g *Group) Close(timeout time.Duration) {
	g.mu.Lock()
	parked := g.parked
	g.parked = nil
	g.mu.Unlock()
	for _, l := range parked {
		l.Close(timeout)
	}
}

// park closes the port of l and keeps its connections.
func (g *Group) park(l *mcnet.Listener) {
	l.StopAccepting()
	g.mu.Lock()
	defer g.mu.Unlock()
	g.parked = append(g.parked, l)
}

func (g *Group) empty() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return len(g.names) == 0
}

// NewGroup creates an empty group, for Config.Group.
func NewGroup() *Group { return &Group{hosts: map[string]*Host{}, names: map[string]bool{}} }

// Host is the running server of name, or nil.
func (g *Group) Host(name string) *Host {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.hosts[name]
}

// claim holds a nick in the whole group.
func (g *Group) claim(name string) (func(), bool) {
	key := strings.ToLower(name)
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.names[key] {
		return nil, false
	}
	g.names[key] = true
	return func() {
		g.mu.Lock()
		defer g.mu.Unlock()
		delete(g.names, key)
	}, true
}

func (g *Group) set(name string, h *Host) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.hosts[name] = h
}

func (g *Group) remove(h *Host) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.hosts[h.cfg.Name] == h {
		delete(g.hosts, h.cfg.Name)
	}
}
