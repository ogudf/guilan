package data_test

import (
	"maps"
	"slices"
	"testing"

	_ "github.com/ogudf/guilan"
	"github.com/ogudf/guilan/data"
	"github.com/ogudf/guilan/mcdata"
)

// Fails when the registry changed and go generate ./data was not run.
func TestInSync(t *testing.T) {
	for name, l := range map[string][2][]string{
		"blocks":     {data.Blocks, mcdata.BlockNames()},
		"items":      {data.Items, mcdata.ItemNames()},
		"entities":   {data.Entities, mcdata.EntityNames()},
		"effects":    {data.Effects, mcdata.EffectNames()},
		"enchants":   {data.Enchants, mcdata.EnchantNames()},
		"particles":  {data.Particles, mcdata.ParticleNames()},
		"sounds":     {data.Sounds, mcdata.SoundNames()},
		"properties": {data.Properties, slices.Sorted(maps.Keys(mcdata.PropertyValues()))},
	} {
		if !slices.Equal(l[0], l[1]) {
			t.Errorf("%s: %d constants, registry has %d; run go generate ./data", name, len(l[0]), len(l[1]))
		}
	}
	var values []string
	for _, v := range mcdata.PropertyValues() {
		values = append(values, v...)
	}
	slices.Sort(values)
	if !slices.Equal(data.Values, slices.Compact(values)) {
		t.Error("values out of date; run go generate ./data")
	}
}
