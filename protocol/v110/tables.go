package v110

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/json"
	"strings"
	"sync"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
)

//go:embed data.json.gz
var raw []byte

// Tables translate the guilan's content to the wire numbers of the releases
// before the flattening: blocks are id<<4|meta, items id and damage. They hold
// everything up to 1.12; the chain of mcdata keeps older versions away from the
// newer numbers. Later content already has lookalikes in them.
type Tables struct {
	State      []uint16   // by guilan state
	Item       [][2]int16 // id, damage by guilan item ID
	ItemBack   map[int32]int32
	Entity     map[int32]int32  // by guilan entity type
	BlockOwner map[int32]string // the block a code is the own form of
	ItemOwner  map[int32]string
}

var data struct {
	Tables
	Packets map[string]struct{ Clientbound, Serverbound map[string]int32 }
}

func init() {
	z, err := gzip.NewReader(bytes.NewReader(raw))
	if err == nil {
		err = json.NewDecoder(z).Decode(&data)
	}
	if err != nil {
		panic(err)
	}
	// The stone_slab of these releases is the guilan's smooth one; the plain
	// one came in 1.14.
	const slab = 44 << 4
	data.ItemOwner[slab] = "smooth_stone_slab"
	data.ItemBack[slab] = mcdata.ItemID("smooth_stone_slab")
	// So are its blocks, which the generator did not match either.
	smooth := mcdata.State("smooth_stone_slab")
	for _, half := range []struct {
		kind string
		code uint16
	}{{"double", 43 << 4}, {"top", slab | 8}, {"bottom", slab}} {
		for _, wet := range []string{"true", "false"} {
			data.State[mcdata.With(mcdata.With(smooth, "type", half.kind), "waterlogged", wet)] = half.code
		}
		data.BlockOwner[int32(half.code)] = "smooth_stone_slab"
	}
	register() // the releases need the packet numbers
}

// IDs are the packet numbers of the tables of a release before the flattening
// ("1.9", "1.9.2", "1.9.4", "1.12", "1.12.1" or "1.12.2"), for the links of
// those releases.
func IDs(release string) map[p.State]PacketIDs {
	t, ok := data.Packets[release]
	if !ok {
		panic("v110: no packet numbers of " + release)
	}
	return map[p.State]PacketIDs{p.StateLogin: LoginIDs, p.StatePlay: {t.Clientbound, t.Serverbound}}
}

// legacyState is Dialect.State before the flattening: id<<4|meta.
func legacyState(c *Codec, s uint16) int32 {
	d := c.rel.d
	v, ok := d.states.Load(c.rel.Protocol)
	if !ok {
		t := make([]uint16, mcdata.States())
		for i := range t {
			t[i] = d.code(c.rel.Protocol, uint16(i))
		}
		v, _ = d.states.LoadOrStore(c.rel.Protocol, t)
	}
	if t := v.([]uint16); int(s) < len(t) {
		return int32(t[s])
	}
	return int32(d.code(c.rel.Protocol, s))
}

func (d *Dialect) code(protocol int32, s uint16) uint16 {
	t := d.Tables
	// Live coral only lasts in water and is shown as it; the dry, dead one must
	// not flood the build.
	if protocol < 393 && mcdata.Property(s, "waterlogged") == "false" {
		if n := mcdata.BlockName(s); strings.Contains(n, "coral") && !strings.HasSuffix(n, "_block") {
			s, _ = mcdata.LookupState("dead_bush")
		}
	}
	table := func(s uint16) uint16 {
		s = mcdata.ShowState(protocol, s)
		if int(s) >= len(t.State) {
			return 0
		}
		v := t.State[s]
		if other, ok := mcdata.StandIn(s); ok && v == 0 {
			v = t.State[other]
		}
		return v
	}
	v := table(mcdata.Legacy(mcdata.ShowState(protocol, s)))
	// The table's lookalike may itself be too new for this version.
	if owner, ok := t.BlockOwner[int32(v)]; ok && mcdata.Show(mcdata.BlockContent, protocol, mcdata.Current(owner)) != mcdata.Current(owner) {
		if o, ok := mcdata.LookupState(owner); ok {
			v = table(o)
		}
	}
	return v
}

// legacyItem is Dialect.Item before the flattening: id and damage.
func legacyItem(c *Codec, id int32) (int32, int16) {
	t, protocol := c.rel.d.Tables, c.rel.Protocol
	show := func(name string) (int32, bool) {
		as := mcdata.Show(mcdata.ItemContent, protocol, name)
		if as == name {
			return 0, false
		}
		return itemIDs()[as], true
	}
	code := func(id int32) [2]int16 {
		if v, ok := show(mcdata.ItemName(id)); ok {
			id = v
		}
		id = mcdata.LegacyItem(id)
		if id <= 0 || int(id) >= len(t.Item) {
			return [2]int16{}
		}
		return t.Item[id]
	}
	v := code(id)
	if owner, ok := t.ItemOwner[int32(v[0])<<4|int32(v[1])]; ok {
		if other, ok := show(mcdata.Current(owner)); ok {
			v = code(other)
		}
	}
	if v[0] == bedItem && protocol < coloredBeds {
		v[1] = 0
	}
	return int32(v[0]), v[1]
}

// Before 1.12 there is a single bed, the red one, with no damage; from then on
// the damage is its color.
const (
	bedItem     = 355
	coloredBeds = 335
)

// itemOwner is the item a wire id and damage are the own form of.
func (c *Codec) itemOwner(id int32, damage int16) string {
	if id == bedItem && damage == 0 && c.rel.Protocol < coloredBeds {
		return "red_bed"
	}
	return mcdata.Current(c.rel.d.Tables.ItemOwner[id<<4|int32(damage)])
}

// itemIDs maps item names to guilan IDs; unknown names give 0, air.
var itemIDs = sync.OnceValue(func() map[string]int32 {
	m := map[string]int32{}
	for id := int32(1); id < mcdata.ExtBase*2; id++ {
		if n := mcdata.ItemName(id); n != "" {
			m[n] = id
		}
	}
	return m
})

// LookupItem is the guilan ID of an item name, 0 (air) if there is none.
func LookupItem(name string) int32 { return itemIDs()[mcdata.Current(name)] }

// blockNames maps an guilan block ID to its name.
var blockNames = sync.OnceValue(func() map[int32]string {
	m := map[int32]string{}
	for s := range mcdata.States() {
		m[mcdata.BlockID(uint16(s))] = mcdata.BlockName(uint16(s))
	}
	return m
})

// State is the wire block state shown for an guilan state.
func (c *Codec) State(s uint16) int32 { return c.rel.d.State(c, s) }

// Item is the wire id and damage of an guilan item ID, 0 if there is none.
func (c *Codec) Item(id int32) (int32, int16) { return c.rel.d.Item(c, id) }

// EntityType is the wire number of the mob shown for an guilan entity type.
func (c *Codec) EntityType(t int32) (int32, bool) {
	return mcdata.ResolveEntity(t, func(t int32) (int32, bool) {
		name := mcdata.EntityName(t)
		if n := mcdata.Show(mcdata.EntityContent, c.rel.Protocol, name); n != name {
			var ok bool
			if t, ok = mcdata.LookupEntity(n); !ok {
				return 0, false
			}
		}
		id, ok := c.rel.d.Tables.Entity[t]
		return id, ok
	})
}
