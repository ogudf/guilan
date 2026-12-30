package v755

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
)

// What 1.17 added reaches it as itself and 1.16 as something it has.
func TestContent(t *testing.T) {
	for name := range introduced().Blocks {
		s := mcdata.State(name)
		if mcdata.ShowState(755, s) != s || name != "light" && codec(754).State(s) == 0 {
			t.Error("block", name)
		}
		if codec(755).State(s) != int32(s) {
			t.Error("state", name)
		}
	}
	for name, as := range introduced().Blocks {
		if as != "" && mcdata.ShowState(754, mcdata.State(name)) == 0 {
			t.Error("no stand-in", name, as)
		}
	}
	for name, as := range introduced().Items {
		mcdata.ItemID(name)
		mcdata.ItemID(as)
	}
	for _, name := range []string{"copper_ingot", "waxed_cut_copper_slab", "netherite_sword", "candle", "light"} {
		for _, n := range []int32{754, 755, 756} {
			c, s := codec(n), p.Stack(mcdata.ItemID(name), 1)
			w := &p.Writer{}
			c.Dialect().WriteSlot(c, w, s)
			if got := c.Dialect().ReadSlot(c, &p.Reader{B: w.B}); got.ID != s.ID {
				t.Error(n, name, mcdata.ItemName(got.ID))
			}
		}
	}
}
