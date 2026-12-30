// Package v754 implements the codec for Java Edition 1.16 - 1.16.5 (protocols
// 735, 736, 751, 753 and 754), the link of the chain after v578: the Nether
// update. Netherite and the new woods came, Join Game and Respawn name the
// world and describe the dimensions, chunk entries stopped spanning longs,
// equipment went back to a list, chat names its sender, the login UUID became
// binary and attributes were renamed. 1.16.2 changed the dimension, biome and
// multi block change formats. Tables are built by tools/gen116. Import for
// side effects.
//
// # For the later links
//
// The formats that changed in 1.16.2 follow the protocol number of the
// connection. New has the content of 1.16.2.
package v754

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
	Codec, Dimension         []byte // NBT; no Dimension before 1.16.2
	Tags                     []byte
}

// 1.16.2 changed the layout.
const nbtDimension = 751

var versions = sync.OnceValue(func() map[string]*version {
	var d struct{ Versions map[string]*version }
	z, err := gzip.NewReader(bytes.NewReader(raw))
	if err == nil {
		err = gob.NewDecoder(z).Decode(&d)
	}
	if err != nil {
		panic(err)
	}
	return d.Versions
})

func tables(protocol int32) *version {
	if protocol < nbtDimension {
		return versions()["1.16"]
	}
	return versions()["1.16.2"]
}

// New returns the dialect of 1.16.
func New() *v110.Dialect {
	d := v578.New()
	v404.Use(d, func(protocol int32) *v404.Content {
		t := tables(protocol)
		return &v404.Content{State: t.State, BlockID: t.BlockID, Item: t.Item, ItemBack: t.ItemBack, Tags: t.Tags}
	})
	entities(d, tables(754).Entity)
	d.Particles = maps.Clone(tables(754).Particles)
	d.Enchants["soul_speed"] = -1 // known, not numbered: NBT has names
	// Components may have hover contents: nothing to rewrite.
	d.Text = func(t p.Text) string { return t.JSON() }
	old := d.SoundName
	d.SoundName = func(name string) string { return rename(old(name)) }
	d.Section = section
	v110.On(d, p.StatePlay, updateLight)
	packets(d)
	return d
}

// entities sets the entity types of d; objects are numbered like mobs.
func entities(d *v110.Dialect, types map[int32]int32) {
	d.Tables = &v110.Tables{Entity: maps.Clone(types)}
	d.Objects = map[string]int32{}
	for t, id := range types {
		d.Objects[mcdata.EntityName(t)] = id
	}
	// Spawned through their own packets, which the guilan does not have.
	d.Objects["experience_orb"] = d.Objects["experience_bottle"]
	d.Objects["painting"] = d.Objects["item_frame"]
}

// rename gives the sounds 1.16 calls otherwise their name.
func rename(name string) string {
	if name == "music.nether" {
		return "music.nether.nether_wastes"
	}
	if rest, ok := strings.CutPrefix(name, "entity.zombie_pigman."); ok {
		return "entity.zombified_piglin." + rest
	}
	return name
}

func init() {
	mcdata.Introduce(735, introduced())
	mcdata.Introduce(751, introduced1162())
	var releases []v110.Release
	for _, r := range []struct {
		protocol int32
		name     string
	}{{735, "1.16"}, {736, "1.16.1"}, {751, "1.16.2"}, {753, "1.16.3"}, {754, "1.16.5"}} {
		t := tables(r.protocol)
		releases = append(releases, v110.Release{Protocol: r.protocol, Name: r.name, IDs: map[p.State]v110.PacketIDs{
			p.StateLogin: v110.LoginIDs, p.StatePlay: {Clientbound: t.Clientbound, Serverbound: t.Serverbound},
		}})
	}
	// Entity types were renumbered in 1.16.2.
	older := New()
	entities(older, tables(735).Entity)
	older.Register(releases[:2]...)
	New().Register(releases[2:]...)
}
