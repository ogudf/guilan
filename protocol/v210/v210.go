// Package v210 implements the codec for Java Edition 1.10 - 1.10.2 (protocol
// 210), the link of the chain after v110. The packet numbers are those of 1.9.4;
// the pitch of sounds became a float, metadata got "no gravity" and two new
// mobs are variants of older ones. Import for side effects.
package v210

import (
	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
)

// New returns the dialect of 1.10.
func New() *v110.Dialect {
	d := v110.New()
	d.WritePitch = (*p.Writer).F32
	d.Meta.Insert(5)
	d.Meta.NoGravity = 5
	d.Read(p.StatePlay, "resource_pack_receive", func(_ *v110.Codec, r *p.Reader) p.Packet {
		return &p.ResourcePackStatus{Status: r.VarInt()}
	})
	// Types of their own only from 1.11 on.
	d.Variants["stray"] = v110.Variant{As: "skeleton", Offset: 1, Type: v110.MetaVarInt, Value: 2}
	d.Variants["husk"] = v110.Variant{As: "zombie", Offset: 2, Type: v110.MetaVarInt, Value: 6}
	return d
}

// introduced is what 1.10 added, shown to 1.9 as something it has.
var introduced = mcdata.Step{
	Blocks: map[string]string{"magma_block": "netherrack", "nether_wart_block": "red_wool",
		"red_nether_bricks": "nether_bricks", "bone_block": "quartz_pillar",
		// Invisible and not solid, like it.
		"structure_void": "tripwire"},
	Items:     map[string]string{"structure_void": "string"},
	Entities:  map[string]string{"polar_bear": "cow", "husk": "zombie", "stray": "skeleton"},
	Particles: map[string]string{"falling_dust": "block"},
	Sounds:    sounds(),
}

func sounds() map[string]string {
	m := map[string]string{
		"entity.polar_bear.ambient":      "entity.cow.ambient",
		"entity.polar_bear.ambient_baby": "entity.cow.ambient",
		"entity.polar_bear.warning":      "entity.wolf.growl",
		"block.enchantment_table.use":    "entity.experience_orb.pickup",
	}
	for mob, as := range map[string]string{"polar_bear": "cow", "husk": "zombie", "stray": "skeleton",
		"wither_skeleton": "skeleton"} {
		for _, sound := range []string{"ambient", "hurt", "death", "step"} {
			if name := "entity." + mob + "." + sound; m[name] == "" {
				m[name] = "entity." + as + "." + sound
			}
		}
	}
	return m
}

func init() {
	mcdata.Introduce(210, introduced)
	New().Register(v110.Release{Protocol: 210, Name: "1.10", IDs: v110.IDs("1.9.4")})
}
