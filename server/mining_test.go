package server

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

func TestSyncMining(t *testing.T) {
	_, w := stopped(t, Options{})
	p, l := add(w, "Ana")
	pick := protocol.Stack(mcdata.ItemID("diamond_pickaxe"), 1)
	pick.Enchants = []protocol.Enchant{{ID: "efficiency", Level: 3}}
	p.inv.slots[SlotHotbar] = pick
	bonus := func() []float64 {
		var out []float64
		for _, a := range sent[*protocol.EntityAttributes](l) {
			out = append(out, a.Attributes[0].Value)
		}
		l.got = nil
		return out
	}
	p.syncMining()
	p.syncMining()
	if b := bonus(); len(b) != 1 || b[0] != 10 {
		t.Fatal(b)
	}
	p.inv.slots[SlotHotbar] = protocol.ItemStack{}
	p.syncMining()
	if b := bonus(); len(b) != 1 || b[0] != 0 {
		t.Fatal(b)
	}
	l.protocol, p.inv.slots[SlotHotbar] = 763, pick
	p.syncMining()
	if bonus() != nil {
		t.Fatal("old clients read the enchantment")
	}
	if !p.instaBreaks(mcdata.State("torch")) || p.instaBreaks(mcdata.State("obsidian")) {
		t.Fatal("instant break")
	}
}
