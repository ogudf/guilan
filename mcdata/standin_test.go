package mcdata

import "testing"

func TestStandIn(t *testing.T) {
	for name, want := range map[string]string{
		"nether_sprouts": "short_grass", "glow_lichen": "vine", "dead_tube_coral": "dead_bush", "spore_blossom": "poppy",
	} {
		s, ok := StandIn(State(name))
		if !ok || BlockName(s) != want {
			t.Errorf("%s: %s %v, want %s", name, BlockName(s), ok, want)
		}
	}
	for _, name := range []string{"air", "light", "stone"} {
		if _, ok := StandIn(State(name)); ok {
			t.Error(name, "has no stand-in")
		}
	}
}
