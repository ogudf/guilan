package v498

import (
	"slices"
	"strings"
	"testing"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
	"github.com/ogudf/guilan/protocol/v110/v110test"
)

var releases = map[int32]string{477: "1.14", 480: "1.14.1", 485: "1.14.1", 490: "1.14.3", 498: "1.14.4"}

func codec(n int32) *v110.Codec {
	c, _ := p.NewCodec(n)
	return c.(*v110.Codec)
}

func TestSchema(t *testing.T) {
	v110test.Schema(t, releases, &p.UpdateTags{}, &p.DeclareCommands{Commands: []string{"kit"}},
		&p.StopSound{Name: "entity.arrow.hit"}, &p.UpdateViewPosition{X: -1, Z: 2},
		&p.UpdateViewDistance{Distance: 8},
		&p.OpenWindow{WindowID: 1, Type: p.WindowSmoker, Title: p.T("x")},
		&p.SpawnEntity{EntityID: 3, Type: mcdata.EntityID("trident"), Loc: p.Location{}},
		&p.SpawnLiving{EntityID: 4, Type: mcdata.EntityID("wandering_trader")},
		&p.EntityMetadata{EntityID: 1, Kind: p.KindThrown,
			Meta: p.Metadata{Pose: poseDying, Item: p.Stack(mcdata.ItemID("ender_pearl"), 1)}},
		&p.SetSlot{Item: p.ItemStack{ID: mcdata.ItemID("crossbow"), Count: 1, Lore: []p.Text{p.T("x")}}},
		&p.Particles{Name: "campfire_cosy_smoke", Count: 1})
}

// Every item comes back as itself, lookalikes and the two stone slabs included.
func TestSlotRoundTrip(t *testing.T) {
	for n := range releases {
		c := codec(n)
		for _, name := range []string{"stone", "stone_slab", "smooth_stone_slab", "oak_sign", "red_dye",
			"crossbow", "netherite_sword", "netherite_block", "smithing_table"} {
			s := p.Stack(mcdata.ItemID(name), 1)
			s.Lore = []p.Text{p.T("x")}
			w := &p.Writer{}
			c.Dialect().WriteSlot(c, w, s)
			r := &p.Reader{B: w.B}
			if got := c.Dialect().ReadSlot(c, r); r.Err != nil || len(r.B) != 0 || got.ID != s.ID {
				t.Errorf("%d: %s: %s %v", n, name, mcdata.ItemName(got.ID), r.Err)
			}
		}
	}
}

// 1.14 has its content; 1.13 is shown what it has.
func TestContent(t *testing.T) {
	s := introduced()
	for name, as := range s.Blocks {
		as, _, _ = strings.Cut(as, "[")
		mcdata.State(name)
		mcdata.State(as)
	}
	for name, as := range s.Items {
		mcdata.ItemID(name)
		mcdata.ItemID(as)
	}
	for name, as := range s.Entities {
		mcdata.EntityID(name)
		mcdata.EntityID(as)
	}
	for name := range s.Blocks {
		state := mcdata.State(name)
		if codec(477).State(state) == 0 || mcdata.ShowState(404, state) == state {
			t.Error(name)
		}
		if codec(404).State(state) == 0 {
			t.Error("404", name)
		}
	}
	old := codec(404)
	if old.State(mcdata.State("smooth_stone_slab")) == old.State(mcdata.State("stone_slab")) {
		t.Error("stone slabs look alike on 1.13")
	}
}

func TestDecode(t *testing.T) {
	for n := range releases {
		c := codec(n)
		decode := func(name string, body ...byte) p.Packet {
			t.Helper()
			id, ok := c.Release().IDs[p.StatePlay].Serverbound[name]
			if !ok {
				t.Fatal(n, "no packet", name)
			}
			pk, err := c.Decode(p.StatePlay, append([]byte{byte(id)}, body...))
			if err != nil {
				t.Fatal(n, name, err)
			}
			return pk
		}
		pos := p.BlockPos{X: -30000, Y: 70, Z: 12345}
		w := &p.Writer{}
		c.Dialect().WritePosition(w, pos)
		dig := append(append([]byte{0}, w.B...), 1)
		if v, ok := decode("block_dig", dig...).(*p.PlayerDig); !ok || v.Pos != pos {
			t.Error(n, "dig", v)
		}
		// Main hand, position, top face, cursor, not inside.
		place := append(append(append([]byte{0}, w.B...), 1), make([]byte, 13)...)
		if v, ok := decode("block_place", place...).(*p.PlayerPlace); !ok || v.Pos != pos || v.Face != 1 {
			t.Error(n, "place", v)
		}
	}
}

// The height map is in the chunk, after the light.
func TestChunk(t *testing.T) {
	section := &p.ChunkSection{NonAir: 1}
	section.Blocks[0] = mcdata.State("stone")
	out, err := codec(498).Encode(p.StatePlay, &p.ChunkData{Sections: [16]*p.ChunkSection{4: section}})
	if err != nil || len(out) != 2 {
		t.Fatal(len(out), err)
	}
	r := &p.Reader{B: out[1][1:]}
	r.I32()
	r.I32()
	r.Bool()
	r.VarInt()
	if v, ok := r.NBT()["MOTION_BLOCKING"].([]int64); !ok || len(v) != 36 || v[0] != 65 {
		t.Error(v)
	}
}

// Only 1.14.4 acknowledges a dig that was accepted.
func TestDigAck(t *testing.T) {
	for n := range releases {
		out, err := codec(n).Encode(p.StatePlay, &p.DigAck{Success: true})
		if err != nil || (len(out) == 1) != (n == 498) {
			t.Error(n, len(out), err)
		}
	}
}

// The stone_slab an older client has is the smooth one.
func TestOldStoneSlab(t *testing.T) {
	smooth := mcdata.ItemID("smooth_stone_slab")
	for _, n := range []int32{340, 404} {
		c := codec(n)
		w := &p.Writer{}
		c.Dialect().WriteSlot(c, w, p.Stack(smooth, 1))
		if got := c.Dialect().ReadSlot(c, &p.Reader{B: w.B}); got.ID != smooth || len(w.B) > 8 {
			t.Error(n, mcdata.ItemName(got.ID), len(w.B))
		}
	}
}

// The pose and the bed of a sleeper shift the later metadata.
func TestMetadataLayout(t *testing.T) {
	m := New().Meta
	got := []int{m.NoGravity, m.HandState, m.Arrows, m.Mob, m.Absorption, m.SkinParts, m.MainHand, m.StandFlags, m.Item}
	if want := []int{5, 7, 11, 13, 13, 15, 16, 13, 7}; !slices.Equal(got, want) {
		t.Error(got)
	}
}
