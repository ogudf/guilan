// Package a26 implements the codec for the April Fools snapshot of 2026,
// 26w14a, built on 26.1 (protocol 775). The snapshot joins and plays as 26.1:
// nothing it added is supported. Tables are built by tools/genapril/a26.
// Import for side effects.
package a26

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/gob"
	"sync"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
	"github.com/ogudf/guilan/protocol/v767/table"
	"github.com/ogudf/guilan/protocol/v775"
)

const (
	// base is the release the snapshot counts as.
	base     = 775
	snapshot = 1073742129
	name     = "26w14a"
)

//go:embed data.gob.gz
var raw []byte

var load = sync.OnceValue(func() *table.Release {
	var r *table.Release
	z, err := gzip.NewReader(bytes.NewReader(raw))
	if err == nil {
		err = gob.NewDecoder(z).Decode(&r)
	}
	if err != nil {
		panic(err)
	}
	t := &r.T
	t.States = mcdata.ExtendStates(t.States, base)
	t.Blocks = mcdata.ExtendBlocks(t.Blocks, base)
	t.Items = mcdata.ExtendItems(t.Items, base)
	return r
})

// New returns the dialect of 26w14a.
func New() *v110.Dialect {
	d := v775.With(load(), base)
	items(d)

	// The client gained the actions 8 and 9, to command its living blocks.
	dig := d.Decoder(p.StatePlay, "block_dig")
	d.Read(p.StatePlay, "block_dig", func(c *v110.Codec, r *p.Reader) p.Packet {
		peek := *r
		if action := peek.VarInt(); peek.Err == nil && action >= commandPos {
			r.B = nil
			return nil
		}
		return dig(c, r)
	})
	return d
}

const commandPos = 8

// stacks are the counts of the dropped items of a connection, by entity ID.
type stacks struct{}

// items deals with the snapshot lacking the item entity. Dropped items are
// sent as its hovering_item, which has the same metadata and looks the same,
// but that the client removes on any pickup, however partial.
func items(d *v110.Dialect) {
	const s = p.StatePlay
	counts := func(c *v110.Codec) *sync.Map {
		return c.Local(stacks{}, func() any { return new(sync.Map) }).(*sync.Map)
	}
	meta := v110.EncoderOf[p.EntityMetadata](d, s)
	v110.On(d, s, func(c *v110.Codec, v *p.EntityMetadata) ([][]byte, error) {
		if v.Kind == p.KindItem && !v.Meta.Item.Empty() {
			counts(c).Store(v.EntityID, int32(v.Meta.Item.Count))
		}
		return meta(c, v)
	})
	collect := v110.EncoderOf[p.CollectItem](d, s)
	v110.On(d, s, func(c *v110.Codec, v *p.CollectItem) ([][]byte, error) {
		// Part of the stack stays: skip the animation to keep the entity.
		if n, ok := counts(c).Load(v.Collected); ok && v.Count < n.(int32) {
			return nil, nil
		}
		return collect(c, v)
	})
	destroy := v110.EncoderOf[p.DestroyEntities](d, s)
	v110.On(d, s, func(c *v110.Codec, v *p.DestroyEntities) ([][]byte, error) {
		m := counts(c)
		for _, id := range v.IDs {
			m.Delete(id)
		}
		return destroy(c, v)
	})
}

func init() {
	t := &load().T
	New().Register(v110.Release{Protocol: base, Name: name, Snapshot: snapshot, IDs: map[p.State]v110.PacketIDs{
		p.StateLogin:  v110.PacketIDs(t.Login),
		p.StateConfig: v110.PacketIDs(t.Config),
		p.StatePlay:   v110.PacketIDs(t.Play),
	}})
}
