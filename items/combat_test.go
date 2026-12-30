package items

import (
	"math"
	"testing"

	"github.com/ogudf/guilan/protocol"
)

func near(t *testing.T, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-6 {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestCombat(t *testing.T) {
	sword := ench(stack("diamond_sword", 1), "sharpness", 5)
	r := Melee(MeleeInput{Weapon: sword, Charge: 1, FallDistance: 1})
	near(t, r.Damage, 7*1.5+3)
	if !r.Critical || r.Sweep != 0 {
		t.Fatal(r)
	}
	if !Melee(MeleeInput{Weapon: stack("iron_axe", 1), Charge: 1}).BreakShield {
		t.Fatal("axe")
	}
	var armor []protocol.ItemStack
	for _, p := range []string{"helmet", "chestplate", "leggings", "boots"} {
		armor = append(armor, ench(stack("diamond_"+p, 1), "protection", 4))
	}
	// 20 points, toughness 8, EPF 16.
	near(t, Defend(armor, 10, DamageMelee, 0, 0), 10*(1-(20-10.0/4)/25)*(1-16.0/25))
	near(t, Defend(nil, 10, DamageFall, 1, 0), 8)
}
