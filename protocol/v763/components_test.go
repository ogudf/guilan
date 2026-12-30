package v763

import (
	"math/rand/v2"
	"reflect"
	"testing"

	p "github.com/ogudf/guilan/protocol"
)

// What the creative inventory sends back keeps what was sent.
func TestItems(t *testing.T) {
	for n := range releases {
		c := codec(n)
		for _, name := range []string{"diamond_sword", "shulker_box", "red_banner", "goat_horn", "player_head"} {
			want := full(name)
			w := &p.Writer{}
			c.Dialect().WriteSlot(c, w, want)
			r := &p.Reader{B: w.B}
			got := c.Dialect().ReadSlot(c, r)
			if r.Err != nil || len(r.B) != 0 || got.ID != want.ID || got.Damage != want.Damage {
				t.Fatal(n, name, got, r.Err, len(r.B))
			}
			for _, key := range []string{"Trim", "map"} {
				if !reflect.DeepEqual(got.Extra[key], want.Extra[key]) {
					t.Errorf("%d: %s: %s: %#v", n, name, key, got.Extra[key])
				}
			}
			be, _ := got.Extra["BlockEntityTag"].(p.Compound)
			sent := want.Extra["BlockEntityTag"].(p.Compound)
			for _, key := range []string{"Base", "Patterns", "Items"} {
				if !reflect.DeepEqual(be[key], sent[key]) {
					t.Errorf("%d: %s: %s: %#v", n, name, key, be[key])
				}
			}
		}
	}
}

// Hostile stacks are read without panicking.
func TestHostileItems(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for n := range releases {
		c := codec(n)
		w := &p.Writer{}
		c.Dialect().WriteSlot(c, w, full("shulker_box"))
		for range 5000 {
			body := append([]byte(nil), w.B...)
			for range 1 + rng.IntN(4) {
				body[rng.IntN(len(body))] = byte(rng.IntN(256))
			}
			c.Dialect().ReadSlot(c, &p.Reader{B: body[:1+rng.IntN(len(body))]})
		}
	}
}
