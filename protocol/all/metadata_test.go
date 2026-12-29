package all_test

import (
	"reflect"
	"testing"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
)

// The metadata indices of 1.19.4 are the ones of minecraft-data
// (1.19.4/entities.json, metadataKeys).
func TestMetadataIndices1194(t *testing.T) {
	const byteType, varInt, float, name, slot, boolean, pose = 0, 1, 3, 6, 7, 8, 20
	base := []int{0, 2, 3, 4, 5} // flags, name, name visible, silent, no gravity
	for kind, own := range map[p.EntityKind][]int{
		p.KindOther:       {6},
		p.KindPlayer:      {8, 9, 10, 12, 15, 17, 18, 6},
		p.KindLiving:      {8, 9, 10, 12, 6},
		p.KindArmorStand:  {8, 10, 12, 15, 6},
		p.KindItem:        {8, 6},
		p.KindThrown:      {6, 8},
		p.KindArrow:       {8, 6},
		p.KindFishingHook: {8, 6},
		p.KindTNT:         {8, 6},
	} {
		c := chain(t, 762)
		out, err := c.Encode(p.StatePlay, &p.EntityMetadata{EntityID: 1, Kind: kind,
			Meta: p.Metadata{Item: p.Stack(mcdata.ItemID("snowball"), 1)}})
		if err != nil {
			t.Fatal(err)
		}
		r := &p.Reader{B: out[0]}
		r.VarInt()
		r.VarInt()
		var got []int
		for r.Err == nil {
			i := r.Byte()
			if i == 0xff {
				break
			}
			got = append(got, int(i))
			switch kind := r.VarInt(); kind {
			case byteType, boolean:
				r.Byte()
			case varInt, pose:
				r.VarInt()
			case float:
				r.F32()
			case name:
				if r.Bool() {
					r.String(1 << 18)
				}
			case slot:
				c.Dialect().ReadSlot(c, r)
			default:
				t.Fatal("type", kind)
			}
		}
		want := append(append([]int{}, base...), own...)
		if r.Err != nil || !reflect.DeepEqual(got, want) {
			t.Error(kind, got, want, r.Err)
		}
	}
}
