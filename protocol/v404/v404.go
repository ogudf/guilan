// Package v404 implements the codec for Java Edition 1.13 - 1.13.2 (protocols
// 393, 401 and 404), the link of the chain after v340: the flattening. Blocks
// became states and items lost their damage, packets were renumbered, metadata
// types, chunk sections, teams, objectives, particles and tab completion
// changed, and tags and a command tree came. 1.13.2 also changed the item slot.
// Tables are built by tools/gen116. Import for side effects.
//
// # For the later links
//
// Start from New and override what differs:
//
//   - content: call Use again with the numbers of the release (block states,
//     block and item registries, tags); replace d.Tables (entity types, never
//     modify it in place), d.Particles and d.Objects, and add to d.Enchants the
//     enchantments the version knows;
//   - formats: d.WritePosition and d.ReadPosition, d.WriteSlot and d.ReadSlot,
//     d.Section, d.Biomes, d.BlockEntity, d.Meta and d.MetaTypes, as in v110.
//     d.ItemTag is the NBT since the flattening;
//   - d.SoundName is the guilan's own name: rename by wrapping it.
package v404

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/gob"
	"maps"
	"slices"
	"sync"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
	"github.com/ogudf/guilan/protocol/v340"
)

//go:embed data.gob.gz
var raw []byte

// Content are the numbers of one release since the flattening, by guilan
// (1.17) block state and item ID. The tables may have lookalikes for content
// newer than the release; what the chain of mcdata declares comes first.
type Content struct {
	State    []uint16        // block state by guilan state
	BlockID  []int32         // block registry ID by guilan state
	Item     []int32         // item by guilan item ID
	ItemBack map[int32]int32 // guilan item by the wire item that is its own form
	Tags     []byte          // body of the Tags packet
}

// version mirrors gen116.Version; see tools/gen116.
type version struct {
	State                    []uint16
	BlockID                  []int32
	Item                     []int32
	ItemBack, Entity         map[int32]int32
	Particles                map[string]int32
	Clientbound, Serverbound map[string]int32
	Tags                     []byte
}

// The data has one layout for 1.13 and another for 1.13.1 and 1.13.2.
var versions = sync.OnceValue(func() map[string]*version {
	var d struct{ Versions map[string]*version }
	z, err := gzip.NewReader(bytes.NewReader(raw))
	if err == nil {
		err = gob.NewDecoder(z).Decode(&d)
	}
	if err != nil {
		panic(err)
	}
	return d.Versions
})

func tables(protocol int32) *version {
	if protocol == 393 {
		return versions()["1.13"]
	}
	return versions()["1.13.2"]
}

func content(protocol int32) *Content {
	t := tables(protocol)
	// The stone_slab of these releases is the guilan's smooth one.
	back := maps.Clone(t.ItemBack)
	smooth := mcdata.ItemID("smooth_stone_slab")
	back[t.Item[smooth]] = smooth
	// Dyes 1.14 renamed, which the generator only matched one way.
	for _, name := range []string{"red_dye", "green_dye", "yellow_dye"} {
		if id := mcdata.ItemID(name); back[t.Item[id]] == 0 {
			back[t.Item[id]] = id
		}
	}
	items := slices.Clone(t.Item)
	if protocol == 393 {
		SpawnEgg(items, back, pigman113)
	} else {
		SpawnEgg(items, back, pigman1132)
	}
	return &Content{State: t.State, BlockID: t.BlockID, Item: items, ItemBack: back, Tags: t.Tags}
}

// SpawnEgg gives the guilan's zombified piglin egg the number a release has it
// under, as the zombie pigman one. 1.16 renamed it.
func SpawnEgg(items []int32, back map[int32]int32, wire int32) {
	egg := mcdata.ItemID("zombified_piglin_spawn_egg")
	items[egg], back[wire] = wire, egg
}

// entities are the mob types, the same in every 1.13.
func entities() map[int32]int32 {
	m := map[int32]int32{}
	for k, v := range versions()["1.13.2"].Entity {
		m[k] = v
	}
	// Two mobs had other names, which the generator did not match.
	m[mcdata.EntityID("zombified_piglin")] = 53
	m[mcdata.EntityID("iron_golem")] = 80
	return m
}

// New returns the dialect of 1.13. The content and the slot format follow the
// protocol number of the connection.
func New() *v110.Dialect {
	d := v340.New()
	d.Tables = &v110.Tables{Entity: entities()}
	d.Particles = map[string]int32{}
	for name, id := range versions()["1.13.2"].Particles {
		d.Particles[name] = id
	}
	d.Objects["trident"] = 94
	for _, name := range []string{"loyalty", "impaling", "riptide", "channeling"} {
		d.Enchants[name] = -1 // known, not numbered: NBT has names
	}
	d.LastEffect = 30
	d.BlockData = func(state int32) int32 { return state }
	d.SoundName = func(name string) string { return name }
	d.Section, d.Biomes, d.BlockEntity = section, biomes, blockEntity
	d.MetaTypes = v110.MetaTypes{Byte: 0, VarInt: 1, Float: 2, Name: 5, Slot: 6, Bool: 7}
	d.WriteMetaName = func(c *v110.Codec, w *p.Writer, name *p.Text) {
		w.Bool(name != nil)
		if name != nil {
			w.String(d.Text(*name))
		}
	}
	d.ItemTag = itemTag(d.ItemTag)
	packets(d)
	Use(d, content)
	return d
}

func init() {
	mcdata.Introduce(393, introduced())
	var releases []v110.Release
	for _, r := range []struct {
		protocol int32
		name     string
	}{{393, "1.13"}, {401, "1.13.1"}, {404, "1.13.2"}} {
		t := tables(r.protocol)
		releases = append(releases, v110.Release{Protocol: r.protocol, Name: r.name, IDs: map[p.State]v110.PacketIDs{
			p.StateLogin: v110.LoginIDs, p.StatePlay: {Clientbound: t.Clientbound, Serverbound: t.Serverbound},
		}})
	}
	New().Register(releases...)
}

// The numbers of zombie_pigman_spawn_egg.
const pigman113, pigman1132 = 683, 688
