package v755

import (
	p "github.com/ogudf/guilan/protocol"
	v110 "github.com/ogudf/guilan/protocol/v110"
)

func codec(n int32) *v110.Codec {
	c, _ := p.NewCodec(n)
	return c.(*v110.Codec)
}
