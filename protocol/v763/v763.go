// Package v763 implements the codec for Java Edition 1.20 - 1.20.6 (protocols
// 763 to 766), the link of the chain after v759. 1.20.2 added the
// configuration phase and nameless network NBT, 1.20.3 turned chat components
// into NBT and 1.20.5 replaced item NBT by components. Tables are built by
// tools/gen120. Import for side effects.
//
// # For the later links
//
// New is the dialect of 1.20.6, its formats fixed when it is built. Override
// what differs, call v404.Use again with your content (it replaces the slot
// formats: set d.ReadSlot and d.WriteSlot afterwards), then v757.UseChunks
// with NoTrustEdges and NetworkNBT. The notes are in DOC/cadeia/notas/1.20.md.
package v763

import (
	"maps"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
	"github.com/ogudf/guilan/protocol/v404"
	"github.com/ogudf/guilan/protocol/v757"
	"github.com/ogudf/guilan/protocol/v759"
	"github.com/ogudf/guilan/protocol/v763/table"
)

// The protocols with formats of their own.
const (
	release120  = 763
	release1202 = 764 // configuration phase, network NBT
	release1203 = 765 // NBT components
	release1205 = 766 // item components
	release261  = 775 // fluid counts, item templates (With)
	release263  = 777
	release264  = 778 // light masks as bytes (With)
)

var names = map[int32]string{release120: "1.20.1", release1202: "1.20.2", release1203: "1.20.4", release1205: "1.20.6"}

// New returns the dialect of 1.20.6.
func New() *v110.Dialect { return build(release1205) }

// With is New with the tables of a later release, for the next link: the
// layouts of the items, components, spawn info, player chat, attributes and
// particles follow format (767-774), and textNBT writes chat components. The
// packets format does not cover are those of 1.20.6, for the caller to
// override.
func With(t *table.Table, format int32, textNBT func(p.Text) p.Compound) *v110.Dialect {
	return assemble(release1205, format, t, textNBT)
}

func build(version int32) *v110.Dialect { return assemble(version, version, load()[version], TextNBT) }

func assemble(version, format int32, t *table.Table, textNBT func(p.Text) p.Compound) *v110.Dialect {
	d := v759.New()
	content := contentOf(t)
	v404.Use(d, func(int32) *v404.Content { return content })
	v757.UseChunks(d, v757.Chunks{Biome: t.Plains, NoTrustEdges: true, NetworkNBT: version >= release1202,
		Compact:       format >= release1215,
		BlockEntities: t.BlockEntities, DirectBits: t.DirectBits,
		FluidCounts: format >= release261, ByteMasks: format >= release263})

	d.Tables = &v110.Tables{Entity: t.Entities}
	d.Particles = t.Particles
	d.Enchants = maps.Clone(d.Enchants)
	for name := range t.Enchants {
		d.Enchants[name] = -1 // known, not numbered
	}
	if _, renamed := t.Enchants["sweeping_edge"]; renamed {
		d.Enchants["sweeping"] = -1
	}

	g := &release{version: version, format: format, nbt: textNBT, t: t, content: content}
	d.ConfigPhase = version >= release1202
	g.slots(d)
	g.login(d)
	if d.ConfigPhase {
		g.config(d)
	}
	g.packets(d)
	g.texts(d)
	g.serverbound(d)
	return d
}

// release is what the handlers of one protocol share.
type release struct {
	version int32
	format  int32 // version, or the later release of With
	nbt     func(p.Text) p.Compound
	t       *tableData
	content *v404.Content
}

func contentOf(t *tableData) *v404.Content {
	c := &v404.Content{ItemBack: map[int32]int32{}, Tags: t.Tags, State: t.States}
	for s := range t.States {
		c.BlockID = append(c.BlockID, t.Blocks[mcdata.BlockID(uint16(s))])
	}
	last := int32(0)
	for id := range t.Items {
		last = max(last, id)
	}
	c.Item = make([]int32, last+1)
	for id, wire := range t.Items {
		c.Item[id] = wire
		// A stand-in is not the own form of the wire item.
		if _, taken := c.ItemBack[wire]; wire != 0 && (!taken || id < mcdata.ExtBase) {
			c.ItemBack[wire] = id
		}
	}
	return c
}

func init() {
	for protocol, s := range introduced() {
		mcdata.Introduce(protocol, s)
	}
	for version, name := range names {
		t := load()[version]
		ids := map[p.State]v110.PacketIDs{p.StateLogin: v110.PacketIDs(t.Login), p.StatePlay: v110.PacketIDs(t.Play)}
		if version >= release1202 {
			ids[p.StateConfig] = v110.PacketIDs(t.Config)
		}
		build(version).Register(v110.Release{Protocol: version, Name: name, IDs: ids})
	}
}
