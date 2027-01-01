// Package a22 implements the codec of 22w13oneBlockAtATime, the April Fools
// snapshot of 2022, on top of 1.18.2: a dialect of v757 with the numbers the
// snapshot moved. Nothing the snapshot added is supported. Import for side
// effects.
package a22

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/gob"
	"maps"
	"sync"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
	"github.com/ogudf/guilan/protocol/v404"
	"github.com/ogudf/guilan/protocol/v757"
)

const (
	// Number is what the client sends in the handshake.
	Number = 1073741901
	// base is the release the snapshot counts as.
	base = 758
	name = "22w13oneBlockAtATime"
	disc = "music_disc_otherside"
)

// tables turn the numbers of 1.18.2 into those of the snapshot; see
// tools/genapril/a22.
type tables struct {
	State                 []uint16
	Block, Item, Particle []int32
	Tags                  []byte
}

//go:embed data.gob.gz
var raw []byte

var data = sync.OnceValue(func() *tables {
	var t tables
	z, err := gzip.NewReader(bytes.NewReader(raw))
	if err == nil {
		err = gob.NewDecoder(z).Decode(&t)
	}
	if err != nil {
		panic(err)
	}
	return &t
})

var content = sync.OnceValue(func() *v404.Content {
	t, old := data(), v757.Content1182()
	c := &v404.Content{ItemBack: map[int32]int32{}, Tags: t.Tags}
	for _, s := range old.State {
		c.State = append(c.State, t.State[s])
	}
	for _, b := range old.BlockID {
		c.BlockID = append(c.BlockID, t.Block[b])
	}
	for _, i := range old.Item {
		c.Item = append(c.Item, t.Item[i])
	}
	for wire, id := range old.ItemBack {
		c.ItemBack[t.Item[wire]] = id
	}
	return c
})

// New returns the dialect of the snapshot.
func New() *v110.Dialect {
	d := v757.New()
	// The disc of 1.18 is not in the guilan's item range: v757 numbers it
	// apart, and so does this.
	discItem := d.Item
	v404.Use(d, func(int32) *v404.Content { return content() })
	item := d.Item
	d.Item = func(c *v110.Codec, id int32) (int32, int16) {
		if mcdata.Show(mcdata.ItemContent, base, mcdata.ItemName(id)) == disc {
			wire, damage := discItem(c, id)
			return data().Item[wire], damage
		}
		return item(c, id)
	}

	ids := maps.Clone(d.Particles)
	for n, id := range ids {
		ids[n] = data().Particle[id]
	}
	d.Particles = ids

	// Every mob got the block it carries before its own metadata.
	d.Meta.Mob++

	windows(d)
	return d
}

// windows adapts the menus: the merchant one is gone, which moved the later
// ones, and the 3x3 one (dispenser and dropper) has a single slot now.
func windows(d *v110.Dialect) {
	const s = p.StatePlay
	open := v110.EncoderOf[p.OpenWindow](d, s)
	v110.On(d, s, func(c *v110.Codec, v *p.OpenWindow) ([][]byte, error) {
		n := *v
		switch {
		case n.Type == p.WindowMerchant:
			// There is no trading screen: the client gets no window.
			return c.Encode(s, &p.CloseWindow{WindowID: n.WindowID})
		case n.Type > p.WindowMerchant:
			n.Type--
		case n.Type == p.WindowGeneric3x3:
			// A row of nine has the same slot numbers; the 3x3 screen would
			// crash the client on the eight it no longer has.
			n.Type = p.WindowGeneric9x1
		}
		return open(c, &n)
	})
	v110.Drop[p.TradeList](d, s)
}

// ids are those of 1.18.2 with Throw, which is ignored, after Swing.
func ids() map[p.State]v110.PacketIDs {
	parent, _ := p.NewCodec(base)
	out := maps.Clone(parent.(*v110.Codec).Release().IDs)
	play := out[p.StatePlay]
	play.Serverbound = maps.Clone(play.Serverbound)
	throw := play.Serverbound["arm_animation"] + 1
	for n, id := range play.Serverbound {
		if id >= throw {
			play.Serverbound[n] = id + 1
		}
	}
	play.Serverbound["throw"] = throw
	out[p.StatePlay] = play
	return out
}

func init() {
	New().Register(v110.Release{Protocol: base, Name: name, Snapshot: Number, IDs: ids()})
}
