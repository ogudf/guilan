package server_test

import (
	"math"
	"testing"
	"time"

	"github.com/ogudf/guilan"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/world"
)

type fixture struct {
	t *testing.T
	h *guilan.Host
	w *server.World
}

func start(t *testing.T) *fixture {
	f := &fixture{t: t}
	h, err := guilan.Start(guilan.Config{Addr: "127.0.0.1:0", Setup: func(s *server.Server) (err error) {
		f.w, err = s.NewWorld("spawn", world.NewFlat(32, 64))
		return err
	}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { h.Stop(protocol.T("fim"), 3*time.Second) })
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

func (f *fixture) spawn(typ string, at protocol.Vec3) (e *server.Entity) {
	f.do(func() {
		var err error
		if e, err = f.w.SpawnType(typ, protocol.Location{Vec3: at}); err != nil {
			f.t.Error(err)
		}
	})
	if e == nil {
		f.t.FailNow()
	}
	return e
}

// ground is the surface of the flat world.
func (f *fixture) ground() (y float64) {
	f.do(func() { y = f.w.Blocks.Spawn.Y })
	return math.Floor(y)
}
