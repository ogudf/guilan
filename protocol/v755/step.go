package v755

import (
	"strings"

	"github.com/ogudf/guilan/mcdata"
)

// The dye colors, and the copper blocks by the older one that stands for each
// stage of oxidation.
const colors = "white orange magenta light_blue yellow lime pink gray light_gray cyan purple blue brown green red black"

// introduced is what 1.17 added, shown to 1.16 as something it has. The
// cauldrons with something in them are not here: they are states 1.16 has.
func introduced() mcdata.Step {
	s := mcdata.Step{
		Blocks: map[string]string{
			"azalea_leaves": "oak_leaves", "flowering_azalea_leaves": "oak_leaves", "azalea": "oak_leaves",
			"flowering_azalea": "oak_leaves", "potted_azalea_bush": "potted_oak_sapling",
			"potted_flowering_azalea_bush": "potted_allium", "spore_blossom": "poppy", "moss_carpet": "green_carpet",
			"moss_block": "green_concrete_powder", "glow_lichen": "vine[north=true]", "cave_vines": "sugar_cane",
			"cave_vines_plant": "sugar_cane", "big_dripleaf": "oak_slab[type=top]", "big_dripleaf_stem": "sugar_cane",
			"small_dripleaf": "short_grass", "hanging_roots": "dead_bush", "rooted_dirt": "coarse_dirt",
			"light": "", "candle_cake": "cake", "amethyst_block": "purple_concrete",
			"budding_amethyst": "purple_terracotta", "amethyst_cluster": "purple_stained_glass",
			"large_amethyst_bud": "purple_stained_glass", "medium_amethyst_bud": "purple_stained_glass_pane",
			"small_amethyst_bud": "purple_stained_glass_pane", "tuff": "andesite", "calcite": "diorite",
			"tinted_glass": "gray_stained_glass", "powder_snow": "snow_block", "sculk_sensor": "daylight_detector",
			"lightning_rod": "end_rod", "pointed_dripstone": "cobblestone_wall", "dripstone_block": "brown_terracotta",
			"deepslate": "stone", "cobbled_deepslate": "cobblestone", "chiseled_deepslate": "chiseled_stone_bricks",
			"cracked_deepslate_bricks": "cracked_stone_bricks", "cracked_deepslate_tiles": "cracked_stone_bricks",
			"deepslate_bricks": "stone_bricks", "deepslate_tiles": "stone_bricks",
			"polished_deepslate": "polished_andesite", "infested_deepslate": "infested_stone",
			"smooth_basalt": "basalt", "raw_iron_block": "iron_block", "raw_gold_block": "gold_block",
			"raw_copper_block": "orange_terracotta", "copper_ore": "iron_ore", "deepslate_copper_ore": "iron_ore",
		},
		Items: map[string]string{
			"light": "barrier", "pointed_dripstone": "flint", "amethyst_shard": "quartz", "raw_iron": "iron_nugget",
			"raw_copper": "brick", "copper_ingot": "brick", "raw_gold": "gold_nugget",
			"powder_snow_bucket": "milk_bucket", "axolotl_bucket": "salmon_bucket", "bundle": "leather",
			"spyglass": "stick", "glow_ink_sac": "ink_sac", "glow_berries": "sweet_berries",
			"glow_item_frame": "item_frame", "axolotl_spawn_egg": "salmon_spawn_egg",
			"glow_squid_spawn_egg": "squid_spawn_egg", "goat_spawn_egg": "sheep_spawn_egg",
		},
		Entities: map[string]string{
			"axolotl": "cod", "glow_item_frame": "item_frame", "glow_squid": "squid", "goat": "sheep", "marker": "",
		},
		Particles: map[string]string{
			"light": "", "vibration": "", "dust_color_transition": "dust", "falling_spore_blossom": "falling_nectar",
			"spore_blossom_air": "warped_spore", "small_flame": "flame", "snowflake": "poof",
			"dripping_dripstone_lava": "dripping_lava", "falling_dripstone_lava": "falling_lava",
			"dripping_dripstone_water": "dripping_water", "falling_dripstone_water": "falling_water",
			"glow_squid_ink": "squid_ink", "glow": "end_rod", "wax_on": "happy_villager",
			"wax_off": "happy_villager", "electric_spark": "crit", "scrape": "enchanted_hit",
		},
		Sounds: sounds(),
	}
	for _, ore := range []string{"gold", "iron", "coal", "lapis", "diamond", "redstone", "emerald"} {
		s.Blocks["deepslate_"+ore+"_ore"] = ore + "_ore"
	}
	for _, color := range append(strings.Fields(colors), "") {
		name := strings.TrimPrefix(color+"_candle", "_")
		s.Blocks[name] = "sea_pickle"
		s.Items[name] = "torch"
		if color != "" {
			s.Blocks[name+"_cake"] = "cake"
		}
	}
	for shape, old := range map[string]string{"stairs": "stairs", "slab": "slab", "wall": "wall"} {
		s.Blocks["cobbled_deepslate_"+shape] = "cobblestone_" + old
		for _, stone := range []string{"polished_deepslate", "deepslate_brick", "deepslate_tile"} {
			s.Blocks[stone+"_"+shape] = "stone_brick_" + old
		}
	}
	// Waxed copper looks like the unwaxed one.
	for stage, look := range map[string][3]string{
		"": {"orange_terracotta", "bricks", "brick"}, "exposed_": {"terracotta", "granite", "brick"},
		"weathered_": {"cyan_terracotta", "dark_prismarine", "brick"},
		"oxidized_":  {"prismarine", "prismarine_bricks", "brick"},
	} {
		block := stage + "copper"
		if stage == "" {
			block = "copper_block"
		}
		waxed := "waxed_" + block
		for _, name := range []string{block, waxed} {
			s.Blocks[name] = look[0]
		}
		for _, prefix := range []string{stage, "waxed_" + stage} {
			s.Blocks[prefix+"cut_copper"] = look[1]
			s.Blocks[prefix+"cut_copper_stairs"] = look[2] + "_stairs"
			s.Blocks[prefix+"cut_copper_slab"] = look[2] + "_slab"
		}
	}
	return s
}

// newSounds maps each older sound to the 1.17 ones it stands for; "" is
// silence.
var newSounds = map[string]string{
	"": `entity.skeleton.converted_to_stray item.spyglass.use item.spyglass.stop_using
		block.sculk_sensor.clicking block.sculk_sensor.clicking_stop block.candle.ambient`,
	"item.sweet_berries.pick_from_bush": "block.sweet_berry_bush.pick_berries block.cave_vines.pick_berries",
	"block.fire.extinguish":             "block.candle.extinguish",
	"block.wood.place": `block.cake.add_candle entity.glow_item_frame.place item.honeycomb.wax_on
		item.axe.scrape item.axe.wax_off`,
	"entity.item_frame.add_item":    "entity.glow_item_frame.add_item",
	"entity.item_frame.break":       "entity.glow_item_frame.break",
	"entity.item_frame.remove_item": "entity.glow_item_frame.remove_item",
	"entity.item_frame.rotate_item": "entity.glow_item_frame.rotate_item",
	"item.bottle.fill":              "item.glow_ink_sac.use item.ink_sac.use item.dye.use",
	"item.crop.plant":               "item.bone_meal.use",
	"item.bucket.empty_fish":        "item.bucket.empty_axolotl",
	"item.bucket.fill_fish":         "item.bucket.fill_axolotl",
	"item.bucket.empty":             "item.bucket.empty_powder_snow",
	"item.bucket.fill":              "item.bucket.fill_powder_snow",
	"entity.player.hurt":            "entity.player.hurt_freeze",
	"entity.minecart.inside":        "entity.minecart.inside.underwater",
	"block.stone.fall": `block.pointed_dripstone.land block.pointed_dripstone.drip_lava
		block.pointed_dripstone.drip_water block.pointed_dripstone.drip_lava_into_cauldron
		block.pointed_dripstone.drip_water_into_cauldron block.big_dripleaf.tilt_down
		block.big_dripleaf.tilt_up`,
	"block.glass.step":     "block.amethyst_block.chime",
	"entity.cod.ambient":   "entity.axolotl.idle_air entity.axolotl.idle_water",
	"entity.cod.death":     "entity.axolotl.death",
	"entity.cod.hurt":      "entity.axolotl.hurt",
	"entity.cod.flop":      "entity.axolotl.attack entity.axolotl.splash entity.axolotl.swim",
	"entity.squid.ambient": "entity.glow_squid.ambient",
	"entity.squid.death":   "entity.glow_squid.death",
	"entity.squid.hurt":    "entity.glow_squid.hurt",
	"entity.squid.squirt":  "entity.glow_squid.squirt",
	"entity.sheep.ambient": `entity.goat.ambient entity.goat.screaming.ambient entity.goat.eat
		entity.goat.screaming.eat entity.goat.milk entity.goat.screaming.milk entity.goat.long_jump
		entity.goat.screaming.long_jump entity.goat.prepare_ram entity.goat.screaming.prepare_ram
		entity.goat.ram_impact entity.goat.screaming.ram_impact`,
	"entity.sheep.death": "entity.goat.death entity.goat.screaming.death",
	"entity.sheep.hurt":  "entity.goat.hurt entity.goat.screaming.hurt",
	"entity.sheep.step":  "entity.goat.step",
}

// blockSounds are the new block sound groups by the older one they sound like.
var blockSounds = map[string]string{
	"stone": "deepslate deepslate_bricks deepslate_tiles polished_deepslate tuff calcite dripstone_block " +
		"pointed_dripstone",
	"glass": "amethyst_block amethyst_cluster small_amethyst_bud medium_amethyst_bud large_amethyst_bud",
	"metal": "copper sculk_sensor",
	"grass": "moss moss_carpet azalea azalea_leaves flowering_azalea big_dripleaf small_dripleaf spore_blossom " +
		"cave_vines hanging_roots vine",
	"snow": "powder_snow", "gravel": "rooted_dirt", "wood": "candle",
}

func sounds() map[string]string {
	m := map[string]string{}
	for as, names := range newSounds {
		for _, name := range strings.Fields(names) {
			m[name] = as
		}
	}
	for old, groups := range blockSounds {
		for _, group := range strings.Fields(groups) {
			for _, kind := range []string{"break", "fall", "hit", "place", "step"} {
				// The buds are only heard being placed and broken.
				if strings.HasSuffix(group, "_amethyst_bud") && kind != "break" && kind != "place" {
					continue
				}
				m["block."+group+"."+kind] = "block." + old + "." + kind
			}
		}
	}
	// 1.16 has the vine only as a step.
	delete(m, "block.vine.step")
	return m
}
