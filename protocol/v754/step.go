package v754

import (
	"strings"

	"github.com/ogudf/guilan/mcdata"
)

// introduced is what 1.16 added, shown to 1.15 as something it has. Plants
// keep their collision; netherite looks like diamond.
func introduced() mcdata.Step {
	s := mcdata.Step{
		Blocks: map[string]string{
			"netherite_block": "coal_block", "ancient_debris": "coal_block", "nether_gold_ore": "nether_quartz_ore",
			"soul_fire": "fire", "soul_soil": "soul_sand", "basalt": "gray_terracotta",
			"polished_basalt": "gray_terracotta", "soul_torch": "torch", "soul_wall_torch": "wall_torch",
			"iron_chain": "iron_bars", "soul_lantern": "lantern", "soul_campfire": "campfire",
			"warped_nylium": "cyan_terracotta", "crimson_nylium": "red_terracotta", "warped_wart_block": "blue_wool",
			"crimson_fungus": "red_mushroom", "warped_fungus": "brown_mushroom", "crimson_roots": "dead_bush",
			"warped_roots": "dead_bush", "nether_sprouts": "short_grass", "weeping_vines": "sugar_cane",
			"weeping_vines_plant": "sugar_cane", "twisting_vines": "sugar_cane", "twisting_vines_plant": "sugar_cane",
			"shroomlight": "glowstone", "target": "hay_block", "crying_obsidian": "obsidian",
			"respawn_anchor": "obsidian", "lodestone": "chiseled_stone_bricks",
			"potted_crimson_fungus": "potted_red_mushroom", "potted_warped_fungus": "potted_brown_mushroom",
			"potted_crimson_roots": "potted_dead_bush", "potted_warped_roots": "potted_dead_bush",
			"blackstone": "cobblestone", "gilded_blackstone": "cobblestone",
			"chiseled_nether_bricks": "nether_bricks", "cracked_nether_bricks": "nether_bricks",
			"quartz_bricks": "quartz_block",
		},
		Items: map[string]string{
			"netherite_ingot": "iron_ingot", "netherite_scrap": "brick",
			"warped_fungus_on_a_stick": "carrot_on_a_stick", "music_disc_pigstep": "music_disc_13",
			"piglin_banner_pattern": "creeper_banner_pattern",
			"hoglin_spawn_egg":      "pig_spawn_egg", "strider_spawn_egg": "pig_spawn_egg",
			"zoglin_spawn_egg": "pig_spawn_egg", "piglin_spawn_egg": "zombified_piglin_spawn_egg",
		},
		// zombified_piglin is a rename, not new: each codec has its number.
		Entities: map[string]string{"piglin": "zombified_piglin", "hoglin": "pig", "zoglin": "pig", "strider": "pig"},
		Enchants: map[string]string{"soul_speed": ""},
		Particles: map[string]string{
			"soul_fire_flame": "flame", "soul": "smoke", "ash": "smoke", "crimson_spore": "mycelium",
			"warped_spore": "mycelium", "dripping_obsidian_tear": "dripping_water",
			"falling_obsidian_tear": "falling_water", "landing_obsidian_tear": "splash",
			"reverse_portal": "portal", "white_ash": "mycelium",
		},
		Sounds: sounds(),
	}
	for _, kind := range []string{"sword", "shovel", "pickaxe", "axe", "hoe", "helmet", "chestplate", "leggings", "boots"} {
		s.Items["netherite_"+kind] = "diamond_" + kind
	}
	for wood, old := range map[string]string{"crimson": "acacia", "warped": "dark_oak"} {
		for _, shape := range []string{"planks", "slab", "pressure_plate", "fence", "trapdoor", "fence_gate",
			"stairs", "button", "door", "sign", "wall_sign"} {
			s.Blocks[wood+"_"+shape] = old + "_" + shape
		}
		s.Blocks[wood+"_stem"] = old + "_log"
		s.Blocks[wood+"_hyphae"] = old + "_wood"
		s.Blocks["stripped_"+wood+"_stem"] = "stripped_" + old + "_log"
		s.Blocks["stripped_"+wood+"_hyphae"] = "stripped_" + old + "_wood"
	}
	for _, stone := range []string{"blackstone", "polished_blackstone", "polished_blackstone_brick"} {
		for _, shape := range []string{"_stairs", "_slab", "_wall"} {
			s.Blocks[stone+shape] = "stone_brick" + shape
		}
	}
	for _, stone := range []string{"polished_blackstone", "polished_blackstone_bricks",
		"cracked_polished_blackstone_bricks", "chiseled_polished_blackstone"} {
		s.Blocks[stone] = "stone_bricks"
	}
	s.Blocks["polished_blackstone_pressure_plate"] = "stone_pressure_plate"
	s.Blocks["polished_blackstone_button"] = "stone_button"
	return s
}

// introduced1162 is what 1.16.2 added.
func introduced1162() mcdata.Step {
	s := mcdata.Step{
		Items:    map[string]string{"piglin_brute_spawn_egg": "piglin_spawn_egg"},
		Entities: map[string]string{"piglin_brute": "piglin"},
		Sounds:   map[string]string{},
	}
	s.Sounds["entity.parrot.imitate.piglin_brute"] = "entity.parrot.imitate.piglin"
	for _, kind := range []string{"ambient", "angry", "death", "hurt", "step", "converted_to_zombified"} {
		as := "entity.piglin." + kind
		s.Sounds["entity.piglin_brute."+kind] = as
	}
	return s
}

// newSounds maps each older sound to the 1.16 ones it stands for; "" is
// silence.
var newSounds = map[string]string{
	"": `ambient.basalt_deltas.additions ambient.basalt_deltas.loop ambient.crimson_forest.additions
		ambient.crimson_forest.loop ambient.nether_wastes.additions ambient.nether_wastes.loop
		ambient.soul_sand_valley.additions ambient.soul_sand_valley.loop ambient.warped_forest.additions
		ambient.warped_forest.loop particle.soul_escape`,
	"ambient.cave": `ambient.basalt_deltas.mood ambient.crimson_forest.mood ambient.nether_wastes.mood
		ambient.soul_sand_valley.mood ambient.warped_forest.mood`,
	"block.anvil.use":                  "block.smithing_table.use",
	"block.beacon.activate":            "block.respawn_anchor.set_spawn",
	"block.beacon.deactivate":          "block.respawn_anchor.deplete",
	"block.end_portal_frame.fill":      "block.respawn_anchor.charge",
	"block.portal.ambient":             "block.respawn_anchor.ambient",
	"block.note_block.pling":           "item.lodestone_compass.lock",
	"entity.enderman.teleport":         "entity.fox.teleport",
	"entity.horse.eat":                 "entity.donkey.eat entity.mule.eat",
	"entity.mule.ambient":              "entity.mule.angry",
	"entity.parrot.imitate.zombie":     "entity.parrot.imitate.hoglin entity.parrot.imitate.piglin entity.parrot.imitate.zoglin",
	"entity.pig.saddle":                "entity.strider.saddle",
	"entity.sheep.shear":               "entity.snow_golem.shear",
	"entity.zombie.step":               "entity.piglin.step",
	"entity.zombie_villager.converted": "entity.piglin.converted_to_zombified",
	"entity.zombie_pigman.ambient": `entity.piglin.admiring_item entity.piglin.ambient entity.piglin.celebrate
		entity.piglin.jealous entity.piglin.retreat entity.zombified_piglin.ambient`,
	"entity.zombie_pigman.angry": "entity.piglin.angry entity.zombified_piglin.angry",
	"entity.zombie_pigman.death": "entity.piglin.death entity.zombified_piglin.death",
	"entity.zombie_pigman.hurt":  "entity.piglin.hurt entity.zombified_piglin.hurt",
	"entity.pig.ambient": `entity.hoglin.ambient entity.hoglin.angry entity.hoglin.attack
		entity.hoglin.converted_to_zombified entity.hoglin.retreat entity.strider.ambient entity.strider.happy
		entity.strider.retreat entity.strider.eat entity.zoglin.ambient entity.zoglin.angry entity.zoglin.attack`,
	"entity.pig.death":         "entity.hoglin.death entity.strider.death entity.zoglin.death",
	"entity.pig.hurt":          "entity.hoglin.hurt entity.strider.hurt entity.zoglin.hurt",
	"entity.pig.step":          "entity.hoglin.step entity.strider.step entity.strider.step_lava entity.zoglin.step",
	"item.armor.equip_diamond": "item.armor.equip_netherite",
	"music.nether": `music.nether.basalt_deltas music.nether.nether_wastes music.nether.soul_sand_valley
		music.nether.crimson_forest music.nether.warped_forest`,
	"music_disc.13": "music_disc.pigstep",
}

// blockSounds are the new block sound groups by the older one they sound like.
var blockSounds = map[string]string{
	"glass": "shroomlight", "grass": "roots nether_sprouts fungus weeping_vines",
	"metal": "chain netherite_block", "sand": "soul_sand soul_soil", "wood": "stem", "wool": "wart_block",
	"stone": "ancient_debris basalt bone_block gilded_blackstone lodestone nether_bricks nylium netherrack " +
		"nether_gold_ore nether_ore",
}

func sounds() map[string]string {
	m := map[string]string{"block.vine.step": "block.grass.step"}
	for as, names := range newSounds {
		for _, name := range strings.Fields(names) {
			m[name] = as
		}
	}
	for old, groups := range blockSounds {
		for _, group := range strings.Fields(groups) {
			for _, kind := range []string{"break", "fall", "hit", "place", "step"} {
				m["block."+group+"."+kind] = "block." + old + "." + kind
			}
		}
	}
	return m
}
