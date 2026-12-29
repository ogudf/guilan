package v578

import "github.com/ogudf/guilan/mcdata"

// introduced is what 1.15 added, shown to 1.14 as something it has.
func introduced() mcdata.Step {
	s := mcdata.Step{
		Blocks: map[string]string{
			"beehive": "barrel", "bee_nest": "yellow_terracotta",
			"honey_block": "orange_stained_glass", "honeycomb_block": "orange_terracotta",
		},
		Items: map[string]string{
			"bee_spawn_egg": "bat_spawn_egg", "honeycomb": "gold_nugget", "honey_bottle": "potion",
		},
		Entities: map[string]string{"bee": "bat"},
		Particles: map[string]string{"dripping_honey": "dripping_lava", "falling_honey": "falling_lava",
			"landing_honey": "landing_lava", "falling_nectar": "happy_villager"},
		Sounds: map[string]string{
			"entity.bee.death": "entity.bat.death", "entity.bee.hurt": "entity.bat.hurt",
			"entity.bee.sting": "entity.bat.hurt", "entity.bee.loop": "entity.bat.ambient",
			"entity.bee.loop_aggressive": "entity.bat.ambient", "entity.bee.pollinate": "entity.bat.ambient",
			"block.beehive.enter": "block.barrel.close", "block.beehive.exit": "block.barrel.open",
			"block.beehive.work": "block.wood.hit", "block.beehive.drip": "block.slime_block.step",
			"block.beehive.shear": "entity.sheep.shear", "item.honey_bottle.drink": "entity.generic.drink",
			"entity.iron_golem.damage": "entity.iron_golem.hurt", "entity.iron_golem.repair": "block.anvil.use",
		},
	}
	for kind, as := range map[string]string{"break": "break", "fall": "fall", "hit": "hit", "place": "place",
		"slide": "step", "step": "step"} {
		s.Sounds["block.honey_block."+kind] = "block.slime_block." + as
	}
	return s
}
