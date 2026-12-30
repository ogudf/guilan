// Package v757 implements the codec for Java Edition 1.18 - 1.18.2 (protocols
// 757 and 758), the link of the chain after v755. Chunks and light became one
// packet with paletted biomes and typed block entities, Join Game got a
// simulation distance and Client Settings a flag. Blocks and entities are those
// of 1.17; the music disc Otherside, the bundle and world generation sounds and
// the block_marker particle came. Import for side effects.
//
// # For the later links
//
// Call v404.Use again with your numbers (it also replaces the item numbers, so
// add music_disc_otherside to yours) and UseChunks with your biome and block
// entity numbers. The NBT of Join Game, Respawn and the tags differ in 1.18.2
// and follow the protocol number of the connection.
package v757

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/binary"
	"io"
	"maps"
	"strings"
	"sync"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
	"github.com/ogudf/guilan/protocol/v404"
	"github.com/ogudf/guilan/protocol/v755"
)

var (
	//go:embed tags757.bin.gz
	tags757Gz []byte
	//go:embed tags758.bin.gz
	tags758Gz []byte
	//go:embed codec757.nbt.gz
	codec757Gz []byte
	//go:embed codec758.nbt.gz
	codec758Gz []byte
	//go:embed dimension757.nbt.gz
	dimension757Gz []byte
	//go:embed dimension758.nbt.gz
	dimension758Gz []byte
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

type registry struct{ tags, codec, dimension []byte }

var (
	registry757 = registry{gunzip(tags757Gz), gunzip(codec757Gz), gunzip(dimension757Gz)}
	registry758 = registry{gunzip(tags758Gz), gunzip(codec758Gz), gunzip(dimension758Gz)}
)

// The first protocol of 1.18.2.
const release1182 = 758

func registryOf(protocol int32) registry {
	if protocol >= release1182 {
		return registry758
	}
	return registry757
}

// The disc goes right before the 1.17 disc Pigstep, which moved up with all the
// items after it.
const (
	disc   = "music_disc_otherside"
	discID = 1027
)

func content(tags []byte) *v404.Content {
	t := &v404.Content{ItemBack: map[int32]int32{}, Tags: tags, Item: []int32{0}}
	for s := range mcdata.States117() {
		t.State = append(t.State, uint16(s))
		t.BlockID = append(t.BlockID, mcdata.BlockID(uint16(s)))
	}
	for id := int32(1); mcdata.ItemName(id) != ""; id++ {
		wire := id
		if wire >= discID {
			wire++
		}
		t.Item = append(t.Item, wire)
		t.ItemBack[wire] = id
	}
	t.ItemBack[discID] = mcdata.ItemID(disc)
	return t
}

var (
	content757 = sync.OnceValue(func() *v404.Content { return content(registry757.tags) })
	content758 = sync.OnceValue(func() *v404.Content { return content(registry758.tags) })
)

// New returns the dialect of 1.18.
func New() *v110.Dialect {
	d := v755.New()
	v404.Use(d, func(protocol int32) *v404.Content {
		if protocol >= release1182 {
			return content758()
		}
		return content757()
	})
	item := d.Item
	d.Item = func(c *v110.Codec, id int32) (int32, int16) {
		// Also the discs it stands in for.
		if c.Protocol() >= 757 && mcdata.Show(mcdata.ItemContent, c.Protocol(), mcdata.ItemName(id)) == disc {
			return discID, 0
		}
		return item(c, id)
	}
	UseChunks(d, Chunks{Biome: plains, TrustEdges: true, BlockEntities: blockEntities})
	packets(d)
	return d
}

func packets(d *v110.Dialect) {
	const s = p.StatePlay
	v110.On(d, s, func(c *v110.Codec, v *p.JoinGame) ([][]byte, error) {
		reg := registryOf(c.Protocol())
		w := c.Packet("login")
		w.I32(v.EntityID)
		w.Bool(false) // hardcore
		w.Byte(byte(v.GameMode))
		w.I8(-1) // no previous game mode
		w.VarInt(int32(len(v.Worlds)))
		for _, n := range v.Worlds {
			w.String(n)
		}
		w.Bytes(reg.codec)
		w.Bytes(reg.dimension)
		w.String(v.World)
		w.I64(0) // hashed seed
		w.VarInt(v.MaxPlayers)
		w.VarInt(v.ViewDistance)
		w.VarInt(v.ViewDistance) // simulation distance
		w.Bool(false)            // reduced debug info
		w.Bool(true)             // respawn screen
		w.Bool(false)            // debug world
		w.Bool(v.Flat)
		return v110.One(w)
	})
	v110.On(d, s, func(c *v110.Codec, v *p.Respawn) ([][]byte, error) {
		w := c.Packet("respawn")
		w.Bytes(registryOf(c.Protocol()).dimension)
		w.String(v.World)
		w.I64(0) // hashed seed
		w.Byte(byte(v.GameMode))
		w.Byte(byte(v.Previous))
		w.Bool(false) // debug world
		w.Bool(v.Flat)
		w.Bool(v.KeepMeta)
		return v110.One(w)
	})

	// Barrier and light became one particle showing a block.
	particles := v110.EncoderOf[p.Particles](d, s)
	v110.On(d, s, func(c *v110.Codec, v *p.Particles) ([][]byte, error) {
		name := trim(v.Name)
		if name != "barrier" && name != "light" {
			return particles(c, v)
		}
		n := *v
		n.Name, n.Block = "block", mcdata.State(name)
		out, err := particles(c, &n)
		for _, b := range out {
			// The ID is an int after the one byte of the packet number.
			binary.BigEndian.PutUint32(b[1:5], blockMarker)
		}
		return out, err
	})

	// Client Settings appended "allow server listings".
	settings := d.Decoder(s, "settings")
	d.Read(s, "settings", func(c *v110.Codec, r *p.Reader) p.Packet {
		pk := settings(c, r)
		r.Bool()
		return pk
	})

	// Particles were renumbered: barrier and light left, block_marker came
	// after block, which moved to 2.
	ids := maps.Clone(d.Particles)
	delete(ids, "barrier")
	delete(ids, "light")
	for name, id := range ids {
		switch {
		case name == "block":
			ids[name] = 2
		case id >= 5:
			ids[name] = id - 1
		}
	}
	d.Particles = ids
}

const blockMarker = 3

func trim(name string) string { return strings.TrimPrefix(name, "minecraft:") }

// simulationDistance is the number of the packet 1.18 inserted; the ones from
// it on moved up by one.
const simulationDistance = 0x57

func ids() map[p.State]v110.PacketIDs {
	parent, _ := p.NewCodec(756)
	out := maps.Clone(parent.(*v110.Codec).Release().IDs)
	play := out[p.StatePlay]
	play.Clientbound = maps.Clone(play.Clientbound)
	for name, id := range play.Clientbound {
		if id >= simulationDistance {
			play.Clientbound[name] = id + 1
		}
	}
	play.Clientbound["simulation_distance"] = simulationDistance
	out[p.StatePlay] = play
	return out
}

func init() {
	mcdata.Introduce(757, introduced())
	New().Register(v110.Release{Protocol: 757, Name: "1.18.1", IDs: ids()},
		v110.Release{Protocol: release1182, Name: "1.18.2", IDs: ids()})
}
