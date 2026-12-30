package v404

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
)

// 1.13 has its content; 1.12 is shown what it has.
func TestContent(t *testing.T) {
	for _, name := range []string{"blue_ice", "stripped_oak_log", "tube_coral_block", "prismarine_stairs"} {
		s := mcdata.State(name)
		if codec(404).State(s) == 0 || mcdata.ShowState(340, s) == s {
			t.Error(name)
		}
	}
	for name, want := range map[string]string{"trident": "iron_sword", "stripped_oak_wood": "oak_log"} {
		if got := mcdata.Show(mcdata.ItemContent, 340, name); got != want {
			t.Error(name, got)
		}
	}
	// The block state of the client is its own, not the legacy code.
	if a, b := codec(393).State(mcdata.State("stone")), codec(404).State(mcdata.State("stone")); a != 1 || b != 1 {
		t.Error("stone", a, b)
	}
}
