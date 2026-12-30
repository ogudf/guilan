package items

import (
	"testing"

	"github.com/ogudf/guilan/protocol"
)

func TestEnchantmentRules(t *testing.T) {
	find := func(n string) Enchantment {
		e, ok := FindEnchantment(n)
		if !ok {
			t.Fatal("unknown", n)
		}
		return e
	}
	if find("minecraft:sweeping_edge").Name != "sweeping" || find("SHARPNESS").MaxLevel != 5 {
		t.Error("names")
	}
	if _, ok := FindEnchantment("nope"); ok {
		t.Error("found nope")
	}
	for _, c := range []struct {
		item, ench string
		want       bool
	}{
		{"iron_chestplate", "protection", true}, {"iron_sword", "protection", false}, {"iron_helmet", "aqua_affinity", true},
		{"iron_boots", "depth_strider", true}, {"iron_leggings", "swift_sneak", true}, {"elytra", "binding_curse", true},
		{"iron_sword", "sweeping", true}, {"iron_spear", "knockback", true}, {"mace", "fire_aspect", true},
		{"iron_spear", "lunge", true}, {"iron_axe", "sharpness", true}, {"shears", "efficiency", true},
		{"shears", "fortune", false}, {"bow", "power", true}, {"crossbow", "power", false}, {"apple", "unbreaking", false},
	} {
		if CanEnchant(c.item, find(c.ench)) != c.want {
			t.Error(c.item, c.ench, "want", c.want)
		}
	}
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"sharpness", "smite", false}, {"sharpness", "sharpness", false}, {"riptide", "loyalty", false},
		{"channeling", "riptide", false}, {"loyalty", "channeling", true}, {"unbreaking", "mending", true},
	} {
		if Compatible(find(c.a), find(c.b)) != c.want {
			t.Error(c.a, c.b, "want", c.want)
		}
	}
	if Useful(find("mending")) || !Useful(find("power")) || len(Enchantments()) != len(enchantments) {
		t.Error("useful")
	}
	a := ench(stack("iron_helmet", 1), "protection", 2)
	b := ench(stack("iron_boots", 1), "minecraft:protection", 3)
	if MaxLevelOn([]protocol.ItemStack{a, b}, "protection") != 3 || Level(a, "thorns") != 0 {
		t.Error("levels")
	}
}
