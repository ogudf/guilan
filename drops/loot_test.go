package drops_test

import (
	"testing"

	"github.com/ogudf/guilan/drops"
	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

func TestLoot(t *testing.T) {
	got := drops.Loot(mcdata.State("stone"), item("wooden_pickaxe", 1))
	if len(got) != 1 || got[0].ID != mcdata.ItemID("cobblestone") {
		t.Fatal(got)
	}
	if got := drops.Loot(mcdata.State("stone"), protocol.ItemStack{}); got != nil {
		t.Fatal("stone by hand", got)
	}
}
