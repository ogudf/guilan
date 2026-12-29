package v763

import (
	"strings"

	"github.com/ogudf/guilan/mcdata"
)

// introduced is what each 1.20 release added, shown to the one before as
// something it has. Renames (grass, scute, sweeping, the pottery shards) are not
// new content, and 1.20.2 added none but sounds.
func introduced() map[int32]mcdata.Step {
	return map[int32]mcdata.Step{
		release120: {
			Blocks: map[string]string{
				"calibrated_sculk_sensor": "sculk_sensor", "pitcher_crop": "wheat", "pitcher_plant": "lilac",
				"sniffer_egg": "turtle_egg", "suspicious_gravel": "gravel",
			},
			Particles: map[string]string{"cherry_leaves": "falling_cherry_leaves", "egg_crack": "happy_villager"},
			Sounds:    pairs(sounds120),
		},
		release1202: {Sounds: pairs(sounds1202)},
		release1203: {
			Blocks:   blocks1203(),
			Entities: map[string]string{"breeze": "blaze", "wind_charge": "snowball"},
			Particles: map[string]string{"dust_plume": "poof", "gust": "explosion", "gust_dust": "poof",
				"gust_emitter": "explosion_emitter", "trial_spawner_detection": "flame", "white_smoke": "smoke"},
			Sounds: pairs(sounds1203),
		},
		release1205: {
			Blocks: map[string]string{"heavy_core": "conduit", "vault": "trial_spawner"},
			Items: map[string]string{"mace": "netherite_axe", "wolf_armor": "leather_horse_armor",
				"wind_charge": "snowball"},
			Entities: map[string]string{"armadillo": "rabbit", "bogged": "skeleton", "breeze_wind_charge": "wind_charge", "ominous_item_spawner": ""},
			Effects: map[string]string{"infested": "bad_luck", "oozing": "bad_luck", "weaving": "bad_luck",
				"wind_charged": "bad_luck"},
			Enchants: map[string]string{"breach": "sharpness", "density": "sharpness", "wind_burst": "sharpness"},
			Particles: map[string]string{"dust_pillar": "block", "gust_emitter_large": "gust_emitter",
				"gust_emitter_small": "gust_emitter", "infested": "mycelium", "item_cobweb": "item_snowball",
				"ominous_spawning": "witch", "raid_omen": "witch", "small_gust": "gust", "trial_omen": "witch",
				"vault_connection": "enchant"},
			Sounds: pairs(sounds1205),
		},
	}
}

// blocks1203 are the blocks of the 1.21 experiment that 1.20.3 registered.
func blocks1203() map[string]string {
	m := map[string]string{
		"crafter": "crafting_table", "trial_spawner": "spawner",
		"tuff_slab": "andesite_slab", "tuff_stairs": "andesite_stairs", "tuff_wall": "andesite_wall",
		"polished_tuff": "polished_andesite", "polished_tuff_slab": "polished_andesite_slab",
		"polished_tuff_stairs": "polished_andesite_stairs", "polished_tuff_wall": "andesite_wall",
		"tuff_bricks": "stone_bricks", "tuff_brick_slab": "stone_brick_slab",
		"tuff_brick_stairs": "stone_brick_stairs", "tuff_brick_wall": "stone_brick_wall",
		"chiseled_tuff": "chiseled_stone_bricks", "chiseled_tuff_bricks": "chiseled_stone_bricks",
	}
	// By oxidation: the door wood of a similar color.
	for _, stage := range [][3]string{{"", "cut_copper", "acacia"}, {"exposed_", "exposed_cut_copper", "spruce"},
		{"weathered_", "weathered_cut_copper", "warped"}, {"oxidized_", "oxidized_cut_copper", "warped"}} {
		for _, wax := range []string{"", "waxed_"} {
			prefix, cut := wax+stage[0], wax+stage[1]
			m[prefix+"chiseled_copper"], m[prefix+"copper_grate"] = cut, cut
			m[prefix+"copper_bulb"] = "redstone_lamp"
			m[prefix+"copper_door"] = stage[2] + "_door"
			m[prefix+"copper_trapdoor"] = stage[2] + "_trapdoor"
		}
	}
	return m
}

// pairs reads "new old" sound names.
func pairs(s string) map[string]string {
	m := map[string]string{}
	f := strings.Fields(s)
	for i := 0; i+1 < len(f); i += 2 {
		m[f[i]] = f[i+1]
	}
	return m
}
