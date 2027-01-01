// Package v759 implements the codec for Java Edition 1.19 - 1.19.4 (protocols
// 759 to 762), the link of the chain after v757. Chat became signed (the
// signatures are read and dropped, and all chat is unsigned), block actions got
// sequence numbers, every entity is spawned by one packet, and 1.19.3 and
// 1.19.4 changed the player list, sounds and damage. Import for side effects.
//
// # For the later links
//
// New is the dialect of 1.19.4. Its formats that changed between patches are
// fixed when it is built, not read from the protocol number. Call v404.Use
// again with your numbers, v757.UseChunks with your biome and block entities,
// and set d.Tables.Entity, d.Particles and d.MetaTypes.
package v759

import (
	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
	"github.com/ogudf/guilan/protocol/v404"
	"github.com/ogudf/guilan/protocol/v757"
)

// The protocols with formats of their own.
const (
	release119  = 759
	release1192 = 760
	release1193 = 761
	release1194 = 762
)

var names = map[int32]string{release119: "1.19", release1192: "1.19.2", release1193: "1.19.3", release1194: "1.19.4"}

// New returns the dialect of 1.19.4.
func New() *v110.Dialect { return build(release1194) }

func build(version int32) *v110.Dialect { return assemble(load()[version], version) }

func assemble(t *tables, version int32) *v110.Dialect {
	d := v757.New()
	content := t.content()
	v404.Use(d, func(int32) *v404.Content { return content })

	entities := v757.BlockEntities()
	if version >= release1193 {
		for name, id := range entities {
			if id >= 8 {
				entities[name] = id + 1
			}
		}
		entities["hanging_sign"] = 8
	}
	v757.UseChunks(d, v757.Chunks{Biome: t.Plains, TrustEdges: true, BlockEntities: entities})

	d.Tables = &v110.Tables{Entity: t.Entities}
	d.Particles = t.Particles
	// The serializers long (1.19.3) and block state (1.19.4) moved the others.
	switch {
	case version >= release1194:
		d.MetaTypes = v110.MetaTypes{Byte: 0, VarInt: 1, Float: 3, Name: 6, Slot: 7, Bool: 8, Pose: 20}
	case version == release1193:
		d.MetaTypes = v110.MetaTypes{Byte: 0, VarInt: 1, Float: 3, Name: 6, Slot: 7, Bool: 8, Pose: 19}
	}
	slots(d)
	login(d)
	packets(d, t, version)
	serverbound(d)
	acknowledge(d)
	return d
}

func init() {
	for protocol, s := range introduced() {
		mcdata.Introduce(protocol, s)
	}
	for version, name := range names {
		t := load()[version]
		play := v110.PacketIDs{Clientbound: t.ClientID, Serverbound: map[string]int32{}}
		for id, n := range t.ServerName {
			play.Serverbound[n] = id
		}
		build(version).Register(v110.Release{Protocol: version, Name: name,
			IDs: map[p.State]v110.PacketIDs{p.StateLogin: v110.LoginIDs, p.StatePlay: play}})
	}
}
