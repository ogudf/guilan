// Package v755 implements the codec for Java Edition 1.17 and 1.17.1 (protocols
// 755 and 756), the link of the chain after v754: caves and cliffs. Title,
// combat and ping became packets of their own, masks became bit sets, chunks
// lost the full chunk flag, window clicks list the changed slots, entities got
// a frozen ticks metadata field and copper, deepslate, amethyst, candles and
// the axolotl came. 1.17.1 numbers the state of a window and destroys several
// entities at once again. Import for side effects.
//
// # For the later links
//
// The guilan's numbers of blocks, items and entity types are the ones of 1.17:
// this is the only link whose tables are the identity. Call v404.Use again with
// your own. The formats that changed in 1.17.1 follow the protocol number of the
// connection.
package v755

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"io"
	"sync"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
	"github.com/ogudf/guilan/protocol/v404"
	"github.com/ogudf/guilan/protocol/v754"
)

var (
	//go:embed tags.bin.gz
	tagsGz []byte
	//go:embed codec.nbt.gz
	codecGz []byte
	//go:embed dimension.nbt.gz
	dimensionGz []byte
)

func gunzip(b []byte) []byte {
	z, err := gzip.NewReader(bytes.NewReader(b))
	if err == nil {
		b, err = io.ReadAll(z)
	}
	if err != nil {
		panic(err)
	}
	return b
}

var tags, dimensionCodec, dimension = gunzip(tagsGz), gunzip(codecGz), gunzip(dimensionGz)

// The first protocol of 1.17.1.
const stateIDs = 756

// content is the guilan's own numbering.
var content = sync.OnceValue(func() *v404.Content {
	t := &v404.Content{ItemBack: map[int32]int32{}, Tags: tags, Item: []int32{0}}
	for s := range mcdata.States117() {
		t.State = append(t.State, uint16(s))
		t.BlockID = append(t.BlockID, mcdata.BlockID(uint16(s)))
	}
	for id := int32(1); mcdata.ItemName(id) != ""; id++ {
		t.Item = append(t.Item, id)
		t.ItemBack[id] = id
	}
	return t
})

// New returns the dialect of 1.17.
func New() *v110.Dialect {
	d := v754.New()
	v404.Use(d, func(int32) *v404.Content { return content() })

	types := map[int32]int32{}
	for id := int32(0); id < mcdata.ExtBase; id++ {
		if mcdata.EntityName(id) != "" {
			types[id] = id
		}
	}
	d.Tables = &v110.Tables{Entity: types}
	// Objects are numbered like mobs, and every number is below 128.
	d.Objects = map[string]int32{}
	for t := range types {
		d.Objects[mcdata.EntityName(t)] = t
	}
	// Spawned through their own packets, which the guilan does not have.
	d.Objects["experience_orb"] = d.Objects["experience_bottle"]
	d.Objects["painting"] = d.Objects["item_frame"]

	d.Particles = map[string]int32{}
	for _, name := range mcdata.ParticleNames() {
		d.Particles[name], _ = mcdata.ParticleID(name)
	}
	old := d.SoundName
	d.SoundName = func(name string) string { return rename(old(name)) }
	d.Meta.Insert(7) // frozen ticks
	d.Section = section
	v110.On(d, p.StatePlay, updateLight)
	packets(d)
	return d
}

// rename gives the sound 1.17 calls otherwise its name.
func rename(name string) string {
	if name == "item.sweet_berries.pick_from_bush" {
		return "block.sweet_berry_bush.pick_berries"
	}
	return name
}

func numbers(names []string) map[string]int32 {
	m := make(map[string]int32, len(names))
	for id, name := range names {
		m[name] = int32(id)
	}
	return m
}

func init() {
	mcdata.Introduce(755, introduced())
	ids := func() map[p.State]v110.PacketIDs {
		return map[p.State]v110.PacketIDs{
			p.StateLogin: v110.LoginIDs,
			p.StatePlay:  {Clientbound: numbers(clientbound), Serverbound: numbers(serverbound)},
		}
	}
	later := ids()
	c := later[p.StatePlay].Clientbound
	c["entity_destroy"] = c["destroy_entity"]
	New().Register(v110.Release{Protocol: 755, Name: "1.17", IDs: ids()},
		v110.Release{Protocol: stateIDs, Name: "1.17.1", IDs: later})
}
