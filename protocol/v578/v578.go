// Package v578 implements the codec for Java Edition 1.15 - 1.15.2 (protocols
// 573, 575 and 578), the link of the chain after v498: bees and honey, the
// biomes of a chunk out of its data, the hashed seed, particle positions as
// doubles, spawn packets without metadata and a new living metadata index.
// Tables are built by tools/gen116. Import for side effects.
package v578

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/binary"
	"encoding/gob"
	"maps"
	"math"
	"sync"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
	"github.com/ogudf/guilan/protocol/v404"
	"github.com/ogudf/guilan/protocol/v498"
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

// The three releases share one layout.
var tables = sync.OnceValue(func() *version {
	var d struct{ Versions map[string]*version }
	z, err := gzip.NewReader(bytes.NewReader(raw))
	if err == nil {
		err = gob.NewDecoder(z).Decode(&d)
	}
	if err != nil {
		panic(err)
	}
	t := d.Versions["1.15"]
	// A mob had another name, which the generator did not match.
	t.Entity[mcdata.EntityID("zombified_piglin")] = 57
	v404.SpawnEgg(t.Item, t.ItemBack, pigman)
	return t
})

// New returns the dialect of 1.15.
func New() *v110.Dialect {
	d := v498.New()
	t := tables()
	v404.Use(d, func(int32) *v404.Content {
		return &v404.Content{State: t.State, BlockID: t.BlockID, Item: t.Item, ItemBack: t.ItemBack, Tags: t.Tags}
	})
	d.Tables = &v110.Tables{Entity: maps.Clone(t.Entity)}
	// Objects are numbered like mobs, and every number is below 128.
	d.Objects = map[string]int32{}
	for t, id := range d.Tables.Entity {
		d.Objects[mcdata.EntityName(t)] = id
	}
	// Spawned through their own packets, which the guilan does not have.
	d.Objects["experience_orb"] = d.Objects["experience_bottle"]
	d.Objects["painting"] = d.Objects["item_frame"]
	d.Particles = maps.Clone(t.Particles)
	d.Meta.Insert(12) // bee stingers in a living entity
	packets(d)
	return d
}

// rewrite changes each packet the parent writes for *T.
func rewrite[T any](d *v110.Dialect, f func(v *T, b []byte) []byte) {
	const s = p.StatePlay
	parent := v110.EncoderOf[T](d, s)
	v110.On(d, s, func(c *v110.Codec, v *T) ([][]byte, error) {
		out, err := parent(c, any(v).(p.Packet))
		for i := range out {
			out[i] = f(v, out[i])
		}
		return out, err
	})
}

// packets sets the packets whose layout changed. All packet IDs are one byte.
func packets(d *v110.Dialect) {
	const s = p.StatePlay
	v110.On(d, s, func(c *v110.Codec, v *p.JoinGame) ([][]byte, error) {
		w := c.Packet("login")
		w.I32(v.EntityID)
		w.Byte(byte(v.GameMode))
		w.I32(0) // overworld
		w.I64(0) // hashed seed
		w.Byte(byte(max(0, min(v.MaxPlayers, 255))))
		level := "default"
		if v.Flat {
			level = "flat"
		}
		w.String(level)
		w.VarInt(v.ViewDistance)
		w.Bool(false) // reduced debug info
		w.Bool(true)  // respawn screen
		return v110.One(w)
	})
	// The biomes left the data for a place after the height maps, one per cube
	// of four blocks instead of one per column.
	d.Biomes = func(*v110.Codec, *p.Writer) {}
	chunk := v110.EncoderOf[p.ChunkData](d, s)
	v110.On(d, s, func(c *v110.Codec, v *p.ChunkData) ([][]byte, error) {
		out, err := chunk(c, v)
		if err != nil || len(out) == 0 {
			return out, err
		}
		last := len(out) - 1 // after Update Light
		r := &p.Reader{B: out[last]}
		r.VarInt()
		r.I32()
		r.I32()
		r.Bool()
		r.VarInt()
		r.NBT()
		at := len(out[last]) - len(r.B)
		w := &p.Writer{B: append([]byte(nil), out[last][:at]...)}
		for range 1024 {
			w.I32(1) // plains
		}
		w.Bytes(out[last][at:])
		out[last] = w.B
		return out, r.Err
	})
	// The hashed seed follows the dimension.
	rewrite(d, func(_ *p.Respawn, b []byte) []byte {
		return append(b[:5:5], append(make([]byte, 8), b[5:]...)...)
	})
	// Spawn packets lost their metadata, here only the end mark.
	rewrite(d, func(_ *p.SpawnPlayer, b []byte) []byte { return b[:len(b)-1] })
	rewrite(d, func(_ *p.SpawnLiving, b []byte) []byte { return b[:len(b)-1] })
	// The position of particles became three doubles.
	rewrite(d, func(_ *p.Particles, b []byte) []byte {
		w := &p.Writer{}
		w.Bytes(b[:6]) // packet ID, particle, long distance
		for i := range 3 {
			w.F64(float64(math.Float32frombits(binary.BigEndian.Uint32(b[6+4*i:]))))
		}
		w.Bytes(b[18:])
		return w.B
	})
	parent := v110.EncoderOf[p.GameState](d, s)
	v110.On(d, s, func(c *v110.Codec, v *p.GameState) ([][]byte, error) {
		if v.Reason != p.GameImmediateSpawn {
			return parent(c, v)
		}
		w := c.Packet("game_state_change")
		w.Byte(v.Reason)
		w.F32(v.Value)
		return v110.One(w)
	})
}

func init() {
	mcdata.Introduce(573, introduced())
	t := tables()
	var releases []v110.Release
	for _, r := range []struct {
		protocol int32
		name     string
	}{{573, "1.15"}, {575, "1.15.1"}, {578, "1.15.2"}} {
		releases = append(releases, v110.Release{Protocol: r.protocol, Name: r.name, IDs: map[p.State]v110.PacketIDs{
			p.StateLogin: v110.LoginIDs, p.StatePlay: {Clientbound: t.Clientbound, Serverbound: t.Serverbound},
		}})
	}
	New().Register(releases...)
}

// pigman is the number of zombie_pigman_spawn_egg.
const pigman = 754
