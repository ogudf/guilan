package items

import (
	"testing"

	"github.com/ogudf/guilan/protocol"
)

func TestMinVersion(t *testing.T) {
	for name, want := range map[string]int32{
		"stone": ancient, "shield": v1_9, "white_shulker_box": v1_11, "iron_spear": v1_2111,
		"copper_sword": v1_21_9, "netherite_sword": v1_16, "white_bed": v1_12, "red_bed": ancient,
		"white_concrete": v1_12, "mace": v1_21,
	} {
		if got := MinVersion(stack(name, 1)); got != want {
			t.Error(name, got, want)
		}
	}
	bow := ench(stack("crossbow", 1), "lunge", 1)
	if MinVersion(bow) != v1_2111 || MinVersion(protocol.ItemStack{}) != ancient {
		t.Error("enchantment or empty")
	}
	loaded := stack("crossbow", 1)
	loaded.Charged = new(stack("wind_charge", 1))
	if MinVersion(loaded) != v1_21 {
		t.Error("projectile", MinVersion(loaded))
	}
	potion := stack("potion", 1)
	potion.Extra = protocol.Compound{PotionKey: "oozing"}
	if MinVersion(potion) != v1_21 || EffectMin("speed") != ancient || EffectMin("darkness") != v1_19 {
		t.Error("effects")
	}
	inv := []protocol.ItemStack{stack("stone", 1), stack("elytra", 1)}
	if LoadoutVersion(inv, []protocol.ItemStack{stack("mace", 1)}) != v1_21 || LoadoutVersion() != ancient {
		t.Error("loadout")
	}
}
