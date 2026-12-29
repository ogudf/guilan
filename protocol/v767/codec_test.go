package v767

import (
	"math/rand/v2"
	"reflect"
	"testing"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
	"github.com/ogudf/guilan/protocol/v110/v110test"
)

var releases = map[int32]string{767: "protocol767", 768: "protocol768", 769: "protocol769", 770: "protocol770",
	771: "protocol771", 772: "protocol772", 773: "protocol773", 774: "protocol774"}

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
		&p.PlayerChat{Name: p.T("a"), Message: "oi"},
		&p.Sound{Name: "music.overworld.grove"}, &p.Sound{Name: "entity.arrow.hit_player", EntityID: 2},
		&p.PlayerInfo{Action: p.InfoRemove, Entries: []p.PlayerInfoEntry{{}}},
		&p.EntityHurt{EntityID: 1, SourceID: 2}, &p.OpenWindow{WindowID: 1, Type: 22},
		&p.Explosion{Radius: 1, PlayerMotion: p.Vec3{X: 1}, Blocks: [][3]int8{{1, 0, 0}}},
		&p.EntityVelocity{EntityID: 1, Velocity: p.Vec3{X: 7, Y: -.1}},
		&p.EntityMetadata{EntityID: 1, Kind: p.KindTextDisplay},
		&p.EntityMetadata{EntityID: 1, Kind: p.KindThrown, Meta: p.Metadata{Item: sword}},
		&p.SetSlot{Item: sword}, &p.SetSlot{Item: charged}, &p.SetSlot{Item: full("enchanted_book")},
		&p.SetSlot{Item: full("red_shulker_box")},
		&p.EntityEquipment{EntityID: 1, Items: []p.EquipmentItem{{Slot: p.EquipBody, Item: full("wolf_armor")}}},
		&p.Teams{Name: "t", Color: "red", NameTag: "never", Collision: "pushOwnTeam"}}
	for _, name := range []string{"barrier", "light", "block", "item", "dust", "dust_color_transition",
		"sculk_charge", "shriek"} {
		extra = append(extra, &p.Particles{Name: name, Count: 1, Block: 1, Item: sword})
	}
	v110test.Schema(t, releases, extra...)
}

// What the creative inventory sends back keeps what was sent: the components
// the server writes, in the trusted form up to 1.21.4 and length prefixed
// after.
func TestItems(t *testing.T) {
	for n := range releases {
		c := codec(n)
		for _, name := range []string{"diamond_sword", "shulker_box", "red_banner", "goat_horn", "player_head",
			"enchanted_book", "crossbow", "wolf_armor", "mace"} {
			want := full(name)
			want.HideFlags = 1 | 2 | 4 | 64
			want.Extra["map_scale"], want.Extra["map_scale_direction"], want.Extra["map_locked"] = int8(2), int32(1), int8(1)
			w := &p.Writer{}
			w.I16(36)
			c.Dialect().WriteSlot(c, w, want)
			body := w.B
			if n >= release1215 {
				body = prefixed(t, c, want)
			}
			got := decode(t, c, p.StatePlay, "set_creative_slot", func(w *p.Writer) { w.Bytes(body) }).(*p.CreativeSlot).Item
			if got.ID != want.ID || got.Damage != want.Damage || !got.Unbreakable || got.Tag != "k" ||
				got.Name == nil || len(got.Lore) != 1 || len(got.Enchants) != 1 || got.Instrument != want.Instrument ||
				got.HideFlags&(1|2|4|64) != want.HideFlags || got.Color == nil || *got.Color != *want.Color {
				t.Errorf("%d: %s: %+v", n, name, got)
			}
			for _, key := range []string{"Trim", "map", "map_scale", "map_scale_direction", "map_locked",
				"CustomModelData", "Potion", "CustomPotionColor"} {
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

// prefixed turns the stack the server writes into the creative form of 1.21.5.
// It relies on every component being read back as long as it was written, so
// it splits them with the schema's own reader.
func prefixed(t *testing.T, c *v110.Codec, s p.ItemStack) []byte {
	t.Helper()
	w := &p.Writer{}
	c.Dialect().WriteSlot(c, w, s)
	out := &p.Writer{}
	out.I16(36)
	schema := v110test.LoadServerbound(t, "testdata/"+releases[c.Protocol()]+".json")
	out.Bytes(schema.Prefix(t, w.B))
	return out.B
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

// Every play packet the codec reads is read as the schema lays it out.
func TestServerboundSchema(t *testing.T) {
	for version, file := range releases {
		s := v110test.LoadServerbound(t, "testdata/"+file+".json")
		c := codec(version)
		for name, id := range c.Release().IDs[p.StatePlay].Serverbound {
			read := c.Dialect().Decoder(p.StatePlay, name)
			// Items are components: see TestItems.
			if read == nil || name == "window_click" || name == "set_creative_slot" {
				continue
			}
			rng := rand.New(rand.NewPCG(1, uint64(id)))
			for range 200 {
				kind := name
				if name == "settings" {
					kind = "common_settings"
				}
				body, ok := s.Random(t, kind, rng)
				if !ok {
					t.Errorf("%d: %s (%#x) is not in the schema", version, name, id)
					break
				}
				r := &p.Reader{B: body}
				read(c, r)
				// Actions out of range are refused.
				if name == "entity_action" && r.Err != nil {
					continue
				}
				if r.Err != nil {
					t.Errorf("%d: %s: %x: %v", version, name, body, r.Err)
					break
				}
			}
		}
	}
}
