package containers

import (
	"strings"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

// Cooking times in ticks. Blast furnaces and smokers are twice as fast and
// burn fuel twice as fast.
const cookTicks = 200

var colors = []string{"white", "orange", "magenta", "light_blue", "yellow", "lime", "pink", "gray",
	"light_gray", "cyan", "purple", "blue", "brown", "green", "red", "black"}

// food is cooked by furnaces and smokers.
var food = map[string]string{"beef": "cooked_beef", "porkchop": "cooked_porkchop", "chicken": "cooked_chicken",
	"cod": "cooked_cod", "salmon": "cooked_salmon", "potato": "baked_potato", "mutton": "cooked_mutton",
	"rabbit": "cooked_rabbit", "kelp": "dried_kelp"}

// metal is smelted by furnaces and blast furnaces.
var metal = func() map[string]string {
	m := map[string]string{"raw_iron": "iron_ingot", "raw_copper": "copper_ingot", "raw_gold": "gold_ingot",
		"ancient_debris": "netherite_scrap", "nether_gold_ore": "gold_ingot", "nether_quartz_ore": "quartz"}
	for ore, out := range map[string]string{"coal": "coal", "iron": "iron_ingot", "copper": "copper_ingot", "gold": "gold_ingot",
		"redstone": "redstone", "emerald": "emerald", "lapis": "lapis_lazuli", "diamond": "diamond"} {
		m[ore+"_ore"], m["deepslate_"+ore+"_ore"] = out, out
	}
	for _, kind := range []string{"iron", "golden"} {
		nugget := strings.TrimSuffix(kind, "en") + "_nugget"
		for _, gear := range []string{"sword", "pickaxe", "axe", "shovel", "hoe", "helmet", "chestplate", "leggings", "boots", "horse_armor"} {
			m[kind+"_"+gear] = nugget
		}
	}
	for _, gear := range []string{"helmet", "chestplate", "leggings", "boots"} {
		m["chainmail_"+gear] = "iron_nugget"
	}
	return m
}()

// other is smelted only by furnaces.
var other = func() map[string]string {
	m := map[string]string{"cobblestone": "stone", "stone": "smooth_stone", "sandstone": "smooth_sandstone",
		"red_sandstone": "smooth_red_sandstone", "quartz_block": "smooth_quartz", "sand": "glass", "red_sand": "glass",
		"clay_ball": "brick", "clay": "terracotta", "netherrack": "nether_brick", "basalt": "smooth_basalt",
		"cobbled_deepslate": "deepslate", "cactus": "green_dye", "sea_pickle": "lime_dye", "wet_sponge": "sponge",
		"chorus_fruit": "popped_chorus_fruit"}
	for _, b := range []string{"nether_bricks", "stone_bricks", "deepslate_bricks", "deepslate_tiles", "polished_blackstone_bricks"} {
		m[b] = "cracked_" + b
	}
	for _, c := range colors {
		m[c+"_terracotta"] = c + "_glazed_terracotta"
	}
	return m
}()

func isLog(n string) bool {
	if strings.HasPrefix(strings.TrimPrefix(n, "stripped_"), "crimson") || strings.HasPrefix(strings.TrimPrefix(n, "stripped_"), "warped") {
		return false
	}
	return strings.HasSuffix(n, "_log") || strings.HasSuffix(n, "_wood")
}

// smelt returns what a furnace of the given block makes of an item.
func smelt(furnace string, in protocol.ItemStack) (protocol.ItemStack, int, bool) {
	if in.Empty() {
		return protocol.ItemStack{}, 0, false
	}
	name := mcdata.ItemName(in.ID)
	var out string
	switch furnace {
	case "smoker":
		out = food[name]
	case "blast_furnace":
		out = metal[name]
	default:
		if out = food[name]; out == "" {
			out = metal[name]
		}
		if out == "" {
			out = other[name]
		}
		if out == "" && isLog(name) {
			out = "charcoal"
		}
	}
	if out == "" {
		return protocol.ItemStack{}, 0, false
	}
	ticks := cookTicks
	if furnace != "furnace" {
		ticks /= 2
	}
	return protocol.Stack(mcdata.ItemID(out), 1), ticks, true
}

// fuelTicks is how long an item burns in a furnace; 0 if it does not.
func fuelTicks(it protocol.ItemStack) int {
	if it.Empty() {
		return 0
	}
	n := mcdata.ItemName(it.ID)
	switch n {
	case "lava_bucket":
		return 20000
	case "coal_block":
		return 16000
	case "dried_kelp_block":
		return 4000
	case "blaze_rod":
		return 2400
	case "coal", "charcoal":
		return 1600
	case "scaffolding":
		return 400
	case "stick", "bowl":
		return 100
	case "bamboo":
		return 50
	case "bookshelf", "chest", "trapped_chest", "crafting_table", "barrel", "ladder", "note_block", "jukebox",
		"daylight_detector", "lectern", "composter", "loom", "cartography_table", "fletching_table", "smithing_table":
		return 300
	}
	if strings.HasPrefix(n, "crimson") || strings.HasPrefix(n, "warped") {
		return 0
	}
	wood := false
	for _, w := range []string{"oak_", "spruce_", "birch_", "jungle_", "acacia_"} {
		wood = wood || strings.Contains(n, w)
	}
	switch {
	case strings.HasSuffix(n, "_boat"):
		return 1200
	case strings.HasSuffix(n, "_wool"):
		return 100
	case strings.HasSuffix(n, "_carpet") && n != "moss_carpet":
		return 67
	case strings.HasPrefix(n, "wooden_"):
		return 200
	case isLog(n):
		return 300
	case !wood:
		return 0
	case strings.HasSuffix(n, "_sapling"), strings.HasSuffix(n, "_button"):
		return 100
	case strings.HasSuffix(n, "_slab"):
		return 150
	case strings.HasSuffix(n, "_door") && !strings.HasSuffix(n, "_trapdoor"), strings.HasSuffix(n, "_sign"):
		return 200
	case strings.HasSuffix(n, "_leaves"):
		return 0
	}
	return 300
}
