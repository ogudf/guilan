package v498

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110/v110test"
)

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
