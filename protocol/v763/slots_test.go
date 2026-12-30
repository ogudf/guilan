package v763

import (
	"math/rand/v2"
	"testing"

	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110/v110test"
)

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
