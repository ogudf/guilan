package v754

import (
	"bytes"
	"testing"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
	"github.com/ogudf/guilan/protocol/v110/v110test"
)

var releases = map[int32]string{735: "1.16.1", 736: "1.16.1", 751: "1.16.2", 753: "1.16.2", 754: "1.16.2"}

func codec(n int32) *v110.Codec {
	c, _ := p.NewCodec(n)
	return c.(*v110.Codec)
}

func TestSchema(t *testing.T) {
	v110test.Schema(t, releases, &p.UpdateTags{}, &p.DeclareCommands{Commands: []string{"kit"}},
		&p.StopSound{}, &p.StopSound{Name: "entity.zombie_pigman.hurt"},
		&p.UpdateViewPosition{}, &p.UpdateViewDistance{Distance: 8},
		&p.Sound{Name: "music.nether"}, &p.DigAck{Success: true},
		&p.MultiBlockChange{Changes: []p.BlockChange{{Pos: p.BlockPos{X: -3, Y: 70, Z: 5}, State: mcdata.State("chain")}}},
		&p.EntityEquipment{EntityID: 1, Items: []p.EquipmentItem{{Slot: p.EquipMainHand,
			Item: p.Stack(mcdata.ItemID("netherite_sword"), 1)}, {Slot: p.EquipHead}}},
		&p.SpawnLiving{EntityID: 4, Type: mcdata.EntityID("piglin_brute")},
		&p.Particles{Name: "soul_fire_flame", Count: 1}, &p.OpenWindow{WindowID: 1, Type: p.WindowSmoker})
}

// Netherite and the rest of 1.16 reach 1.16 as themselves and 1.15 as
// something it has, coming back as what they are.
func TestContent(t *testing.T) {
	for _, name := range []string{"netherite_sword", "netherite_ingot", "netherite_block", "crimson_planks",
		"blackstone", "warped_sign"} {
		for _, n := range []int32{578, 735, 754} {
			c := codec(n)
			s := p.Stack(mcdata.ItemID(name), 1)
			own, _ := c.Item(s.ID)
			w := &p.Writer{}
			c.Dialect().WriteSlot(c, w, s)
			got := c.Dialect().ReadSlot(c, &p.Reader{B: w.B})
			if own == 0 || got.ID != s.ID || got.Name != nil {
				t.Error(n, name, own, mcdata.ItemName(got.ID), got.Name)
			}
		}
	}
	if got := mcdata.Show(mcdata.ItemContent, 578, "netherite_sword"); got != "diamond_sword" {
		t.Error(got)
	}
	for _, name := range []string{"netherite_block", "soul_campfire", "crimson_stairs", "polished_blackstone_wall"} {
		s := mcdata.State(name)
		if mcdata.ShowState(735, s) != s || mcdata.ShowState(578, s) == s || codec(578).State(s) == 0 {
			t.Error(name)
		}
	}
	for _, name := range []string{"netherite_block", "chain", "soul_lantern"} {
		if codec(735).State(mcdata.State(name)) == 0 || codec(754).State(mcdata.State(name)) == 0 {
			t.Error(name, "is air")
		}
	}
	for _, name := range []string{"zombified_piglin", "piglin", "hoglin", "strider", "zoglin"} {
		for _, n := range []int32{735, 754} {
			if _, ok := codec(n).EntityType(mcdata.EntityID(name)); !ok {
				t.Error(n, name)
			}
		}
	}
}

func TestSounds(t *testing.T) {
	for _, x := range []struct {
		protocol   int32
		name, want string
	}{
		{754, "entity.zombie_pigman.hurt", "entity.zombified_piglin.hurt"},
		{754, "entity.zombified_piglin.hurt", "entity.zombified_piglin.hurt"},
		{578, "entity.zombified_piglin.hurt", "entity.zombie_pigman.hurt"},
		{754, "music.nether", "music.nether.nether_wastes"},
		{578, "block.netherite_block.step", "block.metal.step"},
	} {
		out, err := codec(x.protocol).Encode(p.StatePlay, &p.Sound{Name: x.name})
		if err != nil || len(out) != 1 || !bytes.Contains(out[0], append([]byte{byte(len(x.want))}, x.want...)) {
			t.Errorf("%d %s: %q %v", x.protocol, x.name, out, err)
		}
	}
}

func TestLogin(t *testing.T) {
	out, err := codec(735).Encode(p.StateLogin, &p.LoginSuccess{UUID: p.UUID{1, 2}, Name: "a"})
	if err != nil || len(out) != 1 || len(out[0]) != 1+16+2 {
		t.Error(out, err)
	}
}

func TestDecode(t *testing.T) {
	for n := range releases {
		c := codec(n)
		decode := func(name string, body ...byte) p.Packet {
			t.Helper()
			id, ok := c.Release().IDs[p.StatePlay].Serverbound[name]
			if !ok {
				t.Fatal(n, "no packet", name)
			}
			pk, err := c.Decode(p.StatePlay, append([]byte{byte(id)}, body...))
			if err != nil {
				t.Fatal(n, name, err)
			}
			return pk
		}
		if _, err := c.Encode(p.StatePlay, &p.Ping{ID: 70000}); err != nil {
			t.Fatal(err)
		}
		if v, ok := decode("transaction", 0, 0, 1, 1).(*p.Pong); !ok || v.ID != 70000 {
			t.Error(n, "pong", v)
		}
		// window 0, slot 36, button 0, action 5, mode 1, empty item
		if k, ok := decode("window_click", 0, 0, 36, 0, 0, 5, 1, 0).(*p.ClickWindow); !ok || k.Slot != 36 || k.Mode != 1 {
			t.Error(n, "click", k)
		}
		if u, ok := decode("use_entity", 7, 1, 1).(*p.UseEntity); !ok || u.Target != 7 || u.Action != p.UseAttack || !u.Sneaking {
			t.Error(n, "attack", u)
		}
		if a, ok := decode("abilities", 2).(*p.ClientAbilities); !ok || !a.Flying {
			t.Error(n, "abilities")
		}
		// Hand, position x=1 y=2 z=3, top face, cursor, not inside.
		body := append([]byte{0, 0, 0, 0, 0x40, 0, 0, 0x30, 2, 1}, make([]byte, 13)...)
		if v, ok := decode("block_place", body...).(*p.PlayerPlace); !ok || v.Pos != (p.BlockPos{X: 1, Y: 2, Z: 3}) {
			t.Error(n, "place", v)
		}
	}
}
