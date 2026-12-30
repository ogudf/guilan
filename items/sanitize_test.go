package items

import (
	"testing"

	"github.com/ogudf/guilan/protocol"
)

func TestSanitize(t *testing.T) {
	it := ench(ench(ench(stack("diamond_sword", 64), "sharpness", 100), "smite", 3), "power", 2)
	it.Extra = protocol.Compound{"AttributeModifiers": "x"}
	it.Tag = "x"
	out, ok := Sanitize(it)
	if !ok || out.Count != 1 || len(out.Enchants) != 1 || out.Enchants[0].Level != 5 || out.Extra != nil || out.Tag != "" {
		t.Fatalf("%+v", out)
	}
	p := stack("splash_potion", 1)
	p.Extra = protocol.Compound{PotionKey: "minecraft:strong_harming", "CustomPotionEffects": 1}
	out, _ = Sanitize(p)
	if len(out.Extra) != 1 || PotionEffects(out)[0].Level != 2 || !ClassOf(out).Has(ClassRanged|ClassControl) {
		t.Fatal(out.Extra)
	}
	if LoadoutVersion([]protocol.ItemStack{stack("mace", 1), stack("goat_horn", 1)}) != 767 {
		t.Fatal("version")
	}
}
