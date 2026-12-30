package v759

import (
	"testing"

	p "github.com/ogudf/guilan/protocol"
	v110 "github.com/ogudf/guilan/protocol/v110"
)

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

func TestServerbound(t *testing.T) {
	for n := range releases {
		c := codec(n)
		cmd := decode(t, c, p.StatePlay, "chat_command", func(w *p.Writer) { w.String("spawn x"); w.I64(1) })
		if cmd.(*p.ChatMessage).Message != "/spawn x" {
			t.Fatal(cmd)
		}
		dig := decode(t, c, p.StatePlay, "block_dig", func(w *p.Writer) {
			w.VarInt(2)
			w.Position(p.BlockPos{Y: 64})
			w.I8(1)
			w.VarInt(9)
		})
		if dig.(*p.PlayerDig).Status != p.DigFinish {
			t.Fatal(dig)
		}
		// The block update carries the acknowledgement of sequence 9, once.
		out, _ := c.Encode(p.StatePlay, &p.BlockChange{State: 1})
		if len(out) != 2 || out[1][len(out[1])-1] != 9 {
			t.Fatalf("%d ack: %x", n, out)
		}
		if out, _ = c.Encode(p.StatePlay, &p.BlockChange{State: 1}); len(out) != 1 {
			t.Fatal(n, "acknowledged twice")
		}
		login := decode(t, c, p.StateLogin, "login_start", func(w *p.Writer) {
			w.String("Steve")
			if n <= release1192 {
				w.Bool(false)
			}
			if n >= release1192 {
				w.Bool(true)
				w.UUID(p.OfflineUUID("Steve"))
			}
		}).(*p.LoginStart)
		if login.Name != "Steve" || (login.UUID == p.UUID{}) != (n == release119) {
			t.Fatal(n, login)
		}
	}
}
