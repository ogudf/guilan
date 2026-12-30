package mcdata

import (
	"strings"
	"sync"
)

// standIns are the lookalikes of the 1.17 plants that older versions lack.
// They keep the collision: what is walked through stays walkable.
var standIns = sync.OnceValue(func() map[string]uint16 {
	vine := StateWith("vine", "north", "true")
	bush, red := State("dead_bush"), State("red_mushroom")
	return map[string]uint16{
		"crimson_fungus": red, "warped_fungus": State("brown_mushroom"), "crimson_roots": bush, "warped_roots": bush,
		"nether_sprouts": State("short_grass"), "twisting_vines": State("sugar_cane"), "twisting_vines_plant": State("sugar_cane"),
		"weeping_vines": State("sugar_cane"), "weeping_vines_plant": State("sugar_cane"),
		"cave_vines": State("sugar_cane"), "cave_vines_plant": State("sugar_cane"),
		"big_dripleaf": StateWith("oak_slab", "type", "top"), "big_dripleaf_stem": State("sugar_cane"),
		"small_dripleaf": State("short_grass"), "hanging_roots": bush, "spore_blossom": State("poppy"),
		"glow_lichen": vine, "sculk_vein": vine, "resin_clump": vine,
	}
})

// StandIn is the block to show to a version that has no form of state: ok is
// false for the invisible ones (air, light).
func StandIn(state uint16) (uint16, bool) {
	name := LegacyName(state)
	if strings.HasPrefix(name, "dead_") && strings.Contains(name, "coral") {
		return State("dead_bush"), true
	}
	s, ok := standIns()[name]
	return s, ok
}
