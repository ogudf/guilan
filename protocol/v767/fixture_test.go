package v767

import (
	p "github.com/ogudf/guilan/protocol"
	v110 "github.com/ogudf/guilan/protocol/v110"
)

var releases = map[int32]string{767: "protocol767", 768: "protocol768", 769: "protocol769", 770: "protocol770",
	771: "protocol771", 772: "protocol772", 773: "protocol773", 774: "protocol774"}

func codec(n int32) *v110.Codec {
	c, _ := p.NewCodec(n)
	return c.(*v110.Codec)
}
