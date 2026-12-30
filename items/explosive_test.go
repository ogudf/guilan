package items

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/world"
)

func TestBlast(t *testing.T) {
	w := world.New()
	planks, obsidian := protocol.BlockPos{X: 1}, protocol.BlockPos{X: -1}
	w.SetBlock(planks, mcdata.State("oak_planks"))
	w.SetBlock(obsidian, mcdata.State("obsidian"))
	half := func() float64 { return .5 }
	at := protocol.Vec3{X: .5, Y: .5, Z: .5}
	got := Blast(w, at, PowerTNT, half, func(protocol.BlockPos) bool { return true })
	if len(got) != 1 || got[0] != planks {
		t.Fatal(got)
	}
	if n := Blast(w, at, PowerTNT, half, func(protocol.BlockPos) bool { return false }); n != nil {
		t.Fatal("map block destroyed")
	}
}
