package v767_test

import (
	"testing"

	p "github.com/ogudf/guilan/protocol"
	_ "github.com/ogudf/guilan/protocol/all"
)

func TestResourcePack(t *testing.T) {
	prompt := p.T("aceite")
	for _, v := range []int32{107, 110, 210, 315, 340, 404, 498, 578, 754, 755, 756, 757, 758, 759, 760, 761, 762, 763, 764, 765, 766, 767, 768, 769, 770, 771, 772, 773, 774, 775, 776, 777, 778, 779} {
		c, ok := p.NewCodec(v)
		if !ok {
			continue
		}
		for _, pk := range []p.Packet{
			&p.ResourcePack{URL: "http://a/b.zip", Hash: "0123456789012345678901234567890123456789", Required: true, Prompt: &prompt},
			&p.ResourcePackRemove{},
		} {
			out, err := c.Encode(p.StatePlay, pk)
			if err != nil {
				t.Fatalf("%d %T: %v", v, pk, err)
			}
			_, send := pk.(*p.ResourcePack)
			if want := send || v >= 765; want != (len(out) == 1) {
				t.Fatalf("%d %T: %d pacotes", v, pk, len(out))
			}
		}
	}
}
