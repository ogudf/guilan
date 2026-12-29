package combat_test

import (
	"testing"
	"time"

	"github.com/ogudf/guilan"
	"github.com/ogudf/guilan/combat"
	"github.com/ogudf/guilan/items"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/world"
)

type fight struct {
	c      *combat.Manager
	w      *server.World
	a, b   *server.Player
	killer *server.Player
	deaths int
}

func setup(t *testing.T) *fight {
	f := &fight{}
	h, err := guilan.Start(guilan.Config{Addr: "127.0.0.1:0", Setup: func(s *server.Server) (err error) {
		f.c = combat.Attach(s, combat.Options{FallDamage: true, Died: func(_ *server.Entity, k *server.Player, _ map[protocol.UUID]float64) {
			f.killer = k
			f.deaths++
		}})
		f.w, err = s.NewWorld("spawn", world.NewFlat(32, 64))
		return err
	}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { h.Stop(protocol.T("fim"), 3*time.Second) })
	for name, p := range map[string]**server.Player{"aaa": &f.a, "bbb": &f.b} {
		*p, err = h.Server.AddVirtualPlayer(name, nil, f.w, f.w.Blocks.Spawn, protocol.Survival)
		if err != nil {
			t.Fatal(err)
		}
	}
	for end := time.Now().Add(10 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		n := 0
		f.do(func() { n = len(f.w.Players()) })
		if n == 2 {
			return f
		}
		if time.Now().After(end) {
			t.Fatal("players did not arrive")
		}
	}
}

func (f *fight) do(fn func()) {
	done := make(chan struct{})
	f.w.Post(func() { defer close(done); fn() })
	<-done
}

func TestFireDoesDamage(t *testing.T) {
	f := setup(t)
	f.do(func() { f.c.Ignite(f.b.Entity, 3*server.TickRate) })
	time.Sleep(4 * time.Second)
	f.do(func() {
		if h := f.b.Health(); h >= 20 || h < 16 {
			t.Errorf("health after burning: %v", h)
		}
	})
}

// A game that respawns inside OnDeath must still have the death counted.
func TestKillerSurvivesRespawn(t *testing.T) {
	f := setup(t)
	f.do(func() {
		f.b.Entity.OnDeath = func(_, _ *server.Entity) { f.b.SetHealth(20) }
		f.c.Hurt(f.b.Entity, combat.Hit{Amount: 100, Source: f.a.Entity, Kind: items.DamageMelee})
		if f.deaths != 1 || f.killer != f.a {
			t.Errorf("deaths %d, killer %v", f.deaths, f.killer)
		}
		if f.c.Hurt(f.a.Entity, combat.Hit{Amount: 1}) != true || f.c.Hurt(f.a.Entity, combat.Hit{Amount: 1}) != false {
			t.Error("a second hit at once must not count")
		}
	})
}
