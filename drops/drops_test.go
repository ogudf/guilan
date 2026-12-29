package drops_test

import (
	"testing"
	"time"

	"github.com/ogudf/guilan"
	"github.com/ogudf/guilan/drops"
	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/testbot"
	"github.com/ogudf/guilan/world"
)

func item(n string, c int) protocol.ItemStack { return protocol.Stack(mcdata.ItemID(n), c) }

func TestLoot(t *testing.T) {
	got := drops.Loot(mcdata.State("stone"), item("wooden_pickaxe", 1))
	if len(got) != 1 || got[0].ID != mcdata.ItemID("cobblestone") {
		t.Fatal(got)
	}
	if got := drops.Loot(mcdata.State("stone"), protocol.ItemStack{}); got != nil {
		t.Fatal("stone by hand", got)
	}
}

func TestFallMergePickup(t *testing.T) {
	var w *server.World
	h, err := guilan.Start(guilan.Config{Addr: "127.0.0.1:0", Drops: true, Setup: func(s *server.Server) (err error) {
		w, err = s.NewWorld("spawn", world.NewFlat(32, 64))
		return err
	}})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Stop(protocol.T("fim"), 3*time.Second)
	do := func(fn func()) {
		done := make(chan struct{})
		w.Post(func() { fn(); close(done) })
		<-done
	}
	eventually := func(what string, ok func() bool) {
		t.Helper()
		for end := time.Now().Add(10 * time.Second); ; time.Sleep(50 * time.Millisecond) {
			var done bool
			do(func() { done = ok() })
			if done {
				return
			}
			if time.Now().After(end) {
				t.Fatal(what)
			}
		}
	}
	lying := func() (n, count int, y float64) {
		for _, e := range w.Entities() {
			if it, ok := drops.Stack(e); ok {
				n, count, y = n+1, count+int(it.Count), e.Location().Y
			}
		}
		return
	}
	// Far from where players join.
	at := protocol.Vec3{X: 20.5, Y: 70, Z: 20.5}
	do(func() {
		for range 3 {
			h.Drops.Drop(w, at, item("coal", 5))
		}
	})
	eventually("fall and merge", func() bool {
		n, count, y := lying()
		return n >= 1 && count == 15 && y < 65.2
	})
	b, err := testbot.Dial(h.Addr(), testbot.Options{Name: "Ana"})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	if err := b.Spawned(); err != nil {
		t.Fatal(err)
	}
	go func() { // keep answering the server
		for range 200 {
			b.Spawned()
			time.Sleep(50 * time.Millisecond)
		}
	}()
	do(func() { h.Drops.Drop(w, w.Blocks.Spawn.Vec3, item("stick", 3)) })
	eventually("pickup", func() bool {
		for _, p := range w.Players() {
			for slot := range server.InventorySize {
				if it := p.Inventory().Get(slot); it.ID == mcdata.ItemID("stick") && it.Count == 3 {
					return true
				}
			}
		}
		return false
	})
}
