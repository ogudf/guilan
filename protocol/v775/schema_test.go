package v775

// The packets of 26.1 against minecraft-data's schema, and the items of every
// protocol of the link.

import (
	"math/rand/v2"
	"reflect"
	"testing"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110/v110test"
)

// full is an item with everything the raw tags carry.
func full(name string) p.ItemStack {
	s := p.Stack(mcdata.ItemID(name), 1)
	title, color := p.C("red", "nome"), int32(0x102030)
	s.Name, s.Lore, s.Color = &title, []p.Text{title}, &color
	s.Damage, s.Unbreakable = 3, true
	s.Enchants = []p.Enchant{{ID: "sharpness", Level: 2}}
	s.Instrument, s.Tag = "ponder_goat_horn", "k"
	s.HideFlags = 1 | 2 | 4 | 64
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

// The stacks the server writes are read back whole: nested ones are templates
// since 26.1.
func TestItems(t *testing.T) {
	arrow := p.Stack(mcdata.ItemID("arrow"), 1)
	for protocol := int32(release261); protocol <= release2641; protocol++ {
		c := codec(t, protocol)
		for _, name := range []string{"diamond_sword", "shulker_box", "red_banner", "goat_horn", "player_head",
			"enchanted_book", "crossbow", "wolf_armor", "mace"} {
			want := full(name)
			if name == "crossbow" {
				want.Charged = &arrow
			}
			w := &p.Writer{}
			c.Dialect().WriteSlot(c, w, want)
			r := &p.Reader{B: w.B}
			got := c.Dialect().ReadSlot(c, r)
			if r.Err != nil || len(r.B) != 0 {
				t.Fatal(protocol, name, r.Err, len(r.B))
			}
			if got.ID != want.ID || got.Damage != want.Damage || !got.Unbreakable || got.Tag != "k" ||
				got.Name == nil || len(got.Lore) != 1 || len(got.Enchants) != 1 || got.Instrument != want.Instrument ||
				got.HideFlags&(1|2|4|64) != want.HideFlags || got.Color == nil || *got.Color != *want.Color {
				t.Errorf("%d: %s: %+v", protocol, name, got)
			}
			if want.Charged != nil && (got.Charged == nil || got.Charged.ID != arrow.ID || got.Charged.Count != 1) {
				t.Errorf("%d: %s: charged %+v", protocol, name, got.Charged)
			}
			be, _ := got.Extra["BlockEntityTag"].(p.Compound)
			sent := want.Extra["BlockEntityTag"].(p.Compound)
			for _, key := range []string{"Base", "Patterns", "Items"} {
				if !reflect.DeepEqual(be[key], sent[key]) {
					t.Errorf("%d: %s: %s: %#v", protocol, name, key, be[key])
				}
			}
		}
	}
}

// minecraft-data 26.1 still has the instrument component with a bool before the
// holder; the server jar has a bare holder, and testdata was corrected.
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

// Every play packet of 26.1 the codec reads is read as the schema lays it out.
func TestServerboundSchema(t *testing.T) {
	for version, file := range releases {
		s := v110test.LoadServerbound(t, "testdata/"+file+".json")
		c := codec(t, version)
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

// Damaged stacks and random serverbound packets do not panic.
func TestHostile(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 4))
	for protocol := int32(release261); protocol <= release2641; protocol++ {
		c := codec(t, protocol)
		w := &p.Writer{}
		c.Dialect().WriteSlot(c, w, full("shulker_box"))
		for range 5000 {
			body := append([]byte(nil), w.B...)
			for range 1 + rng.IntN(4) {
				body[rng.IntN(len(body))] = byte(rng.IntN(256))
			}
			c.Dialect().ReadSlot(c, &p.Reader{B: body[:1+rng.IntN(len(body))]})
		}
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
