package containers

import (
	"math/rand/v2"
	"strings"

	"github.com/ogudf/guilan/protocol"
)

// enchantCost is vanilla's minimum enchanting cost: {level 1, per extra level}.
// Curses are left out: the grindstone keeps them.
var enchantCost = map[string][2]int{
	"protection": {1, 11}, "fire_protection": {10, 8}, "feather_falling": {5, 6}, "blast_protection": {5, 8},
	"projectile_protection": {3, 6}, "respiration": {10, 10}, "aqua_affinity": {1, 0}, "thorns": {10, 20},
	"depth_strider": {10, 10}, "frost_walker": {10, 10}, "soul_speed": {10, 10}, "swift_sneak": {25, 25},
	"sharpness": {1, 11}, "smite": {5, 8}, "bane_of_arthropods": {5, 8}, "knockback": {5, 20},
	"fire_aspect": {10, 20}, "looting": {15, 9}, "sweeping": {5, 9}, "sweeping_edge": {5, 9}, "efficiency": {1, 10},
	"silk_touch": {15, 0}, "unbreaking": {5, 8}, "fortune": {15, 9}, "power": {1, 10}, "punch": {12, 20},
	"flame": {20, 0}, "infinity": {20, 0}, "luck_of_the_sea": {15, 9}, "lure": {15, 9}, "loyalty": {12, 7},
	"impaling": {1, 8}, "riptide": {17, 7}, "channeling": {25, 0}, "multishot": {20, 0}, "quick_charge": {12, 20},
	"piercing": {1, 10}, "mending": {25, 25}, "density": {5, 8}, "breach": {15, 9}, "wind_burst": {15, 9},
	"lunge": {5, 8},
}

// grindValue is the most experience the grindstone may give for the items.
func grindValue(its ...protocol.ItemStack) (n int) {
	for _, it := range its {
		if it.Empty() {
			continue
		}
		for _, e := range it.Enchants {
			if c, ok := enchantCost[strings.TrimPrefix(e.ID, "minecraft:")]; ok {
				n += c[0] + c[1]*max(0, min(int(e.Level), 255)-1)
			}
		}
	}
	return
}

// grindXP draws the experience: between half of the value and all of it.
func grindXP(its ...protocol.ItemStack) int {
	v := grindValue(its...)
	if v == 0 {
		return 0
	}
	half := (v + 1) / 2
	return half + rand.IntN(half)
}
