package containers

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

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

func TestCopperCuts(t *testing.T) {
	for _, c := range []struct {
		from, to string
		n        int
	}{{"copper_block", "cut_copper_slab", 8}, {"waxed_oxidized_copper", "waxed_oxidized_cut_copper", 4},
		{"exposed_cut_copper", "exposed_cut_copper_stairs", 1}, {"cut_copper", "cut_copper_slab", 2}, {"stone", "stone_slab", 2}} {
		st := &station{name: "stonecutter", choice: c.to}
		st.items[slotStone] = item(c.from, 1)
		if res, _ := st.result(); mcdata.ItemName(res.ID) != c.to || int(res.Count) != c.n {
			t.Error(c, res)
		}
	}
}
