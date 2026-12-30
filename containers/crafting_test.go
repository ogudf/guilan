package containers

import (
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

func TestRecipeNamesExist(t *testing.T) {
	for _, m := range []map[string]string{food, metal, other} {
		for in, out := range m {
			for _, n := range []string{in, out} {
				if mcdata.ItemID(n) == 0 {
					t.Error("unknown item", n)
				}
			}
		}
	}
}
