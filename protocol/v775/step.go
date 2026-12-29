package v775

import "github.com/ogudf/guilan/mcdata"

// introduced is what each 26.x release added, shown to the one before as
// something it has. Only what the guilan knows is listed: blocks and their
// items, a few items, entities, an effect, particles and sounds. Block items
// follow their blocks.
func introduced() map[int32]mcdata.Step {
	poplar := map[string]string{
		"red_poplar_leaves": "acacia_leaves", "orange_poplar_leaves": "acacia_leaves",
		"yellow_poplar_leaves": "birch_leaves", "potted_poplar_sapling": "potted_birch_sapling",
		"straw_bed": "yellow_bed", "red_shrub": "bush", "shelf_mushroom": "brown_mushroom",
	}
	for _, s := range []string{"planks", "sapling", "log", "wood", "shelf", "sign", "wall_sign", "hanging_sign",
		"wall_hanging_sign", "pressure_plate", "trapdoor", "button", "stairs", "slab", "fence_gate", "fence", "door"} {
		poplar["poplar_"+s] = "birch_" + s
	}
	for _, s := range []string{"log", "wood"} {
		poplar["stripped_poplar_"+s] = "stripped_birch_" + s
	}
	// Stairs and slabs of wool and concrete: the closest shaped block by color.
	for color, like := range map[string]string{
		"white": "smooth_quartz", "orange": "smooth_red_sandstone", "magenta": "purpur",
		"light_blue": "prismarine_brick", "yellow": "smooth_sandstone", "lime": "mossy_stone_brick",
		"pink": "cherry", "gray": "deepslate_tile", "light_gray": "stone", "cyan": "dark_prismarine",
		"purple": "purpur", "blue": "dark_prismarine", "brown": "dark_oak", "green": "mossy_cobblestone",
		"red": "red_nether_brick", "black": "blackstone",
	} {
		for _, material := range []string{"wool", "concrete"} {
			poplar[color+"_"+material+"_stairs"] = like + "_stairs"
			poplar[color+"_"+material+"_slab"] = like + "_slab"
		}
	}
	sulfur := map[string]string{
		"sulfur": "yellow_terracotta", "potent_sulfur": "yellow_concrete", "chiseled_sulfur": "chiseled_sandstone",
		"sulfur_slab": "sandstone_slab", "sulfur_stairs": "sandstone_stairs", "sulfur_wall": "sandstone_wall",
		"polished_sulfur": "smooth_sandstone", "polished_sulfur_slab": "smooth_sandstone_slab",
		"polished_sulfur_stairs": "smooth_sandstone_stairs", "polished_sulfur_wall": "sandstone_wall",
		"sulfur_bricks": "cut_sandstone", "sulfur_brick_slab": "sandstone_slab",
		"sulfur_brick_stairs": "sandstone_stairs", "sulfur_brick_wall": "sandstone_wall",
		"cinnabar": "red_terracotta", "chiseled_cinnabar": "chiseled_red_sandstone",
		"cinnabar_slab": "red_sandstone_slab", "cinnabar_stairs": "red_sandstone_stairs",
		"cinnabar_wall": "red_sandstone_wall", "sulfur_spike": "pointed_dripstone",
	}
	for _, s := range []string{"polished_cinnabar", "cinnabar_brick"} {
		sulfur[s+"_slab"], sulfur[s+"_stairs"], sulfur[s+"_wall"] =
			"red_nether_brick_slab", "red_nether_brick_stairs", "red_nether_brick_wall"
	}
	sulfur["polished_cinnabar"], sulfur["cinnabar_bricks"] = "red_nether_bricks", "red_nether_bricks"

	winter := map[string]string{
		"snow_bricks": "snow_block", "snow_brick_slab": "smooth_quartz_slab",
		"snow_brick_stairs": "smooth_quartz_stairs", "snow_brick_wall": "diorite_wall",
		"packed_ice_bricks": "prismarine_bricks", "packed_ice_brick_slab": "prismarine_brick_slab",
		"packed_ice_brick_stairs": "prismarine_brick_stairs", "packed_ice_brick_wall": "prismarine_wall",
		"chiseled_packed_ice": "packed_ice", "brittle_ice": "ice", "ice_crystal": "small_amethyst_bud",
		"calcite_pillar": "quartz_pillar", "calcite_slab": "diorite_slab", "calcite_stairs": "diorite_stairs",
		"calcite_wall": "diorite_wall", "polished_calcite": "polished_diorite",
		"polished_calcite_slab": "polished_diorite_slab", "polished_calcite_stairs": "polished_diorite_stairs",
		"polished_calcite_wall": "diorite_wall", "polished_calcite_bricks": "quartz_bricks",
		"polished_calcite_brick_slab": "quartz_slab", "polished_calcite_brick_stairs": "quartz_stairs",
		"polished_calcite_brick_wall": "diorite_wall", "chiseled_soulshale": "chiseled_polished_blackstone",
	}
	return map[int32]mcdata.Step{
		release261: {
			Blocks: map[string]string{"golden_dandelion": "dandelion",
				"potted_golden_dandelion": "potted_dandelion"},
			Particles: map[string]string{"pause_mob_growth": "happy_villager", "reset_mob_growth": "happy_villager"},
		},
		release262: {
			Blocks:   sulfur,
			Entities: map[string]string{"sulfur_cube": "slime"},
			Particles: map[string]string{"sulfur_bubbles": "bubble", "noxious_gas": "poof",
				"noxious_gas_cloud": "cloud", "geyser": "cloud", "geyser_base": "cloud", "geyser_poof": "poof",
				"geyser_plume": "cloud", "sulfur_cube_goo": "item_slime"},
		},
		release263: {
			Blocks: poplar,
			Entities: map[string]string{"cushion": "", "poplar_boat": "birch_boat",
				"poplar_chest_boat": "birch_chest_boat"},
			Particles: map[string]string{"red_poplar_leaves": "cherry_leaves",
				"orange_poplar_leaves": "cherry_leaves", "yellow_poplar_leaves": "cherry_leaves"},
		},
		release264: {
			Blocks:    winter,
			Items:     map[string]string{"ice_ball": "snowball", "icicle": "pointed_dripstone"},
			Entities:  map[string]string{"ice_ball": "snowball", "frostbite": "stray"},
			Effects:   map[string]string{"freezing": "slowness"},
			Particles: map[string]string{"freezing": "snowflake"},
			Sounds: map[string]string{"entity.ice_ball.throw": "entity.snowball.throw",
				"entity.ice_ball.break": "block.snow.break", "block.icicle.land": "block.pointed_dripstone.land"},
		},
	}
}
