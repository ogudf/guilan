package v759

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/gob"
	"strconv"
	"strings"
	"sync"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol/v404"
)

// tables is the data of one release, as tools/gen119 writes it: the maps go
// from the guilan's (1.17) numbers to the wire ones.
type tables struct {
	States                   []uint16
	StateCount               int
	Items, Entities, Effects map[int32]int32
	Blocks                   map[int32]int32 // block ID
	Particles                map[string]int32
	Sounds                   map[string]int32 // empty from 761: sounds go by name
	ClientID                 map[string]int32 // play, clientbound, by minecraft-data name
	ServerName               map[int32]string // play, serverbound
	Base                     map[int32]string // of the codec before the chain
	BaseServer               map[string]int32 // same
	Codec, Tags              []byte           // registry codec NBT, Tags packet body
	Plains, Generic          int32            // biome and damage type registry IDs
	OneSmithingMenu          bool             // no legacy smithing menu
}

//go:embed data.gob.gz
var raw []byte

// The mob types added after 1.17, which the generated tables lack.
var newEntities = map[int32]string{
	759: "allay 0 chest_boat 9 frog 32 tadpole 92 warden 105",
	761: "allay 0 chest_boat 9 camel 11 frog 33 tadpole 93 warden 106",
	762: "allay 0 block_display 8 camel 10 chest_boat 13 frog 39 interaction 52 item_display 55 sniffer 90 tadpole 99 text_display 100 warden 111",
}

var load = sync.OnceValue(func() map[int32]*tables {
	var all map[int32]*tables
	z, err := gzip.NewReader(bytes.NewReader(raw))
	if err == nil {
		err = gob.NewDecoder(z).Decode(&all)
	}
	if err != nil {
		panic(err)
	}
	for v, t := range all {
		t.States = mcdata.ExtendStates(t.States, v)
		t.Blocks = mcdata.ExtendBlocks(t.Blocks, v)
		t.Items = mcdata.ExtendItems(t.Items, v)
		// The disc of 1.18 is two places before Pigstep: "5" is between them.
		t.Items[mcdata.ItemID("music_disc_otherside")] = t.Items[mcdata.ItemID("music_disc_pigstep")] - 2
		entities := newEntities[v]
		if entities == "" {
			entities = newEntities[759] // 760
		}
		f := strings.Fields(entities)
		for i := 0; i+1 < len(f); i += 2 {
			wire, err := strconv.Atoi(f[i+1])
			if err != nil {
				panic(err)
			}
			t.Entities[mcdata.EntityID(f[i])] = int32(wire)
		}
	}
	return all
})

func (t *tables) content() *v404.Content {
	c := &v404.Content{ItemBack: map[int32]int32{}, Tags: t.Tags, State: t.States}
	for s := range t.States {
		c.BlockID = append(c.BlockID, t.Blocks[mcdata.BlockID(uint16(s))])
	}
	last := int32(0)
	for id := range t.Items {
		last = max(last, id)
	}
	c.Item = make([]int32, last+1)
	for id, wire := range t.Items {
		c.Item[id] = wire
		// A stand-in is not the own form of the wire item.
		if _, taken := c.ItemBack[wire]; wire != 0 && (!taken || id < mcdata.ExtBase) {
			c.ItemBack[wire] = id
		}
	}
	return c
}
