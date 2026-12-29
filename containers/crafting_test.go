package containers

import (
	"reflect"
	"testing"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

func TestLoom(t *testing.T) {
	st, s, mine := table("loom")
	st.items[slotBanner], st.items[slotDye] = item("white_banner", 2), item("red_dye", 2)
	if st.size() != loomSlots || len(s.slots) != loomSlots+36 {
		t.Fatal("size", st.size())
	}
	for i := range st.weaves() {
		if o := st.optionSlot(i); o >= loomSlots || st.input(o) || o == slotWoven {
			t.Fatal("choice outside the window", o)
		}
	}
	st.press(s, at(st.optionSlot(2), modeClick, 0), mine, nil)
	st.press(s, at(slotWoven, modeShift, 0), mine, nil)
	got := mine[server.SlotHotbar]
	if got.Count != 2 || len(patterns(got.Extra)) != 1 || !st.items[slotBanner].Empty() || !st.items[slotDye].Empty() {
		t.Fatal(got, st.items[slotBanner])
	}
	// The pattern item chooses by itself, is kept, and layers stop at six.
	banner := got
	banner.Count = 1
	for range maxPatterns {
		st.items[slotBanner], st.items[slotDye], st.items[slotPattern] = banner, item("blue_dye", 1), item("skull_banner_pattern", 1)
		if res, _ := st.result(); !res.Empty() {
			banner = res
		}
	}
	if len(patterns(banner.Extra)) != maxPatterns || len(patterns(got.Extra)) != 1 {
		t.Fatal(len(patterns(banner.Extra)), "tags shared")
	}
}

func TestCartography(t *testing.T) {
	st, s, mine := table("cartography_table")
	st.items[slotFirst], st.items[slotSecond] = item("filled_map", 1), item("map", 1)
	st.press(s, at(slotResult, modeShift, 0), mine, nil)
	if count("filled_map", mine) != 2 || !st.items[slotFirst].Empty() || !st.items[slotSecond].Empty() {
		t.Fatal("copy", mine)
	}
	m := item("filled_map", 1)
	for range 4 {
		m = chart(m, item("paper", 1))
	}
	if m.Empty() || !chart(m, item("paper", 1)).Empty() {
		t.Fatal("zoom", m)
	}
	locked := chart(m, item("glass_pane", 1))
	if locked.Empty() || !chart(locked, item("glass_pane", 1)).Empty() {
		t.Fatal("lock", locked)
	}
}

func TestTrim(t *testing.T) {
	st, s, mine := table("smithing_table")
	st.items[slotFirst], st.items[slotSecond] = item("iron_chestplate", 1), item("gold_ingot", 2)
	if res, _ := st.result(); !res.Empty() {
		t.Fatal("no pattern chosen")
	}
	st.press(s, at(st.optionSlot(10), modeClick, 0), mine, nil)
	st.press(s, at(slotResult, modeClick, 0), mine, nil)
	trim, _ := s.cursor.Extra[trimTag].(protocol.Compound)
	if trim["material"] != "minecraft:gold" || trim["pattern"] != "minecraft:"+trimPatterns[10] || st.items[slotSecond].Count != 1 {
		t.Fatal(s.cursor)
	}
	if !trimmed(s.cursor, "gold_ingot", trimPatterns[10]).Empty() {
		t.Fatal("same trim again")
	}
	if len(label(754, s.cursor).Lore) != 1 || len(label(trimProtocol, s.cursor).Lore) != 0 {
		t.Fatal("label")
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

func TestGrindExperience(t *testing.T) {
	st, s, mine := table("grindstone")
	a := item("iron_sword", 1)
	a.Enchants = []protocol.Enchant{{ID: "sharpness", Level: 3}, {ID: "vanishing_curse", Level: 1}}
	st.items[slotFirst] = a
	got, calls := 0, 0
	reward := func(n int) { got += n; calls++ }
	for range 2 {
		st.press(s, at(slotResult, modeShift, 0), mine, nil, reward)
	}
	if calls != 1 || got < 12 || got > 23 {
		t.Fatal(calls, got)
	}
}

func TestShulkerItem(t *testing.T) {
	name := protocol.T("Meu")
	name.NoItalic = true
	lore := protocol.C("gray", "x")
	color := int32(0x123456)
	full := protocol.ItemStack{ID: mcdata.ItemID("crossbow"), Count: 1, Name: &name, Lore: []protocol.Text{lore},
		Enchants: []protocol.Enchant{{ID: "multishot", Level: 1}}, Damage: 3, Unbreakable: true, Color: &color, HideFlags: 5,
		Glint: true, Tag: "k", Instrument: "ponder_goat_horn", Extra: protocol.Compound{"Potion": "minecraft:water"}}
	arrow := item("arrow", 1)
	full.Charged = &arrow
	b := &block{name: "red_shulker_box", items: make([]protocol.ItemStack, 27)}
	b.items[0], b.items[26] = full, item("dirt", 64)
	it := packBox(b)
	var w protocol.Writer
	w.NBT(it.Extra) // must be encodable as it is
	got := &block{name: b.name, items: make([]protocol.ItemStack, 27)}
	unpackBox(it, got)
	if !reflect.DeepEqual(got.items, b.items) {
		t.Fatalf("%+v", got.items[0])
	}
	if got.box.Extra != nil || it.Extra[blockEntityTag] == nil {
		t.Fatal("box", got.box)
	}
	// Hostile contents are ignored.
	bad := item("red_shulker_box", 1)
	bad.Extra = protocol.Compound{blockEntityTag: protocol.Compound{"Items": []any{
		"x", protocol.Compound{"Slot": int8(99), "id": "minecraft:dirt", "Count": int8(1)},
		protocol.Compound{"Slot": int8(-1), "id": "minecraft:dirt", "Count": int8(1)},
		protocol.Compound{"Slot": int8(1), "id": "minecraft:shulker_box", "Count": int8(1)},
	}}}
	empty := &block{name: b.name, items: make([]protocol.ItemStack, 27)}
	unpackBox(bad, empty)
	for _, s := range empty.items {
		if !s.Empty() {
			t.Fatal(s)
		}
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
