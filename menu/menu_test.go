package menu

import (
	"testing"

	"github.com/ogudf/guilan/protocol"
)

func TestMenus(t *testing.T) {
	v, m := &viewer{}, NewMenus()
	var clicks []Click
	stone := protocol.Stack(1, 1)
	m.Inventory = func(protocol.UUID) []protocol.ItemStack { return []protocol.ItemStack{stone} }
	m.Open(v, Menu{Rows: 0, Build: func() map[int]Button {
		return map[int]Button{2: {Item: stone, OnClick: func(c Click) { clicks = append(clicks, c) }}, 3: {Item: stone}, 40: {Item: stone}}
	}})
	id := m.Window(v.ID())
	if id == 0 {
		t.Fatal("not open")
	}
	if menu, n := m.Shown(v.ID()); menu.Rows != 1 || n != 3 {
		t.Error("shown", menu.Rows, n)
	}
	items := v.sent[1].(*protocol.WindowItems).Items
	if len(items) != 45 || items[2].Count != 1 || items[9].Count != 1 || items[40].Count != 0 {
		t.Error("items", items)
	}
	click := func(slot int16, button byte, mode int32) bool {
		return m.Click(v, &protocol.ClickWindow{WindowID: id, Slot: slot, Button: int8(button), Mode: mode})
	}
	if !click(2, 1, 1) || !click(2, 0, 4) || !click(3, 0, 0) {
		t.Error("own clicks")
	}
	if len(clicks) != 1 || !clicks[0].Right || !clicks[0].Shift {
		t.Error("clicks", clicks)
	}
	if m.Click(v, &protocol.ClickWindow{WindowID: id + 1}) {
		t.Error("other window")
	}
	m.Closed(v, id+1)
	if m.Window(v.ID()) != id {
		t.Error("closed by another window")
	}
	n := len(v.sent)
	m.Refresh(v)
	if len(v.sent) != n+2 {
		t.Error("refresh")
	}
	m.Close(v)
	if _, ok := v.sent[len(v.sent)-1].(*protocol.CloseWindow); !ok || m.Window(v.ID()) != 0 {
		t.Error("close")
	}
	m.Open(v, Menu{Rows: 9, Build: func() map[int]Button { return nil }})
	if menu, _ := m.Shown(v.ID()); menu.Rows != 6 || m.Window(v.ID()) == id {
		t.Error("reopen")
	}
	m.Closed(v, m.Window(v.ID()))
	if m.Window(v.ID()) != 0 {
		t.Error("closed")
	}
	m.Open(v, Menu{Build: func() map[int]Button { return nil }})
	m.Forget(v.ID())
	if _, n := m.Shown(v.ID()); n != 0 || m.Window(v.ID()) != 0 {
		t.Error("forget")
	}
}
