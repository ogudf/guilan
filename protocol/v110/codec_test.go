package v110

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110/v110test"
)

var releases = map[int32]string{107: "1.9", 108: "1.9.2", 109: "1.9.2", 110: "1.9.4"}

func stack(name string) p.ItemStack { return p.Stack(mcdata.ItemID(name), 1) }

// Every clientbound packet must parse with the schema of each version.
func TestSchema(t *testing.T) { v110test.Schema(t, releases) }

func codec(n int32) *Codec {
	c, _ := p.NewCodec(n)
	return c.(*Codec)
}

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

// Items come back from the client as they were sent.
func TestSlotRoundTrip(t *testing.T) {
	sword := stack("diamond_sword")
	sword.Damage, sword.Tag = 7, "k"
	sword.Enchants = []p.Enchant{{ID: "sharpness", Level: 2}}
	c := codec(110)
	for _, s := range []p.ItemStack{sword, stack("lime_wool"), stack("stone"), stack("granite"), stack("bow"), {}} {
		w := &p.Writer{}
		writeSlot(c, w, s)
		r := &p.Reader{B: w.B}
		got := readSlot(c, r)
		if r.Err != nil || len(r.B) != 0 || got.ID != s.ID || got.Damage != s.Damage || got.Tag != s.Tag ||
			len(got.Enchants) != len(s.Enchants) {
			t.Errorf("%s: got %s %+v", mcdata.ItemName(s.ID), mcdata.ItemName(got.ID), got)
		}
	}
}

func TestDecode(t *testing.T) {
	c := codec(107)
	w := &p.Writer{}
	w.VarInt(c.rel.IDs[p.StatePlay].Serverbound["block_place"])
	writePosition(w, p.BlockPos{X: -3, Y: 70, Z: -8})
	w.VarInt(1)
	w.VarInt(0)
	for range 3 {
		w.Byte(8)
	}
	pk, err := c.Decode(p.StatePlay, w.B)
	b, ok := pk.(*p.PlayerPlace)
	if err != nil || !ok || b.Pos != (p.BlockPos{X: -3, Y: 70, Z: -8}) || b.Face != p.FaceTop || b.Cursor.X != .5 {
		t.Fatal(err, pk)
	}
}

// Before 1.9.3 block entities follow the chunk in packets of their own.
func TestChunkBlockEntities(t *testing.T) {
	section := &p.ChunkSection{NonAir: 1}
	section.Blocks[0] = mcdata.State("player_head")
	chunk := &p.ChunkData{Sections: [16]*p.ChunkSection{section}}
	for n, want := range map[int32]int{107: 2, 108: 2, 109: 2, 110: 1} {
		out, err := codec(n).Encode(p.StatePlay, chunk)
		if err != nil || len(out) != want {
			t.Error(n, len(out), err)
		}
	}
}

// A descendant changes its own copy of the dialect only.
func TestDescendant(t *testing.T) {
	d := New()
	Drop[p.CollectItem](d, p.StatePlay)
	d.Meta.Insert(5)
	d.Meta.NoGravity = 5
	if d.Meta.HandState != 6 || d.Meta.Mob != 11 || d.Meta.Silent != 4 {
		t.Errorf("%+v", d.Meta)
	}
	out, err := codec(110).Encode(p.StatePlay, &p.CollectItem{})
	if err != nil || len(out) != 1 || New().Meta.NoGravity != -1 {
		t.Error("the parent changed", err)
	}
}

func TestAffixes(t *testing.T) {
	head, tail := affixes(p.C("red", "0123456789abcdefghij"), p.Text{})
	if head != "§c0123456789abcd" || tail != "§cefghij" {
		t.Errorf("%q %q", head, tail)
	}
}

// A lookalike carries the real name and comes back as the original; a forged
// mark is ignored.
func TestDisguise(t *testing.T) {
	c := codec(107)
	send := func(s p.ItemStack) (p.ItemStack, p.Compound) {
		w := &p.Writer{}
		writeSlot(c, w, s)
		raw := &p.Reader{B: w.B}
		raw.I16()
		raw.I8()
		raw.I16()
		tag := raw.NBT()
		return readSlot(c, &p.Reader{B: w.B}), tag
	}
	worn := stack("netherite_sword")
	worn.Damage = 7
	for _, s := range []p.ItemStack{stack("netherite_sword"), worn, stack("magma_block"), stack("netherite_ingot")} {
		got, tag := send(s)
		if tag["display"] == nil || got.ID != s.ID || got.Damage != s.Damage || got.Name != nil {
			t.Errorf("%s: %s %+v %v", mcdata.ItemName(s.ID), mcdata.ItemName(got.ID), got, tag)
		}
	}
	for _, n := range []string{"diamond_sword", "stone", "granite", "lime_wool", "golden_apple", "bow"} {
		if _, tag := send(stack(n)); tag != nil {
			t.Error(n, "is its own form", tag)
		}
	}
	id, damage := c.Item(mcdata.ItemID("diamond_sword"))
	w := &p.Writer{}
	w.I16(int16(id))
	w.I8(1)
	w.I16(damage)
	w.NBT(p.Compound{markItem: "netherite_sword", markSignature: "00000000000000000000000000000000"})
	if got := readSlot(c, &p.Reader{B: w.B}); got.ID != mcdata.ItemID("diamond_sword") {
		t.Error("forged", mcdata.ItemName(got.ID))
	}
}
