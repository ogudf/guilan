// Package v498 implements the codec for Java Edition 1.14 - 1.14.4 (protocols
// 477, 480, 485, 490 and 498), the link of the chain after v404: village and
// pillage. Block positions changed their bit order, light left the chunk for a
// packet of its own, chunks got height maps, poses entered the metadata,
// objects are spawned by registry number, windows are numbered and packets were
// renumbered. 1.14.4 added the dig acknowledgement. Tables are built by
// tools/gen116. Import for side effects.
//
// # For the later links
//
// Start from New and override what differs, as described in v404. The chunk
// handler here writes Update Light and then Level Chunk, with the biomes where
// v404 puts them (at the end of the data).
package v498

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/gob"
	"sync"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
	"github.com/ogudf/guilan/protocol/v404"
)

//go:embed data.gob.gz
var raw []byte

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

// tables are the same in every 1.14: the data of 1.14.4.
var tables = sync.OnceValue(func() *version {
	var d struct{ Versions map[string]*version }
	z, err := gzip.NewReader(bytes.NewReader(raw))
	if err == nil {
		err = gob.NewDecoder(z).Decode(&d)
	}
	if err != nil {
		panic(err)
	}
	t := d.Versions["1.14"]
	v404.SpawnEgg(t.Item, t.ItemBack, pigman)
	return t
})

func content(int32) *v404.Content {
	t := tables()
	return &v404.Content{State: t.State, BlockID: t.BlockID, Item: t.Item, ItemBack: t.ItemBack, Tags: t.Tags}
}

// entities are the entity types by guilan type.
func entities() map[int32]int32 {
	m := map[int32]int32{}
	for k, v := range tables().Entity {
		m[k] = v
	}
	// A mob had another name, which the generator did not match.
	m[mcdata.EntityID("zombified_piglin")] = 56
	return m
}

// New returns the dialect of 1.14. The dig acknowledgement follows the protocol
// number of the connection.
func New() *v110.Dialect {
	d := v404.New()
	v404.Use(d, content)

	d.Tables = &v110.Tables{Entity: entities()}
	// Objects are numbered like mobs. Every number is below 128, where the byte
	// the older handler writes and a VarInt are the same.
	d.Objects = map[string]int32{}
	for t, id := range d.Tables.Entity {
		d.Objects[mcdata.EntityName(t)] = id
	}
	// Spawned through their own packets, which the guilan does not have.
	d.Objects["experience_orb"] = d.Objects["experience_bottle"]
	d.Objects["painting"] = d.Objects["item_frame"]

	d.Particles = map[string]int32{}
	for name, id := range tables().Particles {
		d.Particles[name] = id
	}
	for _, name := range []string{"multishot", "piercing", "quick_charge"} {
		d.Enchants[name] = -1 // known, not numbered: NBT has names
	}
	d.LastEffect = 32

	d.WritePosition, d.ReadPosition = writePosition, readPosition
	d.ItemTag = itemTag(d.ItemTag)
	d.BlockEntity = blockEntity(d.BlockEntity)
	metadata(d)
	packets(d)
	return d
}

func init() {
	mcdata.Introduce(477, introduced())
	t := tables()
	ids := map[p.State]v110.PacketIDs{
		p.StateLogin: v110.LoginIDs, p.StatePlay: {Clientbound: t.Clientbound, Serverbound: t.Serverbound},
	}
	var releases []v110.Release
	for _, r := range []struct {
		protocol int32
		name     string
	}{{477, "1.14"}, {480, "1.14.1"}, {485, "1.14.2"}, {490, "1.14.3"}, {498, "1.14.4"}} {
		releases = append(releases, v110.Release{Protocol: r.protocol, Name: r.name, IDs: ids})
	}
	// Only 1.14.4 has the acknowledgement; its number is harmless to the others.
	New().Register(releases...)
}

// pigman is the number of zombie_pigman_spawn_egg.
const pigman = 753
