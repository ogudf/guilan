package v763

import (
	"math/rand/v2"
	"testing"

	p "github.com/ogudf/guilan/protocol"
	v110 "github.com/ogudf/guilan/protocol/v110"
)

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
