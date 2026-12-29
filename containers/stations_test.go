package containers

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

// table is a station window as click builds it.
func table(name string) (*station, *screen, []protocol.ItemStack) {
	st := &station{name: name}
	mine := make([]protocol.ItemStack, server.InventorySize)
	s := &screen{st: st, name: name, n: stationSlots, slots: st.view()}
	for i := server.SlotMain; i < server.SlotHotbar+9; i++ {
		s.slots = append(s.slots, &mine[i])
	}
	return st, s, mine
}

func at(slot, mode, button int) *protocol.ClickWindow {
	c := &protocol.ClickWindow{}
	c.Slot, c.Mode, c.Button = int16(slot), int32(mode), int8(button)
	return c
}

func count(name string, mine []protocol.ItemStack, more ...protocol.ItemStack) (n int) {
	for _, it := range append(more, mine...) {
		if !it.Empty() && mcdata.ItemName(it.ID) == name {
			n += int(it.Count)
		}
	}
	return
}

func TestSmithing(t *testing.T) {
	st, s, mine := table("smithing_table")
	sword := item("diamond_sword", 1)
	name := protocol.T("Minha")
	sword.Name, sword.Damage = &name, 100
	sword.Enchants = []protocol.Enchant{{ID: "sharpness", Level: 5}}
	sword.Lore = []protocol.Text{protocol.T("x")}
	hand := func(slot int) int { return s.n + slot - server.SlotMain }
	mine[server.SlotMain], mine[server.SlotMain+1] = sword, item("netherite_ingot", 3)
	s.shift(hand(server.SlotMain), hand)
	s.shift(hand(server.SlotMain+1), hand)
	if st.items[slotFirst].Empty() || st.items[slotSecond].Count != 3 {
		t.Fatal("inputs", st.items[slotFirst], st.items[slotSecond])
	}
	// Decorations and the result never take items.
	s.cursor = item("dirt", 1)
	for _, i := range []int{0, slotInfo, slotResult} {
		if s.accepts(i, s.cursor) {
			t.Fatal("accepts", i)
		}
	}
	st.press(s, at(slotResult, modeClick, 0), mine, nil) // cursor holds another item
	if st.items[slotSecond].Count != 3 {
		t.Fatal("spent without result")
	}
	s.cursor = protocol.ItemStack{}
	st.press(s, at(slotResult, modeShift, 0), mine, nil)
	got := mine[server.SlotHotbar]
	if mcdata.ItemName(got.ID) != "netherite_sword" || got.Damage != 100 || got.Name != &name ||
		len(got.Enchants) != 1 || len(got.Lore) != 1 {
		t.Fatal("result", got)
	}
	if !st.items[slotFirst].Empty() || st.items[slotSecond].Count != 2 {
		t.Fatal("cost")
	}
	st.press(s, at(slotResult, modeShift, 0), mine, nil)
	if count("netherite_sword", mine) != 1 {
		t.Fatal("duplicated")
	}
}

func TestResultNeedsRoom(t *testing.T) {
	st, s, mine := table("smithing_table")
	st.items[slotFirst], st.items[slotSecond] = item("diamond_boots", 1), item("netherite_ingot", 1)
	for i := range mine {
		mine[i] = item("dirt", 64)
	}
	for _, mode := range []int{modeShift, modeNumber, modeDrop} {
		st.press(s, at(slotResult, mode, 0), mine, nil)
	}
	if st.items[slotFirst].Empty() || st.items[slotSecond].Empty() {
		t.Fatal("inputs lost")
	}
}

func TestStonecutter(t *testing.T) {
	st, s, mine := table("stonecutter")
	st.items[slotStone] = item("stone", 40)
	opts := st.options()
	for i, o := range opts {
		if o == "stone_slab" {
			st.press(s, at(slotOptions+i, modeClick, 0), mine, nil)
		}
	}
	st.press(s, at(slotCut, modeShift, 0), mine, nil)
	if n := count("stone_slab", mine); n != 80 || !st.items[slotStone].Empty() {
		t.Fatal("slabs", n, opts)
	}
	for from, to := range cuts() {
		if len(to) > 9 {
			t.Error(from, to)
		}
	}
	if len(cuts()["stone_bricks"]) < 4 {
		t.Error(cuts()["stone_bricks"])
	}
}

func TestGrindstone(t *testing.T) {
	a, b := item("iron_sword", 1), item("iron_sword", 1)
	a.Damage, b.Damage = 200, 200
	a.Enchants = []protocol.Enchant{{ID: "sharpness", Level: 1}, {ID: "vanishing_curse", Level: 1}}
	got := grind(a, b)
	if got.Count != 1 || got.Damage != 250-(50+50+12) || len(got.Enchants) != 1 || len(a.Enchants) != 2 {
		t.Fatal(got)
	}
	if !grind(item("iron_sword", 1), protocol.ItemStack{}).Empty() || !grind(a, item("iron_axe", 1)).Empty() {
		t.Fatal("result from nothing")
	}
}

func TestLabel(t *testing.T) {
	it := item("netherite_sword", 1)
	if l := label(107, it); l.Name == nil || l.Name.Plain() != "Espada de Netherita" {
		t.Fatal("old client", l.Name)
	}
	if label(754, it).Name != nil || label(107, item("diamond_sword", 1)).Name != nil {
		t.Fatal("labelled what the client has")
	}
}
