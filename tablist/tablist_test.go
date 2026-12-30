package tablist_test

import (
	"sync"
	"testing"
	"time"

	"github.com/ogudf/guilan"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/tablist"
	"github.com/ogudf/guilan/world"
)

func TestList(t *testing.T) {
	var mu sync.Mutex
	calls := map[string]int{}
	count := func(k string) { mu.Lock(); calls[k]++; mu.Unlock() }
	got := func(k string) int { mu.Lock(); defer mu.Unlock(); return calls[k] }
	var list *tablist.List
	f := start(t, func(s *server.Server) {
		list = tablist.Attach(s, tablist.Options{
			Name: func(v, p *server.Player) protocol.Text { count(v.Name() + ">" + p.Name()); return protocol.T(p.Name()) },
			Header: func(*server.Player) (protocol.Text, protocol.Text) {
				count("header")
				return protocol.T("h"), protocol.T("f")
			},
			Joined: func(p *server.Player) protocol.Text { count("join " + p.Name()); return protocol.T("+") },
			Left:   func(p *server.Player) protocol.Text { count("left " + p.Name()); return protocol.T("-") },
		})
	})
	at := f.w.Blocks.Spawn.Vec3
	f.player("Ana", at)
	b := f.player("Bia", at)
	f.eventually("both listed", func() bool { list.Refresh(); return got("Ana>Bia") > 0 && got("Bia>Ana") > 0 })
	if got("join Ana") != 1 || got("join Bia") != 1 || got("header") == 0 {
		t.Error("joined", calls)
	}
	b.Kick(protocol.T("bye"))
	f.eventually("left", func() bool { return got("left Bia") == 1 })
}

type fixture struct {
	t *testing.T
	h *guilan.Host
	w *server.World
}

func start(t *testing.T, attach func(*server.Server)) *fixture {
	f := &fixture{t: t}
	h, err := guilan.Start(guilan.Config{Addr: "127.0.0.1:0", Setup: func(s *server.Server) (err error) {
		if attach != nil {
			attach(s)
		}
		f.w, err = s.NewWorld("spawn", world.NewFlat(32, 64))
		return err
	}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { h.Stop(protocol.T("end"), 3*time.Second) })
	f.h = h
	return f
}

func (f *fixture) do(fn func()) {
	done := make(chan struct{})
	f.w.Post(func() { defer close(done); fn() })
	<-done
}

func (f *fixture) eventually(what string, ok func() bool) {
	f.t.Helper()
	for end := time.Now().Add(10 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		var done bool
		f.do(func() { done = ok() })
		if done {
			return
		}
		if time.Now().After(end) {
			f.t.Fatal("timeout: " + what)
		}
	}
}

func (f *fixture) player(name string, at protocol.Vec3) *server.Player {
	f.t.Helper()
	p, err := f.h.Server.AddVirtualPlayer(name, nil, f.w, protocol.Location{Vec3: at}, protocol.Survival)
	if err != nil {
		f.t.Fatal(err)
	}
	f.eventually(name+" joins", func() bool { return p.World() == f.w })
	return p
}
