// Package v767 implements the codec for Java Edition 1.21 - 1.21.11 (protocols
// 767 to 774), the link of the chain after v763. 1.21.2 changed teleports,
// movement and the cursor, 1.21.5 items, chunks and teams, 1.21.6 sneaking, and
// 1.21.9 velocities and explosions. Tables are built by tools/gen121. Import
// for side effects.
//
// # For the later links
//
// New is the dialect of 1.21.11, its formats fixed when it is built. It comes
// from v763.With: the layouts of items, spawn info, player chat, attributes and
// particles that depend on the release are chosen there. With is the same with
// the tables of a later release, for the next link.
package v767

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/gob"
	"sync"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
	"github.com/ogudf/guilan/protocol/v763"
	"github.com/ogudf/guilan/protocol/v767/table"
)

// The releases with formats of their own (772 is the same as 771).
const (
	release121   = 767
	release1212  = 768
	release1214  = 769
	release1215  = 770
	release1216  = 771
	release1217  = 772
	release1219  = 773
	release12111 = 774
	release261   = 775 // of v775, for With
)

var names = map[int32]string{release121: "1.21.1", release1212: "1.21.3", release1214: "1.21.4",
	release1215: "1.21.5", release1216: "1.21.6", release1217: "1.21.8", release1219: "1.21.10",
	release12111: "1.21.11"}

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

// New returns the dialect of 1.21.11.
func New() *v110.Dialect { return build(release12111) }

func build(version int32) *v110.Dialect { return With(load()[version], version) }

// With is New with the tables of another release, whose protocol is version:
// the layouts that depend on the release follow it, and the packets it does not
// cover are those of 1.21.11, for the caller to override. The States, Blocks
// and Items of r.T must already be extended (mcdata.ExtendStates and friends).
func With(r *table.Release, version int32) *v110.Dialect {
	text := v763.TextNBT
	if version >= release1215 {
		text = TextNBT
	}
	d := v763.With(&r.T, version, text)
	g := &release{version: version, r: r, text: text}
	g.login(d)
	g.packets(d)
	g.serverbound(d)
	return d
}

// release is what the handlers of one protocol share.
type release struct {
	version int32
	r       *table.Release
	text    func(p.Text) p.Compound
}

// id is the number of a name in a built-in registry.
func (g *release) id(registry, name string) (int32, bool) {
	for i, n := range g.r.Names[registry] {
		if n == name {
			return int32(i), true
		}
	}
	return 0, false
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
