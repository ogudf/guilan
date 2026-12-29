package v763

import (
	"compress/gzip"
	"encoding/json"
	"math/rand/v2"
	"os"
	"reflect"
	"testing"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
	"github.com/ogudf/guilan/protocol/v110/v110test"
)

var releases = map[int32]string{763: "protocol763", 764: "protocol764", 765: "protocol765", 766: "protocol766"}

func codec(n int32) *v110.Codec {
	c, _ := p.NewCodec(n)
	return c.(*v110.Codec)
}

// full is an item with everything the raw tags carry.
func full(name string) p.ItemStack {
	s := p.Stack(mcdata.ItemID(name), 1)
	title, color := p.C("red", "nome"), int32(0x102030)
	s.Name, s.Lore, s.Color = &title, []p.Text{title}, &color
	s.Damage, s.Unbreakable = 3, true
	s.Enchants = []p.Enchant{{ID: "sharpness", Level: 2}}
	s.Instrument, s.Tag = "ponder_goat_horn", "k"
	s.Extra = p.Compound{
		"Potion": "minecraft:healing", "CustomPotionColor": int32(5), "CustomModelData": int32(7), "map": int32(2),
		"Trim":       p.Compound{"material": "minecraft:gold", "pattern": "minecraft:coast"},
		"SkullOwner": "Steve",
		"BlockEntityTag": p.Compound{"Base": int32(1),
			"Patterns": []any{p.Compound{"Pattern": "bs", "Color": int32(14)}},
			"Items": []any{p.Compound{"Slot": int8(3), "id": "minecraft:diamond_sword", "Count": int8(1),
				"tag": p.Compound{"Damage": int32(9)}}}},
	}
	return s
}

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

// Every play packet the codec reads is read as the schema lays it out.
func TestServerboundSchema(t *testing.T) {
	for version, file := range releases {
		s := v110test.LoadServerbound(t, "testdata/"+file+".json")
		c := codec(version)
		for name, id := range c.Release().IDs[p.StatePlay].Serverbound {
			read := c.Dialect().Decoder(p.StatePlay, name)
			// Items are components from 1.20.5: see TestItems.
			if read == nil || version == release1205 && (name == "window_click" || name == "set_creative_slot") {
				continue
			}
			rng := rand.New(rand.NewPCG(1, uint64(id)))
			for range 200 {
				kind := name
				if name == "settings" && version == release1205 {
					kind = "common_settings"
				}
				body, ok := s.Random(t, kind, rng)
				if !ok {
					t.Errorf("%d: %s (%#x) is not in the schema", version, name, id)
					break
				}
				r := &p.Reader{B: body}
				read(c, r)
				if r.Err != nil || len(r.B) != 0 {
					t.Errorf("%d: %s: %x: err=%v, %d bytes left", version, name, body, r.Err, len(r.B))
					break
				}
			}
		}
	}
}

// What the creative inventory sends back keeps what was sent.
func TestItems(t *testing.T) {
	for n := range releases {
		c := codec(n)
		for _, name := range []string{"diamond_sword", "shulker_box", "red_banner", "goat_horn", "player_head"} {
			want := full(name)
			w := &p.Writer{}
			c.Dialect().WriteSlot(c, w, want)
			r := &p.Reader{B: w.B}
			got := c.Dialect().ReadSlot(c, r)
			if r.Err != nil || len(r.B) != 0 || got.ID != want.ID || got.Damage != want.Damage {
				t.Fatal(n, name, got, r.Err, len(r.B))
			}
			for _, key := range []string{"Trim", "map"} {
				if !reflect.DeepEqual(got.Extra[key], want.Extra[key]) {
					t.Errorf("%d: %s: %s: %#v", n, name, key, got.Extra[key])
				}
			}
			be, _ := got.Extra["BlockEntityTag"].(p.Compound)
			sent := want.Extra["BlockEntityTag"].(p.Compound)
			for _, key := range []string{"Base", "Patterns", "Items"} {
				if !reflect.DeepEqual(be[key], sent[key]) {
					t.Errorf("%d: %s: %s: %#v", n, name, key, be[key])
				}
			}
		}
	}
}

// Hostile stacks are read without panicking.
func TestHostileItems(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for n := range releases {
		c := codec(n)
		w := &p.Writer{}
		c.Dialect().WriteSlot(c, w, full("shulker_box"))
		for range 5000 {
			body := append([]byte(nil), w.B...)
			for range 1 + rng.IntN(4) {
				body[rng.IntN(len(body))] = byte(rng.IntN(256))
			}
			c.Dialect().ReadSlot(c, &p.Reader{B: body[:1+rng.IntN(len(body))]})
		}
	}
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

func TestConfiguration(t *testing.T) {
	for n := range releases {
		c := codec(n)
		if (n >= release1202) != c.Dialect().ConfigPhase {
			t.Fatal(n, "configuration phase")
		}
		if n < release1202 {
			continue
		}
		for _, pk := range []p.Packet{&p.ConfigStart{}, &p.ConfigFinish{}, &p.Disconnect{Reason: p.T("x")},
			&p.KeepAlive{ID: 1}, &p.PluginMessage{Channel: "a:b"}} {
			out, err := c.Encode(p.StateConfig, pk)
			if err != nil || len(out) == 0 {
				t.Fatal(n, pk, len(out), err)
			}
		}
		if _, ok := decode(t, c, p.StateLogin, "login_acknowledged", func(*p.Writer) {}).(*p.LoginAcknowledged); !ok {
			t.Fatal(n, "login_acknowledged")
		}
		if _, ok := decode(t, c, p.StateConfig, "finish_configuration", func(*p.Writer) {}).(*p.ConfigFinishAck); !ok {
			t.Fatal(n, "finish_configuration")
		}
		login := decode(t, c, p.StateLogin, "login_start", func(w *p.Writer) {
			w.String("Steve")
			w.UUID(p.OfflineUUID("Steve"))
		}).(*p.LoginStart)
		if login.Name != "Steve" || login.UUID != p.OfflineUUID("Steve") {
			t.Fatal(n, login)
		}
	}
}

func decode(t *testing.T, c *v110.Codec, state p.State, name string, body func(w *p.Writer)) p.Packet {
	t.Helper()
	id, ok := c.Release().IDs[state].Serverbound[name]
	if !ok {
		t.Fatal(c.Protocol(), "no serverbound", name)
	}
	w := &p.Writer{}
	w.VarInt(id)
	body(w)
	got, err := c.Decode(state, w.B)
	if err != nil {
		t.Fatal(c.Protocol(), name, err)
	}
	return got
}

// Damaged and random serverbound packets do not panic, in any state.
func TestHostilePackets(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 4))
	for n := range releases {
		c := codec(n)
		for _, state := range []p.State{p.StateLogin, p.StateConfig, p.StatePlay} {
			for _, id := range c.Release().IDs[state].Serverbound {
				for range 300 {
					w := &p.Writer{}
					w.VarInt(id)
					for range rng.IntN(60) {
						w.Byte(byte(rng.IntN(8)))
					}
					c.Decode(state, w.B)
				}
			}
		}
	}
}
