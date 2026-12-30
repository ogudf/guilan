package v110

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/ogudf/guilan/mcdata"
)

func TestBlocks(t *testing.T) {
	c := codec(110)
	for name, want := range map[string]int32{"air": 0, "stone": 1 << 4, "granite": 1<<4 | 1, "oak_planks": 5 << 4,
		"red_wool": 35<<4 | 14, "red_concrete": 159<<4 | 14, "magma_block": 87 << 4,
		"red_shulker_box": 159<<4 | 14, "red_glazed_terracotta": 159<<4 | 14} {
		if got := c.State(mcdata.State(name)); got != want {
			t.Errorf("%s: %d:%d", name, got>>4, got&15)
		}
	}
}

// No block state or item may reach the client with a number 1.9 lacks.
func TestOnlyNumbersOf19(t *testing.T) {
	b, err := os.ReadFile("testdata/ids.json")
	if err != nil {
		t.Fatal(err)
	}
	var ids struct{ Blocks, Items []int32 }
	if err := json.Unmarshal(b, &ids); err != nil {
		t.Fatal(err)
	}
	blocks, items := map[int32]bool{}, map[int32]bool{}
	for _, id := range ids.Blocks {
		blocks[id], items[id] = true, true
	}
	for _, id := range ids.Items {
		items[id] = true
	}
	c := codec(107)
	for s := range mcdata.States() {
		if id := c.State(uint16(s)) >> 4; !blocks[id] {
			t.Errorf("%s: block %d", mcdata.Spec(uint16(s)), id)
		}
	}
	for id := int32(1); id < mcdata.ExtBase*2; id++ {
		if n, _ := c.Item(id); n != 0 && !items[n] {
			t.Errorf("%s: item %d", mcdata.ItemName(id), n)
		}
	}
}

// Every mob reaches 1.9 as a type it has.
func TestOnlyMobsOf19(t *testing.T) {
	c := codec(107)
	for _, name := range mcdata.EntityNames() {
		if _, living := mcdata.EntityHealth(mcdata.EntityID(name)); !living || name == "player" {
			continue
		}
		id, ok := c.EntityType(mcdata.EntityID(name))
		if !ok || !(id >= 48 && id <= 69 || id >= 90 && id <= 101 || id == 120 || id == 30) {
			t.Errorf("%s: type %d", name, id)
		}
	}
}
