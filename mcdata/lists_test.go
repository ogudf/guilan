package mcdata

import (
	"slices"
	"testing"
)

func TestNameLists(t *testing.T) {
	for name, c := range map[string]struct {
		list []string
		has  string
	}{
		"blocks":   {BlockNames(), "icicle"},
		"items":    {ItemNames(), "apple"},
		"effects":  {EffectNames(), "speed"},
		"enchants": {EnchantNames(), "sharpness"},
	} {
		if !slices.IsSorted(c.list) || !slices.Contains(c.list, c.has) {
			t.Errorf("%s: not sorted or without %q", name, c.has)
		}
	}
	for p, v := range PropertyValues() {
		if len(v) == 0 || !slices.IsSorted(v) || len(slices.Compact(slices.Clone(v))) != len(v) {
			t.Error(p, v)
		}
	}
	if !slices.Contains(PropertyValues()["facing"], "east") {
		t.Error("facing without east")
	}
}
