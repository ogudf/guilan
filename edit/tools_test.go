package edit

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

func TestTools(t *testing.T) {
	f := newStudio(t)
	f.build()
	f.do(func(*server.World) {
		inv := f.p.Inventory()
		for i, tool := range tools {
			if inv.Get(server.SlotHotbar+i).ID != mcdata.ItemID(tool.item) {
				t.Error("missing tool", tool.name)
			}
		}
		slot := &protocol.CreativeSlot{Slot: int16(server.SlotHotbar)}
		if f.m.guard(f.p, slot) {
			t.Error("tool overwritten")
		}
		f.m.toggleTools(f.p, f.s)
		if !f.s.hidden || !f.m.guard(f.p, slot) || inv.Get(server.SlotHotbar).ID == mcdata.ItemID("wooden_axe") {
			t.Error("hidden")
		}
		f.m.toggleTools(f.p, f.s)
		if f.s.hidden || inv.Get(server.SlotHotbar).ID != mcdata.ItemID("wooden_axe") {
			t.Error("shown again")
		}
	})
}

func TestQuestion(t *testing.T) {
	f := newStudio(t)
	f.build()
	f.do(func(*server.World) {
		var got []string
		say := func(s string) bool { return f.m.answer(f.p, &protocol.ChatMessage{Message: s}) }
		if !say("oi") {
			t.Error("swallowed a line nobody asked for")
		}
		f.m.ask(f.p, f.s, "nome", func(s string) { got = append(got, s) })
		if !say("/cmd") || say(" §cabc ") || !say("again") {
			t.Error("answer")
		}
		f.m.ask(f.p, f.s, "nome", func(s string) { got = append(got, s) })
		if say("cancelar") || len(got) != 1 || got[0] != "cabc" {
			t.Error(got)
		}
	})
}
