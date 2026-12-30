package v404

import (
	"testing"

	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110/v110test"
)

func TestSchema(t *testing.T) {
	v110test.Schema(t, releases, &p.UpdateTags{}, &p.DeclareCommands{Commands: []string{"kit", "spawn"}},
		&p.StopSound{}, &p.StopSound{Name: "entity.arrow.hit"},
		&p.Particles{Name: "dust_color_transition", Count: 1})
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
