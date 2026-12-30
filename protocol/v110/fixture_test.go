package v110

import (
	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
)

func stack(name string) p.ItemStack { return p.Stack(mcdata.ItemID(name), 1) }

func codec(n int32) *Codec {
	c, _ := p.NewCodec(n)
	return c.(*Codec)
}
