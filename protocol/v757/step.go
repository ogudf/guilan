package v757

import "github.com/ogudf/guilan/mcdata"

// introduced is what 1.18 added, shown to 1.17 as something it has.
func introduced() mcdata.Step {
	s := mcdata.Step{
		Items: map[string]string{disc: "music_disc_pigstep"},
		Sounds: map[string]string{
			"item.bundle.drop_contents": "entity.item.pickup", "item.bundle.insert": "entity.item.pickup",
			"item.bundle.remove_one": "entity.item.pickup", "block.growing_plant.crop": "item.crop.plant",
			"music_disc.otherside": "music_disc.pigstep",
		},
	}
	for _, biome := range []string{"dripstone_caves", "grove", "jagged_peaks", "lush_caves", "meadow",
		"frozen_peaks", "snowy_slopes", "stony_peaks"} {
		s.Sounds["music.overworld."+biome] = "music.game"
	}
	return s
}
