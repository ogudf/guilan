package mobs_test

import (
	"math"
	"testing"
	"time"

	"github.com/ogudf/guilan"
	"github.com/ogudf/guilan/mobs"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/world"
)

func (f *fixture) spawn(at protocol.Vec3) (e *server.Entity) {
	f.do(func() { e, _ = f.w.SpawnType("zombie", protocol.Location{Vec3: at}) })
	if e == nil {
		f.t.Fatal("no zombie")
	}
	return e
}

func TestChaser(t *testing.T) {
	f := start(t, nil)
	y := f.w.Blocks.Spawn.Y
	mob := f.spawn(protocol.Vec3{X: 2, Y: y, Z: 2})
	hits := 0
	f.do(func() {
		mobs.Chaser{Speed: 0.3, Name: protocol.T("Zé"), Recover: true,
			Hit: func(*server.Entity, *server.Player) { hits++ }}.Start(mob)
		if mob.Physics == nil {
			t.Error("no physics")
		}
		mob.SetHealth(5)
	})
	f.eventually("recovers without a target", func() bool { return mob.Health() == mob.MaxHealth() })
	p := f.player("Ana", protocol.Vec3{X: 8, Y: y, Z: 2})
	f.eventually("reaches and hits", func() bool { return hits > 0 })
	f.do(func() {
		if d := p.Location().Distance(mob.Location().Vec3); d > 1.9 {
			t.Error("distance", d)
		}
	})
}

func TestChaserReturnsHome(t *testing.T) {
	f := start(t, nil)
	y := f.w.Blocks.Spawn.Y
	mob := f.spawn(protocol.Vec3{X: 20, Y: y, Z: 20})
	home := protocol.Vec3{X: 2, Y: y, Z: 2}
	f.do(func() {
		mobs.Chaser{Area: world.AABB{Max: protocol.Vec3{X: 8, Y: 320, Z: 8}}, Home: home}.Start(mob)
	})
	f.eventually("home", func() bool { return mob.Location().Distance(home) < 1 })
}

func TestHealthTagAndRespawn(t *testing.T) {
	f := start(t, nil)
	at := protocol.Location{Vec3: f.w.Blocks.Spawn.Vec3}
	var born []*server.Entity
	died := 0
	var stop func()
	f.do(func() {
		stop = mobs.Respawn(f.w, 1, func() *server.Entity {
			e, _ := f.w.SpawnType("zombie", at)
			e.OnDeath = func(*server.Entity, *server.Entity) { died++ }
			born = append(born, e)
			return e
		})
		mobs.HealthTag(born[0], protocol.T("Zé"))
		if n := born[0].Meta().CustomName; n == nil || n.Text != "Zé · 20❤" {
			t.Error("tag", n)
		}
		born[0].Kill()
	})
	f.eventually("respawns", func() bool { return len(born) == 2 && died == 1 })
	f.do(func() { stop(); born[1].Kill() })
	var n int
	f.eventually("waits", func() bool { n++; return n > 10 })
	f.do(func() {
		if len(born) != 2 {
			t.Error("respawned after stop", len(born))
		}
	})
}

func TestFollow(t *testing.T) {
	f := start(t, nil)
	y := f.w.Blocks.Spawn.Y
	e := f.spawn(protocol.Vec3{X: 2, Y: y, Z: 2})
	done := false
	ends := []protocol.Vec3{{X: 4, Y: y, Z: 2}, {X: 4, Y: y, Z: 5}}
	f.do(func() { mobs.Follow(e, 0.5, ends, func() { done = true }) })
	f.eventually("done", func() bool { return done })
	f.do(func() {
		if d := e.Location().Distance(ends[1]); math.Abs(d) > 0.01 {
			t.Error("end", d)
		}
		if e.Tick != nil {
			t.Error("tick not restored")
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
