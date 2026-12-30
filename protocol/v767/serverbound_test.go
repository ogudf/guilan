package v767

import (
	"math/rand/v2"
	"testing"

	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110/v110test"
)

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
