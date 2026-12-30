package items

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/world"
)

func TestFluids(t *testing.T) {
	w := world.New()
	for x := range int32(21) {
		for z := range int32(21) {
			w.SetBlock(protocol.BlockPos{X: x - 10, Z: z - 10}, mcdata.State("cobblestone"))
		}
	}
	bound := int32(100)
	f := &Fluids{World: w, Allow: func(p protocol.BlockPos) bool { return p.Y > 0 && p.X <= bound }}
	src := protocol.BlockPos{Y: 1}
	count := func() (n int) {
		for x := range int32(21) {
			for z := range int32(21) {
				if mcdata.BlockName(w.Block(protocol.BlockPos{X: x - 10, Y: 1, Z: z - 10})) == "water" {
					n++
				}
			}
		}
		return
	}
	run := func() {
		for range 300 {
			f.Tick()
		}
	}
	if !f.Pour(src, "water") {
		t.Fatal("pour")
	}
	run()
	if n := count(); n != 113 { // diamond of radius 7
		t.Fatal("spread", n)
	}
	if _, ok := f.Fill(src); !ok {
		t.Fatal("fill")
	}
	run()
	if n := count(); n != 0 {
		t.Fatal("drain", n)
	}
	bound = 0
	f.Pour(src, "water")
	run()
	if mcdata.BlockName(w.Block(protocol.BlockPos{X: 1, Y: 1})) != "air" {
		t.Fatal("left the allowed area")
	}
}
