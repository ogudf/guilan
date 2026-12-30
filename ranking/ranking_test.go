package ranking_test

import (
	"testing"
	"time"

	"github.com/ogudf/guilan"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/ranking"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/world"
)

func TestTopAndLines(t *testing.T) {
	in := []ranking.Entry{{"c", 5}, {"z", 0}, {"a", 5}, {"b", 9}, {"n", -1}}
	top := ranking.Top(in, 2)
	if len(top) != 2 || top[0].Name != "b" || top[1].Name != "a" || in[0].Name != "c" {
		t.Error("top", top, in)
	}
	lines := ranking.Lines(protocol.T("t"), in, 4, nil)
	for i, want := range []string{"t", "1. b · 9", "2. a · 5", "3. c · 5", "4. -"} {
		if lines[i].Text != want {
			t.Error(i, lines[i].Text, want)
		}
	}
	if l := ranking.Lines(protocol.T("t"), in, 1, func(int64) string { return "x" }); l[1].Text != "1. b · x" {
		t.Error("score", l[1].Text)
	}
}

func TestBoard(t *testing.T) {
	f := start(t, nil)
	f.do(func() {
		at := protocol.Vec3{X: 1, Y: 80, Z: 1}
		count := func() int { return len(f.w.EntitiesNear(at, 3)) }
		b := ranking.NewBoard(f.w, at, protocol.T("a"), protocol.T("b"), protocol.T("c"))
		if count() != 3 {
			t.Error("spawned", count())
		}
		b.Set(protocol.T("d"))
		if count() != 1 {
			t.Error("trimmed", count())
		}
		b.Set()
		if count() != 0 {
			t.Error("removed", count())
		}
	})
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
