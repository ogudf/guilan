package edit

import (
	"io"
	"log/slog"
	"testing"
	"time"

	mcnet "github.com/ogudf/guilan/net"
	"github.com/ogudf/guilan/protocol"
	_ "github.com/ogudf/guilan/protocol/v755"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/testbot"
	"github.com/ogudf/guilan/world"
)

// studio is a server with one builder, "Mod", connected.
type studio struct {
	t   *testing.T
	m   *Manager
	srv *server.Server
	p   *server.Player
	s   *session
}

func newStudio(t *testing.T) *studio {
	t.Helper()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := server.New(server.Options{Log: log, ViewDistance: 2})
	if _, err := srv.NewWorld("spawn", world.NewFlat(16, 64)); err != nil {
		t.Fatal(err)
	}
	m := Attach(Options{Server: srv, Log: log, Dir: t.TempDir(), IsAdmin: func(*server.Player) bool { return true }})
	l, err := mcnet.Listen("127.0.0.1:0", mcnet.Config{Backend: srv, Log: log, Options: func() mcnet.Options {
		return mcnet.Options{CompressionThreshold: 256}
	}})
	if err != nil {
		t.Fatal(err)
	}
	if err := srv.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		l.StopAccepting()
		srv.Stop(protocol.T("fim"), 3*time.Second)
		l.Close(3 * time.Second)
	})
	b, err := testbot.Dial(l.Addr().String(), testbot.Options{Name: "Mod"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	if err := b.Spawned(); err != nil {
		t.Fatal(err)
	}
	f := &studio{t: t, m: m, srv: srv, p: srv.Player("Mod")}
	f.s = m.session(f.p)
	return f
}

// do runs fn on the world goroutine of the builder.
func (f *studio) do(fn func(w *server.World)) {
	f.t.Helper()
	done := make(chan struct{})
	f.p.Do(func() {
		defer close(done)
		fn(f.p.World())
	})
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		f.t.Fatal("world stuck")
	}
}

func (f *studio) until(what string, ok func(w *server.World) bool) {
	f.t.Helper()
	for end := time.Now().Add(10 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		var got bool
		f.do(func(w *server.World) { got = ok(w) })
		if got {
			return
		}
		if time.Now().After(end) {
			f.t.Fatal("never:", what)
		}
	}
}

// press clicks a slot of the open menu. World goroutine.
func (f *studio) press(slot int) {
	if !f.m.click(f.p, &protocol.ClickWindow{WindowID: f.s.menu.Window(f.p.ID()), Slot: int16(slot)}) {
		f.t.Error("no menu to press", slot)
	}
}

// shown is the title of the open menu, "" if none. World goroutine.
func (f *studio) shown() string {
	m, _ := f.s.menu.Shown(f.p.ID())
	return m.Title.Plain()
}

// build turns build mode on and selects a 3x3x3 box of air above the floor.
func (f *studio) build() {
	f.t.Helper()
	f.do(func(*server.World) {
		f.p.Teleport(nil, protocol.At(0.5, 65, 0.5))
		if !f.m.enterBuild(f.p) {
			f.t.Error("not building")
		}
		f.m.setPos(f.p, f.s, 0, pos{X: 2, Y: 65, Z: 2})
		f.m.setPos(f.p, f.s, 1, pos{X: 4, Y: 67, Z: 4})
	})
}
