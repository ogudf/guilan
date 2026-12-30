package mcdata

import "testing"

func TestLegacy(t *testing.T) {
	old := uint16(States117() - 1)
	if Legacy(old) != old || Legacy(StateIcicle+1000) != StateIcicle+1000 {
		t.Fatal("states outside the newer range change")
	}
	for s := States117(); s < States(); s++ {
		if l := Legacy(uint16(s)); int(l) >= States117() {
			t.Fatal(Spec(uint16(s)), "has no 1.17 stand-in", l)
		}
		if id := BlockID(uint16(s)); int(LegacyBlockID(id)) >= blocks117 {
			t.Fatal(BlockName(uint16(s)), "block ID not translated")
		}
	}
	if LegacyBlockID(1) != 1 || LegacyItem(ItemID("apple")) != ItemID("apple") {
		t.Fatal("old content changed")
	}
	for id := range itemBlock {
		if LegacyItem(id) >= ExtBase {
			t.Fatal(ItemName(id), "item without stand-in")
		}
	}
}

func TestExtendTables(t *testing.T) {
	table := make([]uint16, States117())
	for i := range table {
		table[i] = uint16(i)
	}
	// A protocol without the newer blocks shows their stand-ins.
	got := ExtendStates(table, 0)
	if len(got) != len(stateBlock) || got[States117()] != Legacy(uint16(States117())) {
		t.Fatal(len(got))
	}
	if again := ExtendStates(got, 0); &again[0] != &got[0] && got[States117()] != 0 {
		t.Fatal("a complete table was copied")
	}
	if short := []uint16{1}; len(ExtendStates(short, 0)) != 1 {
		t.Fatal("not a 1.17 table")
	}
	blocks := ExtendBlocks(nil, 0)
	items := ExtendItems(map[int32]int32{}, 0)
	for i := blocks117; i < blocks117+len(newer.Blocks); i++ {
		if _, ok := blocks[int32(i)]; !ok {
			t.Fatal("block missing", i)
		}
	}
	for id := range itemBlock {
		if items[id] == 0 || items[id] >= ExtBase {
			t.Fatal("item without a wire ID", ItemName(id))
		}
	}
}

func TestHasValue(t *testing.T) {
	s := State("oak_stairs")
	if !HasValue(s, "facing", "east") || HasValue(s, "facing", "up") || HasValue(s, "nope", "x") {
		t.Fatal("property values")
	}
}
