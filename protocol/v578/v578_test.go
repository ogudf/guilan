package v578

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	v110 "github.com/ogudf/guilan/protocol/v110"
	"github.com/ogudf/guilan/protocol/v110/v110test"
)

var releases = map[int32]string{573: "1.15.2", 575: "1.15.2", 578: "1.15.2"}

func TestSchema(t *testing.T) {
	v110test.Schema(t, releases, &p.UpdateTags{}, &p.DeclareCommands{Commands: []string{"kit"}},
		&p.StopSound{Name: "entity.bee.sting"}, &p.UpdateViewPosition{X: -1, Z: 2},
		&p.UpdateViewDistance{Distance: 8}, &p.GameState{Reason: p.GameImmediateSpawn, Value: 1},
		&p.OpenWindow{WindowID: 1, Type: p.WindowSmoker, Title: p.T("x")}, &p.DigAck{Success: true},
		&p.SpawnEntity{EntityID: 3, Type: mcdata.EntityID("trident")},
		&p.SpawnLiving{EntityID: 4, Type: mcdata.EntityID("bee")},
		&p.Particles{Name: "dripping_honey", Count: 1})
}

func codec(n int32) *v110.Codec {
	c, _ := p.NewCodec(n)
	return c.(*v110.Codec)
}

// 1.15 has bees and honey, 1.14 is shown others.
func TestContent(t *testing.T) {
	for _, name := range []string{"beehive", "bee_nest", "honey_block", "honeycomb_block", "honey_bottle",
		"honeycomb", "bee_spawn_egg"} {
		now, _ := codec(578).Item(mcdata.ItemID(name))
		old, _ := codec(498).Item(mcdata.ItemID(name))
		if now != tables().Item[mcdata.ItemID(name)] || now == 0 || old == 0 {
			t.Error(name, now, old)
		}
	}
	for name, want := range map[string]int32{"beehive": 11311, "honey_block": 11335} {
		s := mcdata.State(name)
		if got := codec(578).State(s); got != int32(tables().State[s]) || got < want {
			t.Error(name, got)
		}
		if got := codec(498).State(s); got == 0 || got >= 11271 {
			t.Error(name, "on 1.14", got)
		}
	}
}

// Spawn packets carry no metadata, particles carry doubles.
func TestLayouts(t *testing.T) {
	encode := func(pk p.Packet) []byte {
		out, err := codec(578).Encode(p.StatePlay, pk)
		if err != nil || len(out) != 1 {
			t.Fatalf("%T: %d packets, %v", pk, len(out), err)
		}
		return out[0]
	}
	if b := encode(&p.SpawnPlayer{EntityID: 2}); len(b) != 1+1+16+24+2 {
		t.Error("player", len(b))
	}
	b := encode(&p.Particles{Name: "flame", Pos: p.Vec3{X: 1.5, Y: 64, Z: -3}})
	r := &p.Reader{B: b[6:]}
	if x, y, z := r.F64(), r.F64(), r.F64(); x != 1.5 || y != 64 || z != -3 {
		t.Error("particles", x, y, z)
	}
	encode(&p.GameState{Reason: p.GameImmediateSpawn, Value: 1})
	// A column of the data: the biomes are before its size.
	chunk := &p.ChunkData{Sections: [16]*p.ChunkSection{0: {NonAir: 1}}}
	chunk.Sections[0].Blocks[0] = mcdata.State("stone")
	out, err := codec(578).Encode(p.StatePlay, chunk)
	if err != nil || len(out) != 2 {
		t.Fatal(len(out), err)
	}
	r = &p.Reader{B: out[1][1:]}
	r.I32()
	r.I32()
	r.Bool()
	r.VarInt()
	r.NBT()
	for range 1024 {
		if r.I32() != 1 {
			t.Fatal("biomes")
		}
	}
	if n := r.VarInt(); r.Err != nil || int(n)+1 != len(r.B) { // no block entities
		t.Error("data", n, len(r.B), r.Err)
	}
}

// The stingers shift the later metadata, and every item comes back as itself.
func TestItemsAndMetadata(t *testing.T) {
	if m := New().Meta; m.Arrows != 11 || m.Absorption != 14 || m.StandFlags != 14 {
		t.Error(m.Arrows, m.Absorption, m.StandFlags)
	}
	for n := range releases {
		c := codec(n)
		for _, name := range []string{"stone", "beehive", "honey_bottle", "barrel", "potion", "netherite_sword"} {
			w := &p.Writer{}
			c.Dialect().WriteSlot(c, w, p.Stack(mcdata.ItemID(name), 1))
			if got := c.Dialect().ReadSlot(c, &p.Reader{B: w.B}); got.ID != mcdata.ItemID(name) {
				t.Error(n, name, mcdata.ItemName(got.ID))
			}
		}
	}
}
