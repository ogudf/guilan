package all_test

import (
	"math/rand/v2"
	"testing"

	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110/v110test"
)

// The schema of the serverbound packets of each release of the chain.
var schemas = map[int32]string{
	4: "v4/testdata/1.7", 5: "v4/testdata/1.7", 47: "v47/testdata/1.8",
	107: "v110/testdata/1.9", 108: "v110/testdata/1.9.2", 109: "v110/testdata/1.9.2", 110: "v110/testdata/1.9.4",
	210: "v210/testdata/1.10", 315: "v316/testdata/1.11", 316: "v316/testdata/1.11",
	335: "v340/testdata/1.12", 338: "v340/testdata/1.12.1", 340: "v340/testdata/1.12.2",
	393: "v404/testdata/1.13", 401: "v404/testdata/1.13.1", 404: "v404/testdata/1.13.2",
	477: "v498/testdata/1.14", 480: "v498/testdata/1.14.1", 485: "v498/testdata/1.14.1",
	490: "v498/testdata/1.14.3", 498: "v498/testdata/1.14.4",
	573: "v578/testdata/1.15.2", 575: "v578/testdata/1.15.2", 578: "v578/testdata/1.15.2",
	735: "v754/testdata/1.16.1", 736: "v754/testdata/1.16.1", 751: "v754/testdata/1.16.2",
	753: "v754/testdata/1.16.2", 754: "v754/testdata/1.16.2",
	755: "v755/testdata/protocol755", 756: "v755/testdata/protocol756",
	757: "v757/testdata/protocol757", 758: "v757/testdata/protocol758",
	759: "v759/testdata/protocol759", 760: "v759/testdata/protocol760",
	761: "v759/testdata/protocol761", 762: "v759/testdata/protocol762",
	763: "v763/testdata/protocol763", 764: "v763/testdata/protocol764",
	765: "v763/testdata/protocol765", 766: "v763/testdata/protocol766",
	767: "v767/testdata/protocol767", 768: "v767/testdata/protocol768",
	769: "v767/testdata/protocol769", 770: "v767/testdata/protocol770",
	771: "v767/testdata/protocol771", 772: "v767/testdata/protocol772",
	773: "v767/testdata/protocol773", 774: "v767/testdata/protocol774",
	775: "v775/testdata/protocol775", // no schema of the later ones: see fuzz_test.go
}

// Every play packet the codec reads is read as the schema lays it out: no
// error and nothing left over.
func TestServerboundSchema(t *testing.T) {
	for version, file := range schemas {
		s := v110test.LoadServerbound(t, "../"+file+".json")
		c := chain(t, version)
		for name, id := range c.Release().IDs[p.StatePlay].Serverbound {
			read := c.Dialect().Decoder(p.StatePlay, name)
			// Item components: see the tests of the links.
			if read == nil || version >= 766 && (name == "window_click" || name == "set_creative_slot") {
				continue
			}
			rng := rand.New(rand.NewPCG(1, uint64(id)))
			for range 200 {
				kind := name
				if name == "settings" && version >= 766 {
					kind = "common_settings"
				}
				body, ok := s.Random(t, kind, rng)
				if !ok {
					t.Errorf("%d: %s (%#x) is not in the schema", version, name, id)
					break
				}
				r := &p.Reader{B: body}
				read(c, r)
				// Actions 1.21.6 numbers out of range are refused.
				if name == "entity_action" && version >= 771 && r.Err != nil {
					continue
				}
				if r.Err != nil || len(r.B) != 0 {
					t.Errorf("%d: %s: %x: err=%v, %d bytes left", version, name, body, r.Err, len(r.B))
					break
				}
			}
		}
	}
}
