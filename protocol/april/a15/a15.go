// Package a15 implements the codec for 15w14a, the April Fools snapshot of
// 2015 ("The Love and Hugs Update"). Its client sends 48 in the handshake and
// counts as 1.8 (47): the packets, their numbers, blocks, entities, particles
// and enchantments are those of that release. Nothing the snapshot added is
// used. Import for side effects.
package a15

import (
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
	"github.com/ogudf/guilan/protocol/v47"
)

const (
	number       = 48  // of the handshake
	carrotStick  = 398 // an item of 1.8 the snapshot does not register
	obsidianBoat = 432 // its own item; 1.9 gave the number to another
)

// New returns the dialect of 15w14a.
func New() *v110.Dialect {
	d := v47.New()
	item := d.Item
	d.Item = func(c *v110.Codec, id int32) (int32, int16) {
		wire, damage := item(c, id)
		if wire == carrotStick {
			// The slot writer names it, so that it comes back as itself.
			return item(c, v110.LookupItem("fishing_rod"))
		}
		return wire, damage
	}
	read := d.ReadSlot
	d.ReadSlot = func(c *v110.Codec, r *p.Reader) p.ItemStack {
		id := -1
		if len(r.B) >= 2 {
			id = int(r.B[0])<<8 | int(r.B[1])
		}
		s := read(c, r)
		if id == carrotStick || id == obsidianBoat {
			return p.ItemStack{}
		}
		return s
	}
	return d
}

func init() {
	New().Register(v110.Release{Protocol: 47, Name: "15w14a", Snapshot: number, IDs: v47.IDs(),
		ByteDimension: true, NoChunkEntities: true})
}
