package containers_test

import (
	"testing"
	"time"

	"github.com/ogudf/guilan"
	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/world"
)

// A hopper feeds a furnace from above and another empties it into a chest.
func TestSmeltingLine(t *testing.T) {
	var w *server.World
	h, err := guilan.Start(guilan.Config{Addr: "127.0.0.1:0", Containers: true, Setup: func(s *server.Server) (err error) {
		w, err = s.NewWorld("spawn", world.NewFlat(8, 64))
		return err
	}})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Stop(protocol.T("fim"), 3*time.Second)
	at := func(y int32) protocol.BlockPos { return protocol.BlockPos{X: 1, Y: y, Z: 1} }
	chest, out, furnace, in := at(70), at(71), at(72), at(73)
	in2 := at(74)
	item := func(n string, c int) protocol.ItemStack { return protocol.Stack(mcdata.ItemID(n), c) }
	do := func(fn func()) {
		done := make(chan struct{})
		w.Post(func() { fn(); close(done) })
		<-done
	}
	do(func() {
		w.SetBlock(chest, mcdata.State("chest"))
		w.SetBlock(out, mcdata.State("hopper")) // faces down by default
		w.SetBlock(furnace, mcdata.State("furnace"))
		w.SetBlock(in, mcdata.State("hopper"))
		w.SetBlock(in2, mcdata.State("chest"))
		h.Containers.Slots(w, in2)[0] = item("raw_iron", 2)
		h.Containers.Slots(w, furnace)[1] = item("coal", 1)
		h.Containers.Slots(w, out) // hoppers run once known
		h.Containers.Slots(w, in)
	})
	for end := time.Now().Add(40 * time.Second); ; time.Sleep(200 * time.Millisecond) {
		var got protocol.ItemStack
		do(func() { got = h.Containers.Slots(w, chest)[0] })
		if got.ID == mcdata.ItemID("iron_ingot") && got.Count == 2 {
			return
		}
		if time.Now().After(end) {
			t.Fatal("chest has", got)
		}
	}
}
