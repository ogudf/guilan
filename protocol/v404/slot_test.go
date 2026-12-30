package v404

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
)

// Every item comes back as itself, lookalikes included, in both slot formats.
func TestSlotRoundTrip(t *testing.T) {
	for n := range releases {
		c := codec(n)
		for _, name := range []string{"stone", "iron_sword", "trident", "netherite_sword", "netherite_block",
			"stripped_oak_wood", "tube_coral", "purple_bed", "crossbow"} {
			s := p.Stack(mcdata.ItemID(name), 1)
			s.Enchants = []p.Enchant{{ID: "sharpness", Level: 2}}
			if mcdata.MaxStack(s.ID) == 1 {
				s.Damage = 7
			}
			w := &p.Writer{}
			c.Dialect().WriteSlot(c, w, s)
			r := &p.Reader{B: w.B}
			got := c.Dialect().ReadSlot(c, r)
			if r.Err != nil || len(r.B) != 0 || got.ID != s.ID || got.Damage != s.Damage || got.Name != nil ||
				len(got.Enchants) != 1 {
				t.Errorf("%d: %s: %s %+v %v", n, name, mcdata.ItemName(got.ID), got, r.Err)
			}
		}
	}
}
