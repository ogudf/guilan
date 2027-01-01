package containers_test

import (
	"testing"
	"time"

	"github.com/ogudf/guilan/containers"
	"github.com/ogudf/guilan/drops"
	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/world"
)

func TestRedstoneContainers(t *testing.T) {
	srv := server.New(server.Options{Redstone: true})
	w, err := srv.NewWorld("spawn", world.NewFlat(8, 64))
	if err != nil {
		t.Fatal(err)
	}
	boxes, ground := containers.Attach(srv), drops.Attach(srv)
	boxes.Drop = ground.Drop
	if err := srv.Start(); err != nil {
		t.Fatal(err)
	}
	defer srv.Stop(protocol.T("fim"), 3*time.Second)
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
	at := func(x, z int32) protocol.BlockPos { return protocol.BlockPos{X: x, Y: 65, Z: z} }
	stack := func(n string, c int) protocol.ItemStack { return protocol.Stack(mcdata.ItemID(n), c) }
	do(func() {
		// A dropper into a hopper, a comparator reading the hopper.
		w.SetBlock(at(0, 0), mcdata.StateWith("dropper", "facing", "east"))
		w.SetBlock(at(1, 0), mcdata.StateWith("hopper", "facing", "down"))
		w.SetBlock(at(1, 1), mcdata.StateWith("comparator", "facing", "north"))
		w.SetBlock(at(1, 2), mcdata.State("redstone_wire"))
		// A crafter turning a log into planks, into a chest.
		w.SetBlock(at(0, 4), mcdata.StateWith("crafter", "orientation", "east_up"))
		w.SetBlock(at(1, 4), mcdata.State("chest"))
	})
	wait("containers", func() bool {
		return boxes.Slots(w, at(0, 0)) != nil && boxes.Slots(w, at(0, 4)) != nil && boxes.Slots(w, at(1, 4)) != nil
	})
	do(func() {
		boxes.Slots(w, at(0, 0))[0] = stack("stone", 3)
		boxes.Slots(w, at(0, 4))[4] = stack("oak_log", 1)
		w.SetBlock(at(-1, 0), mcdata.State("redstone_block"))
		w.SetBlock(at(-1, 4), mcdata.State("redstone_block"))
	})
	wait("dropped into the hopper", func() bool { return boxes.Slots(w, at(1, 0))[0].Count == 1 })
	wait("comparator", func() bool { return mcdata.Property(w.Block(at(1, 2)), "power") != "0" })
	wait("crafted", func() bool {
		it := boxes.Slots(w, at(1, 4))[0]
		return !it.Empty() && mcdata.ItemName(it.ID) == "oak_planks" && it.Count == 4
	})
}
