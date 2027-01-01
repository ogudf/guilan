// Package a23 implements the codec of 23w13a_or_b, the April Fools snapshot of
// 2023 ("The Vote Update"), whose client sends 1073741953 in the handshake. The
// wire format is that of 1.19.4, which it counts as, except that network NBT
// already lost its root name (as in 1.20.2). Much of its content is what 1.19.4
// still hid behind the 1.20 datapack. Nothing of the snapshot's own is
// supported: no vote or rule packet is sent, which leaves the client with the
// default rules. Tables are built by tools/genapril/a23. Import for side
// effects.
package a23

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/gob"
	"strings"
	"sync"

	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
	"github.com/ogudf/guilan/protocol/v757"
	"github.com/ogudf/guilan/protocol/v759"
)

const (
	base   = 762        // 1.19.4
	number = 1073741953 // of the handshake
	name   = "23w13a_or_b"

	// fullThirst is the thirst of the joke, added to Update Health; 10 is full.
	fullThirst = 10
	// livingData is where the two fields every living entity gained are.
	livingData = 15
)

// tables is v759.Tables plus what differs in the block entities.
type tables struct {
	States                   []uint16
	StateCount               int
	Items, Entities, Effects map[int32]int32
	Blocks                   map[int32]int32
	Particles                map[string]int32
	Codec, Tags              []byte
	Plains, Generic          int32
	OneSmithingMenu          bool
	BlockEntities            map[string]int32
}

//go:embed data.gob.gz
var raw []byte

var load = sync.OnceValue(func() *tables {
	t := &tables{}
	z, err := gzip.NewReader(bytes.NewReader(raw))
	if err == nil {
		err = gob.NewDecoder(z).Decode(t)
	}
	if err != nil {
		panic(err)
	}
	return t
})

// New returns the dialect of 23w13a_or_b.
func New() *v110.Dialect {
	t := load()
	d := v759.With(&v759.Tables{States: t.States, StateCount: t.StateCount, Items: t.Items, Entities: t.Entities,
		Effects: t.Effects, Blocks: t.Blocks, Particles: t.Particles, Codec: t.Codec, Tags: t.Tags,
		Plains: t.Plains, Generic: t.Generic, OneSmithingMenu: t.OneSmithingMenu})

	entities := v757.BlockEntities()
	entities["hanging_sign"] = 0
	for n := range entities {
		entities[n] = t.BlockEntities[n]
	}
	v757.UseChunks(d, v757.Chunks{Biome: t.Plains, TrustEdges: true, NetworkNBT: true, BlockEntities: entities})

	slots(d)
	nbtPackets(d)

	d.Meta.Insert(livingData)
	d.Meta.Insert(livingData)

	// Update Health ends with the thirst and Set Entity Motion with whether
	// the motion is that of the moon.
	appendByte[p.UpdateHealth](d, fullThirst)
	appendByte[p.EntityVelocity](d, 0)

	sound := d.SoundName
	d.SoundName = func(s string) string {
		s = sound(s)
		switch strings.TrimPrefix(s, "minecraft:") {
		case "item.brush.brushing":
			return "item.brush.brushing.generic"
		case "item.brush.brush_sand_completed":
			return "item.brush.brushing.sand.complete"
		}
		return s
	}
	return d
}

// appendByte adds a last byte (also a one byte VarInt) to the packet of *T.
func appendByte[T any](d *v110.Dialect, b byte) {
	parent := v110.EncoderOf[T](d, p.StatePlay)
	v110.On(d, p.StatePlay, func(c *v110.Codec, v *T) ([][]byte, error) {
		out, err := parent(c, any(v).(p.Packet))
		if err == nil && len(out) > 0 {
			out[0] = append(out[0], b)
		}
		return out, err
	})
}

func init() {
	New().Register(v110.Release{Protocol: base, Name: name, Snapshot: number,
		IDs: map[p.State]v110.PacketIDs{p.StateLogin: v110.LoginIDs, p.StatePlay: v759.PlayIDs()}})
}
