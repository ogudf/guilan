package v763

import (
	"compress/gzip"
	"encoding/json"
	"os"
	"testing"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110/v110test"
)

func TestSchema(t *testing.T) {
	sword := full("diamond_sword")
	charged := full("crossbow")
	charged.Charged = &sword
	extra := []p.Packet{&p.UpdateTags{}, &p.StopSound{}, &p.DigAck{},
		&p.BlockChange{State: mcdata.State("red_bed")},
		&p.Sound{Name: "music.overworld.grove"}, &p.Sound{Name: "entity.arrow.hit_player", EntityID: 2},
		&p.PlayerInfo{Action: p.InfoRemove, Entries: []p.PlayerInfoEntry{{}}},
		&p.EntityHurt{EntityID: 1, SourceID: 2}, &p.OpenWindow{WindowID: 1, Type: 22},
		&p.EntityMetadata{EntityID: 1, Kind: p.KindTextDisplay},
		&p.EntityMetadata{EntityID: 1, Kind: p.KindThrown, Meta: p.Metadata{Item: sword}},
		&p.SetSlot{Item: sword}, &p.SetSlot{Item: charged}, &p.SetSlot{Item: full("enchanted_book")},
		&p.SetSlot{Item: full("red_shulker_box")}}
	for _, name := range []string{"barrier", "light", "block", "item", "dust", "dust_color_transition",
		"sculk_charge", "shriek"} {
		extra = append(extra, &p.Particles{Name: name, Count: 1, Block: 1, Item: sword})
	}
	v110test.Schema(t, releases, extra...)
}

// Every number the tables give exists in the registries of the release.
func TestRegistries(t *testing.T) {
	f, err := os.Open("testdata/registries.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	var all map[int32]struct {
		Blocks                                             map[string][2]int32
		Items, Entities, Particles, Effects, BlockEntities map[string]int32
		Menus                                              map[string]int32
	}
	if err := json.NewDecoder(z).Decode(&all); err != nil {
		t.Fatal(err)
	}
	ids := func(m map[string]int32) map[int32]bool {
		out := map[int32]bool{}
		for _, id := range m {
			out[id] = true
		}
		return out
	}
	for n := range releases {
		reg, tb := all[n], load()[n]
		check := func(kind string, known map[int32]bool, id int32) {
			if !known[id] {
				t.Errorf("%d: %s %d is not registered", n, kind, id)
			}
		}
		states := map[int32]bool{}
		for _, r := range reg.Blocks {
			for id := r[0]; id <= r[1]; id++ {
				states[id] = true
			}
		}
		for _, id := range tb.States {
			check("state", states, int32(id))
		}
		for _, x := range []struct {
			kind  string
			known map[int32]bool
			used  map[int32]int32
		}{{"item", ids(reg.Items), tb.Items}, {"entity", ids(reg.Entities), tb.Entities}, {"effect", ids(reg.Effects), tb.Effects}} {
			for _, id := range x.used {
				check(x.kind, x.known, id)
			}
		}
		for _, id := range tb.Particles {
			check("particle", ids(reg.Particles), id)
		}
		for _, id := range tb.BlockEntities {
			check("block entity", ids(reg.BlockEntities), id)
		}
		for _, id := range tb.Menus {
			check("menu", ids(reg.Menus), id)
		}
		// Effects are numbered from 0 since 1.20.2.
		if first := reg.Effects["minecraft:speed"] + reg.Effects["speed"]; first != map[bool]int32{true: 1}[n == release120] {
			t.Error(n, "speed is", first)
		}
	}
}
