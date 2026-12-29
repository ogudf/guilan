package mcdata

import (
	"maps"
	"slices"
)

// BlockNames lists every block, sorted.
func BlockNames() []string {
	return slices.Sorted(slices.Values(append(slices.Collect(maps.Keys(blockByID)), icicle.Name)))
}

// ItemNames lists every item, sorted.
func ItemNames() []string { return slices.Sorted(maps.Keys(registries["item"])) }

// EffectNames lists every potion effect, sorted.
func EffectNames() []string { return slices.Sorted(maps.Keys(registries["mob_effect"])) }

// EnchantNames lists every enchantment, sorted.
func EnchantNames() []string { return slices.Sorted(maps.Keys(registries["enchantment"])) }

// PropertyValues maps every block state property to the values it takes in any
// block, sorted.
func PropertyValues() map[string][]string {
	out := map[string][]string{}
	for _, b := range blocks {
		for _, p := range b.Props {
			out[p.Name] = append(out[p.Name], p.Values...)
		}
	}
	for n, v := range out {
		slices.Sort(v)
		out[n] = slices.Compact(v)
	}
	return out
}
