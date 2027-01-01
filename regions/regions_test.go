package regions_test

import (
	"slices"
	"testing"
	"time"

	"github.com/ogudf/guilan"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/regions"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/world"
)

func TestContains(t *testing.T) {
	r := regions.Region{Box: world.AABB{Max: protocol.Vec3{X: 1, Y: 1, Z: 1}}}
	if !r.Contains(protocol.Vec3{}) || r.Contains(protocol.Vec3{X: 1}) || r.Contains(protocol.Vec3{Y: -0.1}) {
		t.Error("contains: the box is half open")
	}
}

func TestHooks(t *testing.T) {
	var set *regions.Set
	f := start(t, func(s *server.Server) { set = regions.Attach(s) })
	var log []string
	allow := false
	note := func(s string) func(*server.Player) { return func(*server.Player) { log = append(log, s) } }
	var remove func()
	f.do(func() {
		remove = set.Add(f.w, regions.Region{
			Box:      world.AABB{Min: protocol.Vec3{X: 4, Z: 0}, Max: protocol.Vec3{X: 8, Y: 320, Z: 8}},
			CanEnter: func(*server.Player) (bool, protocol.Text) { return allow, protocol.T("no") },
			CanLeave: func(*server.Player) (bool, protocol.Text) { return allow, protocol.Text{} },
			Enter:    note("enter"), Leave: note("leave"),
			Step: func(_ *server.Player, b protocol.BlockPos) { log = append(log, "step") },
		})
	})
	y := f.w.Blocks.Spawn.Y
	p := f.player("Ana", protocol.Vec3{X: 1, Y: y, Z: 1})
	f.do(func() {
		log = nil
		move := func(from, to float64) bool {
			e := &server.MoveEvent{Player: p, OnGround: true,
				From: protocol.Location{Vec3: protocol.Vec3{X: from, Y: y, Z: 1}},
				To:   protocol.Location{Vec3: protocol.Vec3{X: to, Y: y, Z: 1}}}
			for _, h := range f.h.Server.Hooks.Move.All() {
				h(e)
			}
			return !e.Cancelled
		}
		if move(1, 5) {
			t.Error("entered a closed region")
		}
		allow = true
		move(1, 5)
		move(5, 5.2) // the same block steps once
		move(5.2, 6)
		allow = false
		if move(6, 1) {
			t.Error("left a closed region")
		}
		allow = true
		move(6, 1)
		if want := []string{"enter", "step", "step", "leave"}; !slices.Equal(log, want) {
			t.Error(log, want)
		}
		log = nil
		// Teleports are never refused.
		allow = false
		for _, h := range f.h.Server.Hooks.Teleport.All() {
			h(p, protocol.Location{Vec3: protocol.Vec3{X: 5, Y: y, Z: 1}})
		}
		for _, h := range f.h.Server.Hooks.LeaveWorld.All() {
			h(p, f.w)
		}
		if want := []string{"enter", "leave"}; !slices.Equal(log, want) {
			t.Error(log, want)
		}
		log = nil
		remove()
		if !move(1, 5) || len(log) != 0 {
			t.Error("removed region still acts", log)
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
