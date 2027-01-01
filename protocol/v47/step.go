package v47

import "github.com/ogudf/guilan/mcdata"

// introduced is what 1.9 added, shown to 1.8 as something it has.
func introduced() mcdata.Step {
	return mcdata.Step{
		Blocks: map[string]string{
			"end_rod": "torch", "chorus_plant": "purple_stained_glass", "chorus_flower": "purple_wool",
			"purpur_block": "quartz_block", "purpur_pillar": "quartz_pillar", "purpur_stairs": "quartz_stairs",
			"purpur_slab": "quartz_slab", "end_stone_bricks": "sandstone", "beetroots": "carrots",
			"dirt_path": "dirt", "end_gateway": "end_portal", "repeating_command_block": "command_block",
			"chain_command_block": "command_block", "frosted_ice": "ice", "structure_block": "command_block",
		},
		Items: map[string]string{
			"beetroot": "carrot", "beetroot_seeds": "wheat_seeds", "beetroot_soup": "mushroom_stew",
			"chorus_fruit": "apple", "popped_chorus_fruit": "brick", "dragon_breath": "glass_bottle",
			"splash_potion": "potion", "lingering_potion": "potion", "spectral_arrow": "arrow",
			"tipped_arrow": "arrow", "shield": "iron_door", "elytra": "leather_chestplate",
			"end_crystal": "nether_star", "spruce_boat": "oak_boat", "birch_boat": "oak_boat",
			"jungle_boat": "oak_boat", "acacia_boat": "oak_boat", "dark_oak_boat": "oak_boat",
		},
		Entities: map[string]string{"shulker": "slime", "shulker_bullet": "snowball", "spectral_arrow": "arrow",
			"dragon_fireball": "fireball", "area_effect_cloud": "snowball", "lingering_potion": "potion"},
		Effects:  map[string]string{"glowing": "", "levitation": "", "luck": "", "unluck": ""},
		Enchants: map[string]string{"frost_walker": "", "mending": ""},
		Particles: map[string]string{"dragon_breath": "witch", "end_rod": "firework", "damage_indicator": "crit",
			"sweep_attack": "explosion"},
	}
}

func introduce() { mcdata.Introduce(107, introduced()) }
