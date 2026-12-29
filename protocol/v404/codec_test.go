package v404

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
	"github.com/ogudf/guilan/protocol/v110/v110test"
)

var releases = map[int32]string{393: "1.13", 401: "1.13.1", 404: "1.13.2"}

func codec(n int32) *v110.Codec {
	c, _ := p.NewCodec(n)
	return c.(*v110.Codec)
}

func TestSchema(t *testing.T) {
	v110test.Schema(t, releases, &p.UpdateTags{}, &p.DeclareCommands{Commands: []string{"kit", "spawn"}},
		&p.StopSound{}, &p.StopSound{Name: "entity.arrow.hit"},
		&p.Particles{Name: "dust_color_transition", Count: 1})
}

// Every item comes back as itself, lookalikes included, in both slot formats.
func TestSlotRoundTrip(t *testing.T) {
	for n := range releases {
		c := codec(n)
		for _, name := range []string{"stone", "iron_sword", "trident", "netherite_sword", "netherite_block",
			"stripped_oak_wood", "tube_coral", "purple_bed", "crossbow"} {
			s := p.Stack(mcdata.ItemID(name), 1)
			s.Enchants = []p.Enchant{{ID: "sharpness", Level: 2}}
			if mcdata.MaxStack(s.ID) == 1 {
				s.Damage = 7
			}
			w := &p.Writer{}
			c.Dialect().WriteSlot(c, w, s)
			r := &p.Reader{B: w.B}
			got := c.Dialect().ReadSlot(c, r)
			if r.Err != nil || len(r.B) != 0 || got.ID != s.ID || got.Damage != s.Damage || got.Name != nil ||
				len(got.Enchants) != 1 {
				t.Errorf("%d: %s: %s %+v %v", n, name, mcdata.ItemName(got.ID), got, r.Err)
			}
		}
	}
}

// 1.13 has its content; 1.12 is shown what it has.
func TestContent(t *testing.T) {
	for _, name := range []string{"blue_ice", "stripped_oak_log", "tube_coral_block", "prismarine_stairs"} {
		s := mcdata.State(name)
		if codec(404).State(s) == 0 || mcdata.ShowState(340, s) == s {
			t.Error(name)
		}
	}
	for name, want := range map[string]string{"trident": "iron_sword", "stripped_oak_wood": "oak_log"} {
		if got := mcdata.Show(mcdata.ItemContent, 340, name); got != want {
			t.Error(name, got)
		}
	}
	// The block state of the client is its own, not the legacy code.
	if a, b := codec(393).State(mcdata.State("stone")), codec(404).State(mcdata.State("stone")); a != 1 || b != 1 {
		t.Error("stone", a, b)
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
		if v, ok := decode("tab_complete", 5, 2, '/', 'k').(*p.TabCompleteRequest); !ok || v.Transaction != 5 || v.Text != "/k" {
			t.Error(n, "tab", v)
		}
		if v, ok := decode("custom_payload", 1, 'a', 'b').(*p.PluginMessage); !ok || v.Channel != "a" {
			t.Error(n, "plugin", v)
		}
		if _, err := c.Encode(p.StatePlay, &p.Ping{ID: 70000}); err != nil {
			t.Fatal(err)
		}
		if v, ok := decode("transaction", 0, 0, 1, 1).(*p.Pong); !ok || v.ID != 70000 {
			t.Error(n, "pong", v)
		}
		// Position x=1 y=2 z=3, top face, main hand, cursor.
		pos := []byte{0, 0, 0, 0x40, 0x08, 0, 0, 3}
		body := append(append(pos, 1, 0), make([]byte, 12)...)
		if v, ok := decode("block_place", body...).(*p.PlayerPlace); !ok || v.Pos != (p.BlockPos{X: 1, Y: 2, Z: 3}) {
			t.Error(n, "place", v)
		}
	}
}
