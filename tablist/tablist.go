// Package tablist keeps each client's player list, header and footer, and
// announces who arrives and leaves. Do not use it together with another owner
// of PlayerInfo packets (package rooms is one).
package tablist

import (
	"reflect"
	"sync"

	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

// Options are all optional. The functions may run on any world goroutine or on
// the coordinator, so they must only use thread safe methods.
type Options struct {
	// Visible says whether viewer lists p; nil lists those in the same world.
	Visible func(viewer, p *server.Player) bool
	// Name is how viewer sees p; nil shows the plain name.
	Name func(viewer, p *server.Player) protocol.Text
	// Header gives the text above and below the list.
	Header func(p *server.Player) (header, footer protocol.Text)
	// Joined and Left are broadcast messages; nil says nothing.
	Joined, Left func(p *server.Player) protocol.Text
}

// List is the tab list of a server.
type List struct {
	s   *server.Server
	opt Options

	mu    sync.Mutex
	views map[*server.Player]*view
}

type view struct {
	shown          map[protocol.UUID]protocol.Text
	header, footer protocol.Text
	arrived        bool
}

// Attach registers the hooks; call it in Setup. The list refreshes every
// second, and at once on a change of world.
func Attach(s *server.Server, opt Options) *List {
	if opt.Visible == nil {
		opt.Visible = func(v, p *server.Player) bool { return v.World() == p.World() }
	}
	l := &List{s: s, opt: opt, views: map[*server.Player]*view{}}
	s.Hooks.EnterWorld = append(s.Hooks.EnterWorld, func(p *server.Player, _ *server.World) { l.enter(p) })
	s.Hooks.Quit = append(s.Hooks.Quit, l.quit)
	s.Hooks.SkinChanged = append(s.Hooks.SkinChanged, l.skin)
	s.Every(server.TickRate, l.Refresh)
	return l
}

func (l *List) enter(p *server.Player) {
	l.mu.Lock()
	v := l.views[p]
	if v == nil {
		v = &view{shown: map[protocol.UUID]protocol.Text{}}
		l.views[p] = v
	}
	// The login rooms do not count as arriving.
	first := !v.arrived && !p.Restricted()
	v.arrived = v.arrived || first
	l.sync()
	l.mu.Unlock()
	if first && l.opt.Joined != nil {
		l.s.Broadcast(l.opt.Joined(p))
	}
}

func (l *List) quit(p *server.Player) {
	l.mu.Lock()
	v := l.views[p]
	delete(l.views, p)
	l.sync()
	l.mu.Unlock()
	if v != nil && v.arrived && l.opt.Left != nil {
		l.s.Broadcast(l.opt.Left(p))
	}
}

func (l *List) skin(p *server.Player) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for o, v := range l.views {
		if _, ok := v.shown[p.ID()]; ok {
			remove(o, p.ID())
			delete(v.shown, p.ID())
		}
	}
	l.sync()
}

// Refresh brings every client up to date (any goroutine).
func (l *List) Refresh() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.sync()
}

func remove(p *server.Player, id protocol.UUID) {
	p.Send(&protocol.PlayerInfo{Action: protocol.InfoRemove, Entries: []protocol.PlayerInfoEntry{{UUID: id}}})
}

func (l *List) sync() {
	for viewer, v := range l.views {
		want := map[protocol.UUID]bool{}
		for p := range l.views {
			if p != viewer && !l.opt.Visible(viewer, p) {
				continue
			}
			want[p.ID()] = true
			name := protocol.T(p.Name())
			if l.opt.Name != nil {
				name = l.opt.Name(viewer, p)
			}
			old, ok := v.shown[p.ID()]
			entry := protocol.PlayerInfoEntry{UUID: p.ID(), Name: p.Name(), Properties: p.Properties(),
				GameMode: p.GameMode(), Ping: int32(p.Ping()), DisplayName: &name}
			switch {
			case !ok:
				viewer.Send(&protocol.PlayerInfo{Action: protocol.InfoAdd, Entries: []protocol.PlayerInfoEntry{entry}})
			case !reflect.DeepEqual(old, name):
				viewer.Send(&protocol.PlayerInfo{Action: protocol.InfoDisplayName, Entries: []protocol.PlayerInfoEntry{entry}})
			}
			v.shown[p.ID()] = name
		}
		for id := range v.shown {
			if !want[id] {
				remove(viewer, id)
				delete(v.shown, id)
			}
		}
		if l.opt.Header == nil {
			continue
		}
		h, f := l.opt.Header(viewer)
		if !reflect.DeepEqual(h, v.header) || !reflect.DeepEqual(f, v.footer) {
			v.header, v.footer = h, f
			viewer.Send(&protocol.TabHeader{Header: h, Footer: f})
		}
	}
}
