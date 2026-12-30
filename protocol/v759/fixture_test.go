package v759

import (
	p "github.com/ogudf/guilan/protocol"
	v110 "github.com/ogudf/guilan/protocol/v110"
)

var releases = map[int32]string{759: "protocol759", 760: "protocol760", 761: "protocol761", 762: "protocol762"}

func codec(n int32) *v110.Codec {
	c, _ := p.NewCodec(n)
	return c.(*v110.Codec)
}
