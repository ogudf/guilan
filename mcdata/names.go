package mcdata

import (
	"maps"
	"slices"
)

// ParticleNames lists the particles of the registry, sorted.
func ParticleNames() []string { return slices.Sorted(maps.Keys(registries["particle_type"])) }

// SoundNames lists the guilan's sounds: the ones of the registry and the ones a
// version declared, sorted.
func SoundNames() []string {
	names := maps.Clone(registries["sound_event"])
	for name := range content[SoundContent] {
		names[name] = 0
	}
	return slices.Sorted(maps.Keys(names))
}
