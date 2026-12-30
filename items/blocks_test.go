package items

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/world"
)

func TestBlocks(t *testing.T) {
	if a, b := BreakTicks(mcdata.State("cobblestone"), protocol.ItemStack{}), BreakTicks(mcdata.State("cobblestone"), stack("iron_pickaxe", 1)); a != 200 || b != 10 {
		t.Fatal(a, b)
	}
	w := world.New()
	floor := protocol.BlockPos{Y: 10}
	w.SetBlock(floor, mcdata.State("cobblestone"))
	sets, ok := PlaceBlock(w, stack("red_bed", 1), PlaceContext{Against: floor, Face: 1})
	if !ok || len(sets) != 2 || mcdata.Property(sets[1].State, "part") != "head" {
		t.Fatal(sets)
	}
	a := mcdata.State("respawn_anchor")
	if _, _, boom := Activate(a, protocol.ItemStack{}); boom {
		t.Fatal("empty anchor")
	}
	charged, used, _ := Activate(a, stack("glowstone", 1))
	if _, _, boom := Activate(charged, protocol.ItemStack{}); !used || !boom {
		t.Fatal("anchor")
	}
	fire, boom, ok := Ignite(w, floor, 1)
	if !ok || boom || mcdata.BlockName(fire.State) != "fire" {
		t.Fatal("fire", fire)
	}
	w.SetBlock(floor, mcdata.State("tnt"))
	if _, boom, _ := Ignite(w, floor, 1); !boom {
		t.Fatal("tnt")
	}
}
