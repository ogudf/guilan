package server

import (
	"testing"

	"github.com/ogudf/guilan/protocol"
)

func TestInventoryCountTake(t *testing.T) {
	_, w := stopped(t, Options{})
	p, _ := add(w, "Ana")
	inv := p.Inventory()
	inv.Set(9, protocol.Stack(5, 3))
	inv.Set(10, protocol.Stack(5, 4))
	inv.Set(11, protocol.Stack(6, 1))
	inv.SetCursor(protocol.Stack(5, 2))
	five := func(it protocol.ItemStack) bool { return it.ID == 5 }
	if inv.Count(five) != 9 {
		t.Fatal(inv.Count(five))
	}
	if inv.Take(10, five) || inv.Count(five) != 9 {
		t.Fatal("took without enough")
	}
	if !inv.Take(8, five) || inv.Count(five) != 1 || !inv.Get(10).Empty() || inv.Get(11).Count != 1 {
		t.Fatal(inv.Count(five))
	}
}
