package sidebar_test

import (
	"testing"
	"time"

	"github.com/ogudf/guilan"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/sidebar"
	"github.com/ogudf/guilan/world"
)

func TestLayers(t *testing.T) {
	f := start(t, nil)
	p := f.player("Ana", f.w.Blocks.Spawn.Vec3)
	f.do(func() {
		lines := func(want ...string) {
			t.Helper()
			got := sidebar.Lines(p)
			if len(got) != len(want) {
				t.Error("lines", got, want)
				return
			}
			for i := range want {
				if got[i].Text != want[i] {
					t.Error("line", i, got[i].Text, want[i])
				}
			}
		}
		sidebar.Show(p, "lobby", protocol.T("L"), []protocol.Text{protocol.T("a"), protocol.T("b")})
		lines("a", "b")
		sidebar.Show(p, "duel", protocol.T("D"), []protocol.Text{protocol.T("c")})
		lines("c")
		// An update of a covered layer stays on top of nothing.
		sidebar.Show(p, "lobby", protocol.T("L"), []protocol.Text{protocol.T("e")})
		lines("c")
		sidebar.Hide(p, "duel")
		lines("e")
		sidebar.Hide(p, "lobby")
		lines()
		sidebar.Show(p, "big", protocol.T("B"), make([]protocol.Text, 20))
		if n := len(sidebar.Lines(p)); n != 15 {
			t.Error("limit", n)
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
