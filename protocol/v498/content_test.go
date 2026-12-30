package v498

import (
	"strings"
	"testing"

	"github.com/ogudf/guilan/mcdata"
)

// 1.14 has its content; 1.13 is shown what it has.
func TestContent(t *testing.T) {
	s := introduced()
	for name, as := range s.Blocks {
		as, _, _ = strings.Cut(as, "[")
		mcdata.State(name)
		mcdata.State(as)
	}
	for name, as := range s.Items {
		mcdata.ItemID(name)
		mcdata.ItemID(as)
	}
	for name, as := range s.Entities {
		mcdata.EntityID(name)
		mcdata.EntityID(as)
	}
	for name := range s.Blocks {
		state := mcdata.State(name)
		if codec(477).State(state) == 0 || mcdata.ShowState(404, state) == state {
			t.Error(name)
		}
		if codec(404).State(state) == 0 {
			t.Error("404", name)
		}
	}
	old := codec(404)
	if old.State(mcdata.State("smooth_stone_slab")) == old.State(mcdata.State("stone_slab")) {
		t.Error("stone slabs look alike on 1.13")
	}
}
