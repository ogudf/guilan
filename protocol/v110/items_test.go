package v110

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
)

// Items come back from the client as they were sent.
func TestSlotRoundTrip(t *testing.T) {
	sword := stack("diamond_sword")
	sword.Damage, sword.Tag = 7, "k"
	sword.Enchants = []p.Enchant{{ID: "sharpness", Level: 2}}
	c := codec(110)
	for _, s := range []p.ItemStack{sword, stack("lime_wool"), stack("stone"), stack("granite"), stack("bow"), {}} {
		w := &p.Writer{}
		writeSlot(c, w, s)
		r := &p.Reader{B: w.B}
		got := readSlot(c, r)
		if r.Err != nil || len(r.B) != 0 || got.ID != s.ID || got.Damage != s.Damage || got.Tag != s.Tag ||
			len(got.Enchants) != len(s.Enchants) {
			t.Errorf("%s: got %s %+v", mcdata.ItemName(s.ID), mcdata.ItemName(got.ID), got)
		}
	}
}

func TestAffixes(t *testing.T) {
	head, tail := affixes(p.C("red", "0123456789abcdefghij"), p.Text{})
	if head != "§c0123456789abcd" || tail != "§cefghij" {
		t.Errorf("%q %q", head, tail)
	}
}
