package v775

import (
	"slices"
	"testing"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
)

func TestData(t *testing.T) {
	for protocol := int32(775); protocol <= 779; protocol++ {
		c, r := codec(t, protocol), load()[protocol]
		d := c.Dialect()
		for s := range mcdata.States() {
			if to := d.State(c, uint16(s)); (to == 0) != (mcdata.BlockName(uint16(s)) == "air") {
				t.Fatalf("%d: state %d (%s) -> %d", protocol, s, mcdata.BlockName(uint16(s)), to)
			}
		}
		if got := d.State(c, mcdata.StateIcicle); r.Icicle == 0 || got != int32(r.Icicle) {
			t.Error(protocol, "icicle", got)
		}
		for _, n := range [][2]string{{"item", "diamond_sword"}, {"item", "short_grass"}, {"item", "mace"},
			{"item", "netherite_spear"}, {"entity_type", "splash_potion"}, {"entity_type", "wind_charge"},
			{"mob_effect", "darkness"}, {"sound_event", "entity.generic.explode"}} {
			number(t, protocol, n[0], n[1])
		}
		for _, n := range [][2]string{{"world_clock", "overworld"}, {"worldgen/biome", "plains"}, {"damage_type", "arrow"}} {
			if !slices.Contains(r.Synced[n[0]], n[1]) {
				t.Error(protocol, "unknown", n)
			}
		}
	}
}

func TestFluidCount(t *testing.T) {
	section := &p.ChunkSection{NonAir: 2}
	section.Blocks[0], section.Blocks[1] = mcdata.State("water"), mcdata.State("stone")
	chunk := &p.ChunkData{}
	chunk.Sections[0] = section
	out, err := codec(t, 775).Encode(p.StatePlay, chunk)
	if err != nil {
		t.Fatal(err)
	}
	r := &p.Reader{B: out[0]}
	r.VarInt()
	r.I32()
	r.I32()
	for range r.Count(8) {
		r.VarInt()
		r.Bytes(r.Count(64) * 8)
	}
	r.VarInt()
	if blocks, fluids := r.I16(), r.I16(); blocks != 2 || fluids != 1 || r.Err != nil {
		t.Fatal(blocks, fluids, r.Err)
	}
}
