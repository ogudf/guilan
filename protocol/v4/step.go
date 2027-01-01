package v4

import (
	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol/v110"
)

// introduced is what 1.8 added, shown to 1.7 as something it has.
func introduced() mcdata.Step {
	s := mcdata.Step{
		Blocks: map[string]string{
			"slime_block": "lime_wool", "barrier": "glass", "iron_trapdoor": "oak_trapdoor",
			"granite": "stone", "polished_granite": "stone", "diorite": "stone", "polished_diorite": "stone",
			"andesite": "stone", "polished_andesite": "stone", "wet_sponge": "sponge",
			"prismarine": "cyan_terracotta", "prismarine_bricks": "cyan_terracotta",
			"dark_prismarine": "cyan_terracotta", "sea_lantern": "glowstone",
			"red_sandstone": "sandstone", "chiseled_red_sandstone": "chiseled_sandstone",
			"cut_red_sandstone": "cut_sandstone", "smooth_red_sandstone": "smooth_sandstone",
			"red_sandstone_stairs": "sandstone_stairs", "red_sandstone_slab": "sandstone_slab",
		},
		Items: map[string]string{
			"armor_stand": "stick", "mutton": "porkchop", "cooked_mutton": "cooked_porkchop", "rabbit": "chicken",
			"cooked_rabbit": "cooked_chicken", "rabbit_foot": "feather", "rabbit_hide": "leather",
			"rabbit_stew": "mushroom_stew", "prismarine_shard": "flint", "prismarine_crystals": "glowstone_dust",
		},
		Entities:  map[string]string{"armor_stand": "zombie", "rabbit": "chicken", "guardian": "squid", "endermite": "silverfish"},
		Enchants:  map[string]string{"depth_strider": ""},
		Particles: map[string]string{"barrier": "", "elder_guardian": "", "rain": "splash"},
	}
	for _, wood := range []string{"spruce", "birch", "jungle", "acacia", "dark_oak"} {
		for _, kind := range []string{"_door", "_fence", "_fence_gate"} {
			s.Blocks[wood+kind] = "oak" + kind
		}
	}
	for _, c := range []string{"white", "orange", "magenta", "light_blue", "yellow", "lime", "pink", "gray",
		"light_gray", "cyan", "purple", "blue", "brown", "green", "red", "black"} {
		s.Blocks[c+"_banner"] = c + "_wool"
		s.Blocks[c+"_wall_banner"] = c + "_wool"
	}
	return s
}

func introduce() { mcdata.Introduce(47, introduced()) }

// The inverted daylight detector is a block of its own from 1.8 on.
const inverted, detector = 178, 151

func states(d *v110.Dialect) {
	state := d.State
	d.State = func(c *v110.Codec, s uint16) int32 {
		v := state(c, s)
		if v>>4 == inverted {
			v = detector<<4 | v&15
		}
		return v
	}
}
