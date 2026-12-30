package v498

import (
	p "github.com/ogudf/guilan/protocol"
	v110 "github.com/ogudf/guilan/protocol/v110"
)

var releases = map[int32]string{477: "1.14", 480: "1.14.1", 485: "1.14.1", 490: "1.14.3", 498: "1.14.4"}

func codec(n int32) *v110.Codec {
	c, _ := p.NewCodec(n)
	return c.(*v110.Codec)
}
