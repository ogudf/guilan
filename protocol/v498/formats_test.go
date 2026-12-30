package v498

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
)

// Every item comes back as itself, lookalikes and the two stone slabs included.
func TestSlotRoundTrip(t *testing.T) {
	for n := range releases {
		c := codec(n)
		for _, name := range []string{"stone", "stone_slab", "smooth_stone_slab", "oak_sign", "red_dye",
			"crossbow", "netherite_sword", "netherite_block", "smithing_table"} {
			s := p.Stack(mcdata.ItemID(name), 1)
			s.Lore = []p.Text{p.T("x")}
			w := &p.Writer{}
			c.Dialect().WriteSlot(c, w, s)
			r := &p.Reader{B: w.B}
			if got := c.Dialect().ReadSlot(c, r); r.Err != nil || len(r.B) != 0 || got.ID != s.ID {
				t.Errorf("%d: %s: %s %v", n, name, mcdata.ItemName(got.ID), r.Err)
			}
		}
	}
}
