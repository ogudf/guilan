package edit

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
	_ "github.com/ogudf/guilan/protocol/v755"
)

func TestTransform(t *testing.T) {
	stairs := mcdata.StateWith("oak_stairs", "facing", "north", "shape", "inner_left")
	got := transform{turns: 1}.state(stairs)
	if mcdata.Property(got, "facing") != "east" || mcdata.Property(got, "shape") != "inner_left" {
		t.Error("turned:", mcdata.Spec(got))
	}
	got = transform{mirrorX: true}.state(mcdata.StateWith("oak_stairs", "facing", "east", "shape", "inner_left"))
	if mcdata.Property(got, "facing") != "west" || mcdata.Property(got, "shape") != "inner_right" {
		t.Error("mirrored:", mcdata.Spec(got))
	}
	for name, props := range map[string][2]string{"oak_log": {"axis", "x"}, "oak_fence": {"east", "true"}, "rail": {"shape", "north_east"}} {
		s := mcdata.StateWith(name, props[0], props[1])
		four := s
		for range 4 {
			four = transform{turns: 1}.state(four)
		}
		if four != s || (transform{turns: 1}).state(s) == s {
			t.Error("rotation of", mcdata.Spec(s))
		}
	}
	// Four quarter turns of a clip give it back.
	cl := &clip{offset: pos{X: 1, Y: 0, Z: 2}, sx: 3, sy: 2, sz: 1, states: []uint16{1, 0, 0, 0, 0, stairs}}
	r := cl
	for range 4 {
		r = r.apply(transform{turns: 1})
	}
	if r.offset != cl.offset || r.sx != 3 || r.states[5] != stairs || r.states[0] != 1 {
		t.Errorf("clip %+v", r)
	}
}
