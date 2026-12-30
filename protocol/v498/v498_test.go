package v498

import (
	"slices"
	"testing"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
)

// The stone_slab an older client has is the smooth one.
func TestOldStoneSlab(t *testing.T) {
	smooth := mcdata.ItemID("smooth_stone_slab")
	for _, n := range []int32{340, 404} {
		c := codec(n)
		w := &p.Writer{}
		c.Dialect().WriteSlot(c, w, p.Stack(smooth, 1))
		if got := c.Dialect().ReadSlot(c, &p.Reader{B: w.B}); got.ID != smooth || len(w.B) > 8 {
			t.Error(n, mcdata.ItemName(got.ID), len(w.B))
		}
	}
}

// The pose and the bed of a sleeper shift the later metadata.
func TestMetadataLayout(t *testing.T) {
	m := New().Meta
	got := []int{m.NoGravity, m.HandState, m.Arrows, m.Mob, m.Absorption, m.SkinParts, m.MainHand, m.StandFlags, m.Item}
	if want := []int{5, 7, 11, 13, 13, 15, 16, 13, 7}; !slices.Equal(got, want) {
		t.Error(got)
	}
}
