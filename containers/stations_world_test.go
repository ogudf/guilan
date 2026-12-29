package containers_test

import (
	"testing"
	"time"

	"github.com/ogudf/guilan"
	"github.com/ogudf/guilan/containers"
	"github.com/ogudf/guilan/drops"
	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/world"
)

// Closing, breaking the block and leaving the world give the inputs back once.
func TestStationGivesBack(t *testing.T) {
	var w, other *server.World
	h, err := guilan.Start(guilan.Config{Addr: "127.0.0.1:0", Containers: true, Setup: func(s *server.Server) (err error) {
		if w, err = s.NewWorld("spawn", world.NewFlat(8, 64)); err == nil {
			other, err = s.NewWorld("other", world.NewFlat(8, 64))
		}
		return err
	}})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Stop(protocol.T("fim"), 3*time.Second)
	table := protocol.BlockPos{X: 1, Y: 65, Z: 0}
	p, err := h.Server.AddVirtualPlayer("Ana", nil, w, protocol.Location{Vec3: protocol.Vec3{X: 0.5, Y: 65, Z: 0.5}}, protocol.Survival)
	if err != nil {
		t.Fatal(err)
	}
	do := func(on *server.World, fn func()) {
		done := make(chan struct{})
		on.Post(func() { fn(); close(done) })
		<-done
	}
	wait := func(on *server.World, what string, ok func() bool) {
		for end := time.Now().Add(5 * time.Second); ; time.Sleep(50 * time.Millisecond) {
			got := false
			do(on, func() { got = ok() })
			if got {
				return
			}
			if time.Now().After(end) {
				t.Fatal("timeout:", what)
			}
		}
	}
	sword := mcdata.ItemID("diamond_sword")
	has := func() (n int) {
		for i := range server.InventorySize {
			if it := p.Inventory().Get(i); it.ID == sword {
				n += int(it.Count)
			}
		}
		return
	}
	// put opens the table and shift-clicks the sword into it.
	var window byte
	put := func() {
		window++
		p.Input(&protocol.PlayerPlace{Pos: table, Face: protocol.FaceWest})
		c := &protocol.ClickWindow{}
		c.WindowID, c.Mode, c.Slot = window, 1, 27+27 // first hotbar slot
		p.Input(c)
		wait(w, "sword in the table", func() bool { return has() == 0 })
	}
	wait(w, "join", func() bool { return p.World() == w })
	do(w, func() {
		w.SetBlock(table, mcdata.State("smithing_table"))
		p.Inventory().Set(server.SlotHotbar, protocol.Stack(sword, 1))
	})

	put()
	p.Input(&protocol.ClosedWindow{WindowID: window})
	wait(w, "back on close", func() bool { return has() == 1 })

	put()
	do(w, func() { w.SetBlock(table, 0) })
	wait(w, "back on break", func() bool { return has() == 1 })
	do(w, func() { w.SetBlock(table, mcdata.State("smithing_table")) })

	put()
	do(w, func() { p.Transfer(other, protocol.Location{Vec3: protocol.Vec3{X: 0.5, Y: 65, Z: 0.5}}) })
	wait(other, "back on leaving", func() bool { return p.World() == other && has() == 1 })
}

// A shulker box keeps its contents when broken and placed again, once.
func TestShulkerKeepsContents(t *testing.T) {
	// A bare server: the guilan's build protection would refuse the placement.
	srv := server.New(server.Options{})
	w, err := srv.NewWorld("spawn", world.NewFlat(8, 64))
	if err != nil {
		t.Fatal(err)
	}
	boxed, ground := containers.Attach(srv), drops.Attach(srv)
	boxed.Drop, ground.Skip = ground.Drop, containers.DropsItself
	if err := srv.Start(); err != nil {
		t.Fatal(err)
	}
	defer srv.Stop(protocol.T("fim"), 3*time.Second)
	floor, at := protocol.BlockPos{X: 2, Y: 64, Z: 0}, protocol.BlockPos{X: 2, Y: 65, Z: 0}
	p, err := srv.AddVirtualPlayer("Ana", nil, w, protocol.Location{Vec3: protocol.Vec3{X: 0.5, Y: 65, Z: 0.5}}, protocol.Survival)
	if err != nil {
		t.Fatal(err)
	}
	do := func(fn func()) {
		done := make(chan struct{})
		w.Post(func() { fn(); close(done) })
		<-done
	}
	wait := func(what string, ok func() bool) {
		for end := time.Now().Add(5 * time.Second); ; time.Sleep(50 * time.Millisecond) {
			got := false
			do(func() { got = ok() })
			if got {
				return
			}
			if time.Now().After(end) {
				t.Fatal("timeout:", what)
			}
		}
	}
	// boxes counts the box items lying around or carried.
	boxes := func() (n int, last protocol.ItemStack) {
		for _, e := range w.Entities() {
			if it, ok := drops.Stack(e); ok {
				n += int(it.Count)
				last = it
			}
		}
		return
	}
	wait("join", func() bool { return p.World() == w })
	do(func() {
		p.Inventory().Set(server.SlotHotbar, protocol.Stack(mcdata.ItemID("shulker_box"), 1))
	})
	place := func() {
		p.Input(&protocol.PlayerPlace{Pos: floor, Face: protocol.FaceTop})
		wait("placed", func() bool { return mcdata.BlockName(w.Block(at)) == "shulker_box" })
	}
	dig := func() {
		p.Input(&protocol.PlayerDig{Status: protocol.DigStart, Pos: at, Face: protocol.FaceTop})
		p.Input(&protocol.PlayerDig{Status: protocol.DigFinish, Pos: at, Face: protocol.FaceTop})
		wait("broken", func() bool { return w.Block(at) == 0 })
	}
	place()
	do(func() { boxed.Slots(w, at)[3] = protocol.Stack(mcdata.ItemID("diamond"), 5) })
	dig()
	var box protocol.ItemStack
	do(func() {
		var n int
		if n, box = boxes(); n != 1 || box.Extra == nil {
			t.Error("dropped", n, box)
		}
		for _, e := range w.Entities() {
			if _, ok := drops.Stack(e); ok {
				e.Remove()
			}
		}
		p.Inventory().Set(server.SlotHotbar, box)
	})
	place()
	do(func() {
		if got := boxed.Slots(w, at)[3]; got.Count != 5 {
			t.Error("restored", got)
		}
	})
}
