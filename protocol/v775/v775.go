// Package v775 implements the codec for Java Edition 26.1 - 26.4.1 (protocols
// 775 to 779), the last link of the chain, after v767. 26.1 changed the clock,
// attacks and nested item stacks, 26.2 teams, 26.3 entity movement and light,
// 26.4 the login, explosions and command parsers. Tables are built by
// tools/gen26. Import for side effects.
package v775

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/gob"
	"sync"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
	"github.com/ogudf/guilan/protocol/v767"
	"github.com/ogudf/guilan/protocol/v767/table"
)

// The protocols with formats of their own (779 is the same as 778).
const (
	release261  = 775
	release262  = 776
	release263  = 777
	release264  = 778
	release2641 = 779
)

var names = map[int32]string{release261: "26.1.2", release262: "26.2", release263: "26.3",
	release264: "26.4", release2641: "26.4.1"}

//go:embed data.gob.gz
var raw []byte

var load = sync.OnceValue(func() map[int32]*table.Release {
	var all map[int32]*table.Release
	z, err := gzip.NewReader(bytes.NewReader(raw))
	if err == nil {
		err = gob.NewDecoder(z).Decode(&all)
	}
	if err != nil {
		panic(err)
	}
	for v, r := range all {
		t := &r.T
		t.States = mcdata.ExtendStates(t.States, v)
		t.Blocks = mcdata.ExtendBlocks(t.Blocks, v)
		t.Items = mcdata.ExtendItems(t.Items, v)
	}
	return all
})

// New returns the dialect of 26.4.1.
func New() *v110.Dialect { return build(release2641) }

func build(version int32) *v110.Dialect { return With(load()[version], version) }

// With is the dialect of the formats of a protocol with the numbers of r, for
// the April Fools snapshots built on it. The states, blocks and items of r
// must be extended (mcdata.ExtendStates and the like).
func With(r *table.Release, version int32) *v110.Dialect {
	d := v767.With(r, version)
	g := &release{version: version, r: r, text: v767.TextNBT}
	g.login(d)
	g.packets(d)
	g.serverbound(d)

	// The icicle is outside the tables of states.
	state := d.State
	d.State = func(c *v110.Codec, s uint16) int32 {
		if s == mcdata.StateIcicle {
			return int32(r.Icicle)
		}
		return state(c, s)
	}
	return d
}

// release is what the handlers of one protocol share.
type release struct {
	version int32
	r       *table.Release
	text    func(p.Text) p.Compound
}

// id is the number of a name in a built-in registry.
func (g *release) id(registry, name string) int32 {
	for i, n := range g.r.Names[registry] {
		if n == name {
			return int32(i)
		}
	}
	return 0
}

// synced is the number of an entry of a registry sent in configuration.
func (g *release) synced(registry, name string) int32 {
	for i, n := range g.r.Synced[registry] {
		if n == name {
			return int32(i)
		}
	}
	return 0
}

func init() {
	for protocol, s := range introduced() {
		mcdata.Introduce(protocol, s)
	}
	for version, name := range names {
		t := &load()[version].T
		build(version).Register(v110.Release{Protocol: version, Name: name, IDs: map[p.State]v110.PacketIDs{
			p.StateLogin:  v110.PacketIDs(t.Login),
			p.StateConfig: v110.PacketIDs(t.Config),
			p.StatePlay:   v110.PacketIDs(t.Play),
		}})
	}
}
