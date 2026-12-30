package v404

import (
	"strings"

	"github.com/ogudf/guilan/mcdata"
)

// introduced is what 1.13 added, shown to 1.12 as something it has. What 1.12
// had as a data value, block entity or tag is not new and is in its tables.
func introduced() mcdata.Step {
	s := mcdata.Step{
		Blocks: map[string]string{
			"pumpkin": "carved_pumpkin", "shulker_box": "purple_shulker_box",
			"attached_pumpkin_stem": "pumpkin_stem[age=7]", "attached_melon_stem": "melon_stem[age=7]",
			"kelp": "water", "kelp_plant": "water", "seagrass": "water", "tall_seagrass": "water",
			"bubble_column": "water", "cave_air": "air", "void_air": "air", "dried_kelp_block": "green_wool",
			"turtle_egg": "stone_button", "sea_pickle": "torch", "blue_ice": "packed_ice", "conduit": "sea_lantern",
		},
		Items: map[string]string{
			"kelp": "short_grass", "seagrass": "short_grass", "dried_kelp": "bread",
			"smooth_stone": "stone", "smooth_quartz": "quartz_block", "smooth_sandstone": "sandstone",
			"smooth_red_sandstone": "red_sandstone", "petrified_oak_slab": "oak_slab",
			"mushroom_stem": "brown_mushroom_block", "trident": "iron_sword", "turtle_helmet": "iron_helmet",
			"turtle_scute": "flint", "phantom_membrane": "leather", "nautilus_shell": "flint",
			"heart_of_the_sea": "ender_pearl", "debug_stick": "stick",
			"cod_bucket": "water_bucket", "salmon_bucket": "water_bucket",
			"pufferfish_bucket": "water_bucket", "tropical_fish_bucket": "water_bucket",
		},
		Entities: map[string]string{"cod": "squid", "salmon": "squid", "pufferfish": "squid",
			"tropical_fish": "squid", "dolphin": "squid", "turtle": "pig", "drowned": "zombie", "phantom": "bat",
			"trident": "arrow"},
		Effects:  map[string]string{"slow_falling": "", "conduit_power": "water_breathing", "dolphins_grace": ""},
		Enchants: map[string]string{"loyalty": "", "impaling": "", "riptide": "", "channeling": ""},
		Particles: map[string]string{"squid_ink": "large_smoke", "bubble_pop": "bubble", "current_down": "bubble",
			"bubble_column_up": "bubble", "nautilus": "enchant", "dolphin": "happy_villager"},
		Sounds: sounds(),
	}
	for _, wood := range []string{"oak", "spruce", "birch", "jungle", "acacia", "dark_oak"} {
		s.Blocks["stripped_"+wood+"_log"] = wood + "_log"
		s.Blocks["stripped_"+wood+"_wood"] = wood + "_wood"
		s.Items["stripped_"+wood+"_wood"] = wood + "_log" // no bark item
		if wood != "oak" {
			for _, shape := range []string{"_button", "_pressure_plate", "_trapdoor"} {
				s.Blocks[wood+shape] = "oak" + shape
			}
		}
	}
	for _, stone := range []string{"prismarine", "prismarine_brick", "dark_prismarine"} {
		s.Blocks[stone+"_stairs"] = "stone_brick_stairs"
		s.Blocks[stone+"_slab"] = "stone_brick_slab"
	}
	for coral, wool := range map[string]string{"tube": "blue_wool", "brain": "pink_wool", "bubble": "purple_wool",
		"fire": "red_wool", "horn": "yellow_wool"} {
		s.Blocks[coral+"_coral_block"] = wool
		s.Blocks["dead_"+coral+"_coral_block"] = "light_gray_wool"
		for _, dead := range []string{"", "dead_"} {
			item := "short_grass"
			if dead != "" {
				item = "dead_bush"
			}
			// Most are under water: that is what is left of them.
			for _, form := range []string{"_coral", "_coral_fan", "_coral_wall_fan"} {
				s.Blocks[dead+coral+form] = "water"
				if form != "_coral_wall_fan" {
					s.Items[dead+coral+form] = item
				}
			}
		}
	}
	return s
}

// newSounds are the sounds of 1.13 that 1.12 has no name for.
const newSounds = `ambient.underwater.enter ambient.underwater.exit ambient.underwater.loop
ambient.underwater.loop.additions ambient.underwater.loop.additions.rare ambient.underwater.loop.additions.ultra_rare
block.beacon.activate block.beacon.ambient block.beacon.deactivate block.beacon.power_select
block.bubble_column.bubble_pop block.bubble_column.upwards_ambient block.bubble_column.upwards_inside
block.bubble_column.whirlpool_ambient block.bubble_column.whirlpool_inside block.conduit.activate
block.conduit.ambient block.conduit.ambient.short block.conduit.attack.target block.conduit.deactivate
block.coral_block.break block.coral_block.fall block.coral_block.hit block.coral_block.place block.coral_block.step
block.pumpkin.carve block.wet_grass.break block.wet_grass.fall block.wet_grass.hit block.wet_grass.place
block.wet_grass.step entity.cod.ambient entity.cod.death entity.cod.flop entity.cod.hurt entity.dolphin.ambient
entity.dolphin.ambient_water entity.dolphin.attack entity.dolphin.death entity.dolphin.eat entity.dolphin.hurt
entity.dolphin.jump entity.dolphin.play entity.dolphin.splash entity.dolphin.swim entity.drowned.ambient
entity.drowned.ambient_water entity.drowned.death entity.drowned.death_water entity.drowned.hurt
entity.drowned.hurt_water entity.drowned.shoot entity.drowned.step entity.drowned.swim entity.fish.swim
entity.husk.converted_to_zombie entity.parrot.imitate.drowned entity.parrot.imitate.phantom entity.phantom.ambient
entity.phantom.bite entity.phantom.death entity.phantom.flap entity.phantom.hurt entity.phantom.swoop
entity.player.splash.high_speed entity.puffer_fish.ambient entity.puffer_fish.blow_out entity.puffer_fish.blow_up
entity.puffer_fish.death entity.puffer_fish.flop entity.puffer_fish.hurt entity.puffer_fish.sting
entity.salmon.ambient entity.salmon.death entity.salmon.flop entity.salmon.hurt entity.skeleton_horse.ambient_water
entity.skeleton_horse.gallop_water entity.skeleton_horse.jump_water entity.skeleton_horse.step_water
entity.skeleton_horse.swim entity.squid.squirt entity.tropical_fish.ambient entity.tropical_fish.death
entity.tropical_fish.flop entity.tropical_fish.hurt entity.turtle.ambient_land entity.turtle.death
entity.turtle.death_baby entity.turtle.egg_break entity.turtle.egg_crack entity.turtle.egg_hatch entity.turtle.hurt
entity.turtle.hurt_baby entity.turtle.lay_egg entity.turtle.shamble entity.turtle.shamble_baby entity.turtle.swim
entity.zombie.converted_to_drowned entity.zombie.destroy_egg item.armor.equip_turtle item.axe.strip
item.bucket.empty_fish item.bucket.fill_fish item.trident.hit item.trident.hit_ground item.trident.return
item.trident.riptide_1 item.trident.riptide_2 item.trident.riptide_3 item.trident.throw item.trident.thunder
music.under_water`

// sounds maps the new sounds to older ones, "" for silence.
func sounds() map[string]string {
	m := map[string]string{}
	for _, name := range strings.Fields(newSounds) {
		m[name] = ""
	}
	for _, kind := range []string{"break", "fall", "hit", "place", "step"} {
		m["block.coral_block."+kind] = "block.stone." + kind
		m["block.wet_grass."+kind] = "block.grass." + kind
	}
	for _, mob := range []string{"cod", "salmon", "tropical_fish", "puffer_fish", "dolphin"} {
		for _, kind := range []string{"ambient", "hurt", "death"} {
			m["entity."+mob+"."+kind] = "entity.squid." + kind
		}
	}
	for _, kind := range []string{"ambient", "hurt", "death"} {
		m["entity.drowned."+kind] = "entity.zombie." + kind
		m["entity.drowned."+kind+"_water"] = "entity.zombie." + kind
		m["entity.phantom."+kind] = "entity.bat." + kind
	}
	for name, as := range map[string]string{
		"entity.drowned.step": "entity.zombie.step", "entity.drowned.shoot": "entity.arrow.shoot",
		"entity.phantom.flap": "entity.bat.takeoff", "entity.turtle.hurt": "entity.pig.hurt",
		"entity.turtle.death": "entity.pig.death", "item.trident.throw": "entity.arrow.shoot",
		"item.trident.hit": "entity.arrow.hit", "item.trident.hit_ground": "entity.arrow.hit",
		"item.bucket.empty_fish": "item.bucket.empty", "item.bucket.fill_fish": "item.bucket.fill",
		"item.armor.equip_turtle": "item.armor.equip_generic", "entity.player.splash.high_speed": "entity.player.splash",
		"entity.husk.converted_to_zombie":    "entity.zombie_villager.converted",
		"entity.zombie.converted_to_drowned": "entity.zombie_villager.converted",
	} {
		m[name] = as
	}
	return m
}
