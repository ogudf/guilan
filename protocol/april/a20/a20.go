// Package a20 implements the codec for the April Fools snapshot 20w14infinite
// (2020, handshake 709). Its packets are still those of 1.15.2, with the binary
// login UUID of 1.16; its content is most of the Nether update. The engine sees
// it as 1.16.1, and what it lacks of it (blackstone, chains, zoglins...) is
// shown as a lookalike. Nothing the joke added is supported. Tables are built
// by tools/genapril/a20. Import for side effects.
package a20

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/gob"
	"maps"
	"strings"
	"sync"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
	"github.com/ogudf/guilan/protocol/v404"
	"github.com/ogudf/guilan/protocol/v578"
	_ "github.com/ogudf/guilan/protocol/v754" // the content of 1.16
)

const (
	// handshake is the number the client sends.
	handshake = 709
	// protocol is the release the snapshot counts as.
	protocol = 736
	// previous is the release whose fallback stands for what it lacks.
	previous = 578
)

//go:embed data.gob.gz
var raw []byte

// data mirrors the Data type of tools/genapril/a20.
type data struct {
	State    []uint16
	BlockID  []int32
	Item     []int32
	ItemBack map[int32]int32
	Entity   map[int32]int32
	Particle map[string]int32
	Sounds   map[string]bool
	Tags     []byte
}

var tables = sync.OnceValue(func() *data {
	d := &data{}
	z, err := gzip.NewReader(bytes.NewReader(raw))
	if err == nil {
		err = gob.NewDecoder(z).Decode(d)
	}
	if err != nil {
		panic(err)
	}
	return d
})

// New returns the dialect of 20w14infinite.
func New() *v110.Dialect {
	d := v578.New()
	t := tables()
	v404.Use(d, func(int32) *v404.Content {
		return &v404.Content{State: t.State, BlockID: t.BlockID, Item: t.Item, ItemBack: t.ItemBack, Tags: t.Tags}
	})
	// Objects are numbered like mobs.
	d.Tables = &v110.Tables{Entity: maps.Clone(t.Entity)}
	d.Objects = map[string]int32{}
	for kind, id := range d.Tables.Entity {
		// A kind shown as another one keeps its own name.
		d.Objects[mcdata.EntityName(kind)] = id
	}
	// Spawned through their own packets, which the guilan does not have.
	d.Objects["experience_orb"] = d.Objects["experience_bottle"]
	d.Objects["painting"] = d.Objects["item_frame"]
	d.Particles = maps.Clone(t.Particle)
	d.Enchants["soul_speed"] = -1 // known, not numbered: NBT has names
	parent := d.SoundName
	d.SoundName = func(name string) string { return sound(parent(name)) }
	packets(d)
	return d
}

// sound is the name the snapshot has for a sound of 1.16.
func sound(name string) string {
	if name == "music.nether" {
		name = "music.nether.nether_wastes"
	}
	if rest, ok := strings.CutPrefix(name, "entity.zombie_pigman."); ok {
		name = "entity.zombified_piglin." + rest
	}
	if !tables().Sounds[name] {
		if as := mcdata.Show(mcdata.SoundContent, previous, name); as != "" {
			return as
		}
	}
	return name
}

// packets sets what differs from 1.15.2.
func packets(d *v110.Dialect) {
	v110.On(d, p.StateLogin, func(c *v110.Codec, v *p.LoginSuccess) ([][]byte, error) {
		w := c.PacketIn(p.StateLogin, "success")
		w.UUID(v.UUID)
		w.String(v.Name)
		return v110.One(w)
	})
	// The menus are those of 1.16, numbered like the guilan's.
	v110.On(d, p.StatePlay, func(c *v110.Codec, v *p.OpenWindow) ([][]byte, error) {
		w := c.Packet("open_window")
		w.VarInt(int32(v.WindowID))
		w.VarInt(int32(v.Type))
		w.String(d.Text(v.Title))
		return v110.One(w)
	})
}

// ids are the play packet numbers: those of 1.15.2, except that Spawn Position
// was renamed and so registered earlier.
func ids() v110.PacketIDs {
	c, ok := p.NewCodec(previous)
	if !ok {
		panic("a20: no 1.15.2")
	}
	play := c.(*v110.Codec).Release().IDs[p.StatePlay]
	const at = 0x43
	old := play.Clientbound["spawn_position"]
	out := maps.Clone(play.Clientbound)
	for name, id := range play.Clientbound {
		if id >= at && id < old {
			out[name] = id + 1
		}
	}
	out["spawn_position"] = at
	return v110.PacketIDs{Clientbound: out, Serverbound: play.Serverbound}
}

func init() {
	New().Register(v110.Release{Protocol: protocol, Snapshot: handshake, Name: "20w14infinite",
		IDs: map[p.State]v110.PacketIDs{p.StateLogin: v110.LoginIDs, p.StatePlay: ids()}})
}
