package v498

import (
	"strings"

	"github.com/ogudf/guilan/mcdata"
)

// introduced is what 1.14 added, shown to 1.13 as something it has. What 1.13
// had under another name (the oak sign, three dyes, the smooth stone slab) is
// not new and is in its tables. Its stone_slab looked like the smooth one: the
// plain stone slab is new.
func introduced() mcdata.Step {
	s := mcdata.Step{
		Blocks: map[string]string{
			"stone_slab": "stone_brick_slab",
			"cornflower": "blue_orchid", "lily_of_the_valley": "azure_bluet", "wither_rose": "poppy",
			"potted_cornflower": "potted_blue_orchid", "potted_lily_of_the_valley": "potted_azure_bluet",
			"potted_wither_rose": "potted_poppy", "potted_bamboo": "potted_dead_bush",
			"bamboo": "sugar_cane", "bamboo_sapling": "sugar_cane", "sweet_berry_bush": "dead_bush",
			"cut_sandstone_slab": "sandstone_slab", "cut_red_sandstone_slab": "red_sandstone_slab",
			"barrel": "oak_planks", "scaffolding": "oak_planks", "loom": "crafting_table",
			"cartography_table": "crafting_table", "fletching_table": "crafting_table",
			"smithing_table": "crafting_table", "smoker": "furnace", "blast_furnace": "furnace",
			"grindstone": "anvil", "stonecutter": "smooth_stone_slab", "lectern": "oak_slab[type=bottom]",
			"campfire": "oak_slab[type=bottom]", "bell": "gold_block", "lantern": "torch",
			"jigsaw": "structure_block", "composter": "cauldron",
		},
		Items: map[string]string{
			"blue_dye": "lapis_lazuli", "brown_dye": "cocoa_beans", "black_dye": "ink_sac", "white_dye": "bone_meal",
			"crossbow": "bow", "suspicious_stew": "mushroom_stew", "sweet_berries": "apple",
			"leather_horse_armor": "iron_horse_armor",
		},
		Entities: map[string]string{"cat": "ocelot", "fox": "wolf", "panda": "polar_bear", "pillager": "vindicator",
			"ravager": "polar_bear", "trader_llama": "llama", "wandering_trader": "villager"},
		Effects:  map[string]string{"bad_omen": "", "hero_of_the_village": ""},
		Enchants: map[string]string{"multishot": "", "piercing": "", "quick_charge": ""},
		Particles: map[string]string{"falling_lava": "dripping_lava", "landing_lava": "dripping_lava",
			"falling_water": "dripping_water", "flash": "firework", "composter": "happy_villager", "sneeze": "spit",
			"campfire_cosy_smoke": "large_smoke", "campfire_signal_smoke": "large_smoke"},
		Sounds: sounds(),
	}
	for _, wood := range []string{"spruce", "birch", "jungle", "acacia", "dark_oak"} {
		s.Blocks[wood+"_sign"] = "oak_sign"
		s.Blocks[wood+"_wall_sign"] = "oak_wall_sign"
	}
	for _, mob := range []string{"cat", "fox", "panda", "pillager", "ravager", "trader_llama", "wandering_trader"} {
		as := map[string]string{"cat": "ocelot", "fox": "wolf", "panda": "polar_bear", "pillager": "vindicator",
			"ravager": "evoker", "trader_llama": "llama", "wandering_trader": "villager"}[mob]
		s.Items[mob+"_spawn_egg"] = as + "_spawn_egg"
	}
	for _, pattern := range []string{"flower", "creeper", "skull", "mojang", "globe"} {
		s.Items[pattern+"_banner_pattern"] = "paper"
	}
	// Walls, and the stairs and slabs of the new stones.
	for stone, like := range map[string][3]string{
		"brick":                {"cobblestone_wall"},
		"prismarine":           {"mossy_cobblestone_wall"},
		"red_sandstone":        {"cobblestone_wall"},
		"sandstone":            {"cobblestone_wall"},
		"stone_brick":          {"cobblestone_wall"},
		"nether_brick":         {"cobblestone_wall"},
		"mossy_stone_brick":    {"mossy_cobblestone_wall", "stone_brick_stairs", "stone_brick_slab"},
		"granite":              {"cobblestone_wall", "red_sandstone_stairs", "red_sandstone_slab"},
		"andesite":             {"cobblestone_wall", "stone_brick_stairs", "stone_brick_slab"},
		"diorite":              {"cobblestone_wall", "quartz_stairs", "quartz_slab"},
		"red_nether_brick":     {"cobblestone_wall", "nether_brick_stairs", "nether_brick_slab"},
		"end_stone_brick":      {"cobblestone_wall", "sandstone_stairs", "sandstone_slab"},
		"polished_granite":     {"", "red_sandstone_stairs", "red_sandstone_slab"},
		"smooth_red_sandstone": {"", "red_sandstone_stairs", "red_sandstone_slab"},
		"polished_diorite":     {"", "quartz_stairs", "quartz_slab"},
		"smooth_quartz":        {"", "quartz_stairs", "quartz_slab"},
		"polished_andesite":    {"", "stone_brick_stairs", "stone_brick_slab"},
		"mossy_cobblestone":    {"", "cobblestone_stairs", "cobblestone_slab"},
		"smooth_sandstone":     {"", "sandstone_stairs", "sandstone_slab"},
	} {
		for i, shape := range []string{"_wall", "_stairs", "_slab"} {
			if like[i] != "" {
				s.Blocks[stone+shape] = like[i]
			}
		}
	}
	s.Blocks["stone_stairs"] = "stone_brick_stairs"
	return s
}

// newSounds are the sounds of 1.14 that 1.13 has no name for.
const newSounds = `block.bamboo.break block.bamboo.fall block.bamboo.hit block.bamboo.place block.bamboo.step
block.bamboo_sapling.break block.bamboo_sapling.hit block.bamboo_sapling.place block.barrel.close block.barrel.open
block.bell.use block.bell.resonate item.book.page_turn item.book.put block.blastfurnace.fire_crackle
block.campfire.crackle entity.cat.stray_ambient entity.cat.eat entity.cat.beg_for_food block.composter.empty
block.composter.fill block.composter.fill_success block.composter.ready block.crop.break item.crop.plant
item.crossbow.hit item.crossbow.loading_end item.crossbow.loading_middle item.crossbow.loading_start
item.crossbow.quick_charge_1 item.crossbow.quick_charge_2 item.crossbow.quick_charge_3 item.crossbow.shoot
entity.evoker.celebrate entity.fox.aggro entity.fox.ambient entity.fox.bite entity.fox.death entity.fox.eat
entity.fox.hurt entity.fox.screech entity.fox.sleep entity.fox.sniff entity.fox.spit block.grindstone.use
entity.ravager.ambient entity.ravager.attack entity.ravager.celebrate entity.ravager.death entity.ravager.hurt
entity.ravager.step entity.ravager.stunned entity.ravager.roar block.lantern.break block.lantern.fall
block.lantern.hit block.lantern.place block.lantern.step entity.mooshroom.convert entity.mooshroom.eat
entity.mooshroom.milk entity.mooshroom.suspicious_milk block.nether_wart.break item.nether_wart.plant
block.note_block.iron_xylophone block.note_block.cow_bell block.note_block.didgeridoo block.note_block.bit
block.note_block.banjo entity.ocelot.hurt entity.ocelot.ambient entity.ocelot.death entity.panda.pre_sneeze
entity.panda.sneeze entity.panda.ambient entity.panda.death entity.panda.eat entity.panda.step
entity.panda.cant_breed entity.panda.aggressive_ambient entity.panda.worried_ambient entity.panda.hurt
entity.panda.bite entity.parrot.imitate.guardian entity.parrot.imitate.panda entity.parrot.imitate.pillager
entity.parrot.imitate.ravager entity.pillager.ambient entity.pillager.celebrate entity.pillager.death
entity.pillager.hurt entity.player.hurt_sweet_berry_bush event.raid.horn block.scaffolding.break
block.scaffolding.fall block.scaffolding.hit block.scaffolding.place block.scaffolding.step block.smoker.smoke
block.sweet_berry_bush.break block.sweet_berry_bush.place item.sweet_berries.pick_from_bush ui.loom.select_pattern
ui.loom.take_result ui.cartography_table.take_result ui.stonecutter.take_result ui.stonecutter.select_recipe
entity.villager.celebrate entity.villager.work_armorer entity.villager.work_butcher
entity.villager.work_cartographer entity.villager.work_cleric entity.villager.work_farmer
entity.villager.work_fisherman entity.villager.work_fletcher entity.villager.work_leatherworker
entity.villager.work_librarian entity.villager.work_mason entity.villager.work_shepherd
entity.villager.work_toolsmith entity.villager.work_weaponsmith entity.vindicator.celebrate
entity.wandering_trader.ambient entity.wandering_trader.death entity.wandering_trader.disappeared
entity.wandering_trader.drink_milk entity.wandering_trader.drink_potion entity.wandering_trader.hurt
entity.wandering_trader.no entity.wandering_trader.reappeared entity.wandering_trader.trade
entity.wandering_trader.yes entity.witch.celebrate`

// sounds maps the new sounds to older ones, "" for silence.
func sounds() map[string]string {
	m := map[string]string{}
	for _, name := range strings.Fields(newSounds) {
		m[name] = ""
	}
	for _, kind := range []string{"break", "fall", "hit", "place", "step"} {
		for block, as := range map[string]string{"bamboo": "wood", "scaffolding": "wood", "lantern": "metal"} {
			m["block."+block+"."+kind] = "block." + as + "." + kind
		}
	}
	for _, mob := range [][2]string{{"fox", "wolf"}, {"panda", "polar_bear"}, {"ravager", "polar_bear"},
		{"pillager", "vindicator"}, {"wandering_trader", "villager"}, {"ocelot", "cat"}} {
		for _, kind := range []string{"ambient", "hurt", "death"} {
			m["entity."+mob[0]+"."+kind] = "entity." + mob[1] + "." + kind
		}
	}
	for name, as := range map[string]string{
		"block.bamboo_sapling.break": "block.grass.break", "block.bamboo_sapling.hit": "block.grass.hit",
		"block.bamboo_sapling.place": "block.grass.place", "block.sweet_berry_bush.break": "block.grass.break",
		"block.sweet_berry_bush.place": "block.grass.place", "block.barrel.open": "block.chest.open",
		"block.barrel.close": "block.chest.close", "block.bell.use": "block.note_block.bell",
		"block.bell.resonate": "block.note_block.bell", "event.raid.horn": "block.note_block.bell",
		"block.composter.empty": "block.grass.break", "block.composter.fill": "block.grass.place",
		"block.composter.fill_success": "block.grass.place", "block.composter.ready": "block.grass.place",
		"block.crop.break": "block.grass.break", "block.nether_wart.break": "block.grass.break",
		"item.crop.plant": "block.grass.place", "item.nether_wart.plant": "block.grass.place",
		"block.campfire.crackle": "block.furnace.fire_crackle", "block.blastfurnace.fire_crackle": "block.furnace.fire_crackle",
		"block.smoker.smoke": "block.furnace.fire_crackle", "block.grindstone.use": "block.anvil.use",
		"ui.loom.select_pattern": "ui.button.click", "ui.loom.take_result": "ui.button.click",
		"ui.cartography_table.take_result": "ui.button.click", "ui.stonecutter.take_result": "ui.button.click",
		"ui.stonecutter.select_recipe": "ui.button.click", "item.crossbow.shoot": "entity.arrow.shoot",
		"item.crossbow.hit": "entity.arrow.hit", "block.note_block.iron_xylophone": "block.note_block.xylophone",
		"block.note_block.cow_bell": "block.note_block.bell", "block.note_block.didgeridoo": "block.note_block.bass",
		"block.note_block.bit": "block.note_block.harp", "block.note_block.banjo": "block.note_block.guitar",
		"entity.cat.stray_ambient": "entity.cat.ambient", "entity.player.hurt_sweet_berry_bush": "entity.player.hurt",
	} {
		m[name] = as
	}
	return m
}
