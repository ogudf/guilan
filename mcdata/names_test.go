package mcdata

import (
	"slices"
	"testing"
)

func TestParticleAndSoundNames(t *testing.T) {
	if p := ParticleNames(); !slices.IsSorted(p) || !slices.Contains(p, "sweep_attack") {
		t.Error("particles", len(p))
	}
	s := SoundNames()
	if !slices.IsSorted(s) || !slices.Contains(s, "entity.arrow.hit_player") || len(s) != len(slices.Compact(slices.Clone(s))) {
		t.Error("sounds", len(s))
	}
}
