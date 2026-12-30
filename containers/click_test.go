package containers

import (
	"testing"

	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

func TestClicks(t *testing.T) {
	a, b := item("coal", 10), protocol.ItemStack{}
	s := &screen{name: "chest", n: 1, slots: []*protocol.ItemStack{&a, &b}}
	s.press(0, true) // half
	if a.Count != 5 || s.cursor.Count != 5 {
		t.Fatal("split", a.Count, s.cursor.Count)
	}
	s.press(1, false)
	if b.Count != 5 || !s.cursor.Empty() {
		t.Fatal("put", b.Count)
	}
	s.press(0, false)
	s.gather()
	if s.cursor.Count != 10 || !b.Empty() {
		t.Fatal("gather", s.cursor.Count)
	}
}

func TestNoBoxInBox(t *testing.T) {
	mine := make([]protocol.ItemStack, server.InventorySize)
	box := make([]protocol.ItemStack, 27)
	s := &screen{name: "shulker_box", n: 27}
	for i := range box {
		s.slots = append(s.slots, &box[i])
	}
	for i := server.SlotMain; i < server.SlotHotbar+9; i++ {
		s.slots = append(s.slots, &mine[i])
	}
	hand := func(slot int) int { return s.n + slot - server.SlotMain }
	mine[server.SlotHotbar] = item("blue_shulker_box", 1)
	s.shift(hand(server.SlotHotbar), hand)
	s.cursor = item("shulker_box", 1)
	s.press(0, false)
	for _, it := range box {
		if !it.Empty() {
			t.Fatal("box inside box", it)
		}
	}
}

// A short inventory must not panic on the off hand key.
func TestClickOwnShort(t *testing.T) {
	inv := make([]protocol.ItemStack, server.SlotOffhand)
	var cursor protocol.ItemStack
	var d Drag
	ClickOwn(inv, &cursor, &d, at(server.SlotHotbar, modeNumber, 40))
}
