package items

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
)

func TestCatalog(t *testing.T) {
	for _, n := range []string{"chest", "barrel", "shulker_box", "furnace", "crafting_table", "hopper", "redstone", "lever",
		"oak_door", "oak_boat", "minecart", "tnt_minecart", "zombie_spawn_egg", "command_block", "barrier", "debug_stick", "bedrock"} {
		if _, ok := Sanitize(stack(n, 1)); ok {
			t.Fatal("allowed", n)
		}
	}
	// A sample of items games commonly hand out.
	for _, n := range []string{"iron_sword", "bow", "arrow", "white_wool", "red_wool", "shears", "tnt", "golden_apple", "fishing_rod",
		"snowball", "crossbow", "cobweb", "oak_planks", "mace", "wind_charge", "goat_horn", "echo_shard", "bone", "copper_sword",
		"iron_spear", "shield", "leather_helmet", "chainmail_boots", "ender_pearl", "blaze_rod", "feather", "nether_star",
		"lightning_rod", "ice_ball", "icicle", "flint_and_steel"} {
		if _, ok := ByName(n); !ok {
			t.Fatal("missing", n)
		}
	}
	seen := map[int32]bool{}
	for _, i := range Editor() {
		if seen[i.ID] {
			t.Fatal("duplicate", i.Name)
		}
		seen[i.ID] = true
		it := stack(i.Name, 1)
		ClassOf(it)
		UseOf(it)
		if _, ok := BlockOf(it); i.Kind == Block && !ok {
			t.Fatal("no block", i.Name)
		}
	}
	for n := range potions {
		for _, e := range potionEffects(n) {
			mcdata.EffectID(e.Name)
		}
	}
}
