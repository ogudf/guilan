package guilan_test

import (
	"testing"
	"time"

	"github.com/ogudf/guilan"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/regions"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/sidebar"
	"github.com/ogudf/guilan/tablist"
	"github.com/ogudf/guilan/world"
)

// Regions, void, cooldowns, stock, sidebar layers and the tab list, together.
func TestGameHelpers(t *testing.T) {
	var w *server.World
	var set *regions.Set
	joined := make(chan string, 4)
	h, err := guilan.Start(guilan.Config{Addr: "127.0.0.1:0", Setup: func(s *server.Server) (err error) {
		set = regions.Attach(s)
		tablist.Attach(s, tablist.Options{Joined: func(p *server.Player) protocol.Text {
			joined <- p.Name()
			return protocol.T(p.Name())
		}})
		w, err = s.NewWorld("spawn", world.NewFlat(32, 64))
		return err
	}})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Stop(protocol.T("fim"), 3*time.Second)
	p, err := h.Server.AddVirtualPlayer("aaa", nil, w, w.Blocks.Spawn, protocol.Survival)
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-joined:
	case <-time.After(10 * time.Second):
		t.Fatal("never joined")
	}
	do := func(fn func()) {
		done := make(chan struct{})
		w.Post(func() { defer close(done); fn() })
		<-done
	}
	spawn := w.Blocks.Spawn
	move := func(to protocol.Vec3) {
		p.Input(&protocol.PlayerMove{Pos: to, HasPos: true, OnGround: true})
		time.Sleep(200 * time.Millisecond)
	}
	steps := 0
	do(func() {
		set.Add(w, regions.Region{
			Box:      world.AABB{Min: protocol.Vec3{X: spawn.X + 2, Y: 0, Z: -100}, Max: protocol.Vec3{X: spawn.X + 10, Y: 255, Z: 100}},
			CanEnter: func(p *server.Player) (bool, protocol.Text) { return p.Sneaking(), protocol.T("não") },
			Step:     func(*server.Player, protocol.BlockPos) { steps++ },
		})
	})
	move(spawn.Add(protocol.Vec3{X: 3}))
	do(func() {
		if p.Location().Vec3 != spawn.Vec3 {
			t.Error("entered a closed region", p.Location())
		}
	})
	p.Input(&protocol.EntityAction{Action: protocol.StartSneaking})
	move(spawn.Add(protocol.Vec3{X: 3}))
	move(spawn.Add(protocol.Vec3{X: 3.1}))
	do(func() {
		if steps != 1 {
			t.Error("steps:", steps)
		}
		w.Rules.Void = spawn.Y - 5
	})
	move(spawn.Add(protocol.Vec3{Y: -20}))
	do(func() {
		if p.Location().Vec3 != spawn.Vec3 {
			t.Error("not rescued from the void", p.Location())
		}
		if !p.Cooldown("x", 100) || p.Cooldown("x", 100) {
			t.Error("cooldown")
		}
		inv := p.Inventory()
		inv.Set(server.SlotMain, protocol.Stack(1, 10))
		any := func(protocol.ItemStack) bool { return true }
		if inv.Take(11, any) || !inv.Take(4, any) || inv.Count(any) != 6 {
			t.Error("stock", inv.Count(any))
		}
		a, b := []protocol.Text{protocol.T("a"), protocol.T("b")}, []protocol.Text{protocol.T("c")}
		sidebar.Show(p, "base", protocol.T("t"), a)
		sidebar.Show(p, "duel", protocol.T("d"), b)
		sidebar.Show(p, "base", protocol.T("t"), a) // stays below
		if n := len(sidebar.Lines(p)); n != 1 {
			t.Error("top layer:", n)
		}
		sidebar.Hide(p, "duel")
		if n := len(sidebar.Lines(p)); n != 2 {
			t.Error("layer below:", n)
		}
	})
}
