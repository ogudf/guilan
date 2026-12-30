package v775

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110/v110test"
)

func TestEncodeAll(t *testing.T) {
	section := &p.ChunkSection{NonAir: 2}
	section.Blocks[0], section.Blocks[1] = mcdata.State("water"), mcdata.State("stone")
	for i := 2; i < 600; i++ { // force a large palette
		section.Blocks[i] = uint16(i)
	}
	chunk := &p.ChunkData{}
	chunk.Sections[0] = section
	sword := p.ItemStack{ID: mcdata.ItemID("diamond_sword"), Count: 1}
	packets := []p.Packet{
		&p.JoinGame{Worlds: []string{"minecraft:a"}, World: "minecraft:a"},
		&p.Respawn{World: "minecraft:a", Previous: p.Survival},
		chunk, &p.ChunkData{},
		&p.UpdateTags{}, &p.TimeUpdate{Time: -6000},
		&p.PlayerPosition{TeleportID: 1}, &p.EntityTeleport{EntityID: 1},
		&p.EntityMove{EntityID: 1, To: p.Vec3{X: 1}, HasPos: true, HasRot: true},
		&p.EntityMove{EntityID: 1, To: p.Vec3{X: 1}, HasPos: true},
		&p.Teams{Name: "a", Color: "red", Members: []string{"x"}},
		&p.Particles{Name: "flame", Count: 1}, &p.Particles{Name: "item", Item: sword},
		&p.Explosion{Radius: 2}, &p.Animation{EntityID: 1}, &p.Animation{EntityID: 1, Kind: 4},
		&p.SetSlot{Item: sword},
		&p.EntityMetadata{EntityID: 1, Kind: p.KindPlayer},
	}
	for protocol := int32(775); protocol <= 779; protocol++ {
		c := codec(t, protocol)
		for _, pk := range packets {
			out, err := c.Encode(p.StatePlay, pk)
			if err != nil || len(out) == 0 {
				t.Errorf("%d %T: %v (%d)", protocol, pk, err, len(out))
			}
		}
		if out, err := c.Encode(p.StateConfig, &p.ConfigStart{}); err != nil || len(out) != len(load()[protocol].T.Registries)+3 {
			t.Error(protocol, "config", len(out), err)
		}
		if _, err := c.Encode(p.StateLogin, &p.LoginSuccess{Name: "a"}); err != nil {
			t.Error(protocol, err)
		}
	}
}

func TestMove777(t *testing.T) {
	c := codec(t, 777)
	out, err := c.Encode(p.StatePlay, &p.EntityMove{EntityID: 5, To: p.Vec3{X: 1}, HasPos: true, OnGround: true})
	if err != nil {
		t.Fatal(err)
	}
	r := &p.Reader{B: out[0]}
	r.VarInt()
	if id, props, dx := r.VarInt(), r.VarInt(), r.I16(); id != 5 || props != 1 || dx != 4096 {
		t.Fatal(id, props, dx)
	}
	if r.Bytes(4); r.Err != nil || len(r.B) != 0 {
		t.Fatal(r.Err, len(r.B))
	}
}

// 26.3 moved the ground flag of a look only move before the angles; sent the
// old way the body does not turn with the head.
func TestLook26(t *testing.T) {
	for protocol := int32(775); protocol <= 779; protocol++ {
		out, err := codec(t, protocol).Encode(p.StatePlay, &p.EntityMove{EntityID: 5, Yaw: 90, Pitch: 45, HasRot: true, OnGround: true})
		if err != nil {
			t.Fatal(protocol, err)
		}
		want := []byte{5, 64, 32, 1}
		if protocol >= 777 {
			want = []byte{5, 1, 64, 32}
		}
		if !bytes.HasSuffix(out[0], want) || len(out[0]) != len(want)+1 {
			t.Errorf("%d: %x, want id + %x", protocol, out[0], want)
		}
	}
}

// 26.4 renumbered the argument parsers; 26.1-26.3 keep the old layout.
func TestCommandParser(t *testing.T) {
	modern := []byte("\x04args\x14\x00\x00") // name, parser 20, ask_server, root index
	for protocol := range names {
		out, err := codec(t, protocol).Encode(p.StatePlay, &p.DeclareCommands{Commands: []string{"spawn"}})
		if err != nil {
			t.Fatal(protocol, err)
		}
		if got, want := bytes.HasSuffix(out[0], modern), protocol >= 778; got != want {
			t.Errorf("%d: 26.4 layout = %v, want %v: %x", protocol, got, want, out[0])
		}
	}
}

func TestKits264(t *testing.T) {
	for _, protocol := range []int32{778, 779} {
		c := codec(t, protocol)
		for _, n := range [][2]string{{"item", "ice_ball"}, {"item", "icicle"}, {"item", "tipped_arrow"},
			{"entity_type", "ice_ball"}, {"mob_effect", "freezing"}, {"potion", "freezing"},
			{"sound_event", "entity.ice_ball.throw"}, {"sound_event", "entity.ice_ball.break"},
			{"sound_event", "block.icicle.land"}} {
			number(t, protocol, n[0], n[1])
		}
		for _, pk := range []p.Packet{
			&p.SetSlot{Item: p.Stack(mcdata.ItemID("ice_ball"), 16)},
			&p.SetSlot{Item: p.Stack(mcdata.ItemID("icicle"), 1)},
			&p.SpawnEntity{EntityID: 2, Type: mcdata.EntityIceBall},
			&p.EntityEffect{EntityID: 1, Effect: mcdata.EffectFreezing, Ticks: 20},
		} {
			if out, err := c.Encode(p.StatePlay, pk); err != nil || len(out) == 0 {
				t.Error(protocol, pk, err)
			}
		}
		out, _ := c.Encode(p.StatePlay, &p.BlockChange{State: mcdata.StateIcicle})
		r := &p.Reader{B: out[0]}
		r.VarInt()
		r.Position()
		if got := r.VarInt(); got == 0 || got != int32(load()[protocol].Icicle) {
			t.Error(protocol, "icicle state", got)
		}
		// Knockback travels in its own packet.
		c.Encode(p.StatePlay, &p.JoinGame{EntityID: 9})
		out, err := c.Encode(p.StatePlay, &p.Explosion{Radius: 2, PlayerMotion: p.Vec3{Y: 1}})
		if err != nil || len(out) != 2 {
			t.Fatal(protocol, len(out), err)
		}
		r = &p.Reader{B: out[1]}
		if id, who := r.VarInt(), r.VarInt(); id != c.Release().IDs[p.StatePlay].Clientbound["add_entity_motion"] || who != 9 {
			t.Fatal(id, who)
		}
		if v := readVec3(r); v.Y < 0.99 || v.Y > 1.01 || r.Err != nil || len(r.B) != 0 {
			t.Fatal(v, r.Err)
		}
	}
}

func TestFreezingArrow(t *testing.T) {
	for _, protocol := range []int32{778, 779} {
		c := codec(t, protocol)
		arrow := p.Stack(mcdata.ItemID("tipped_arrow"), 16)
		arrow.Extra = p.Compound{"Potion": "minecraft:freezing"}
		out, err := c.Encode(p.StatePlay, &p.SetSlot{Item: arrow})
		if err != nil || len(out) != 1 {
			t.Fatal(err)
		}
		component := load()[protocol].T.Components["potion_contents"]
		potion := number(t, protocol, "potion", "freezing")
		want := p.AppendVarInt(nil, component)
		want = append(want, 1)
		want = p.AppendVarInt(want, potion)
		if !bytes.Contains(out[0], want) {
			t.Fatalf("%d: no freezing potion in %x", protocol, out[0])
		}
	}
}

// The kit editor gets semantic items back from creative slots.
func TestCreativeSlot(t *testing.T) {
	for protocol := int32(775); protocol <= 779; protocol++ {
		c := codec(t, protocol)
		names := []string{"mace", "tipped_arrow"}
		if protocol >= 778 {
			names = append(names, "ice_ball", "icicle")
		}
		for _, name := range names {
			want := p.ItemStack{ID: mcdata.ItemID(name), Count: 1, Damage: 3}
			item := number(t, protocol, "item", name)
			damage := load()[protocol].T.Components["damage"]
			var w p.Writer
			w.VarInt(packet(c, "set_creative_slot"))
			w.I16(36)
			w.VarInt(1) // count
			w.VarInt(item)
			n := int32(1)
			if name == "tipped_arrow" && protocol >= 778 {
				n = 2
			}
			w.VarInt(n)
			w.VarInt(0) // removed
			w.VarInt(damage)
			w.VarInt(1) // component length
			w.VarInt(3)
			if n == 2 {
				contents := load()[protocol].T.Components["potion_contents"]
				potion := number(t, protocol, "potion", "freezing")
				var body p.Writer
				body.Bool(true)
				body.VarInt(potion)
				body.Bool(false)
				body.VarInt(0)
				body.Bool(false)
				w.VarInt(contents)
				w.VarInt(int32(len(body.B)))
				w.Bytes(body.B)
				want.Extra = p.Compound{"Potion": "minecraft:freezing"}
			}
			got, err := c.Decode(p.StatePlay, w.B)
			if err != nil {
				t.Fatal(protocol, name, err)
			}
			if s, ok := got.(*p.CreativeSlot); !ok || s.Slot != 36 || !reflect.DeepEqual(s.Item, want) {
				t.Fatalf("%d %s: %+v", protocol, name, got)
			}
		}
	}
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

// The packets of 26.1 against minecraft-data's schema, and the items of every
// protocol of the link.
//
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
