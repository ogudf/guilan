package v404

import (
	p "github.com/ogudf/guilan/protocol"
	v110 "github.com/ogudf/guilan/protocol/v110"
)

var releases = map[int32]string{393: "1.13", 401: "1.13.1", 404: "1.13.2"}

func codec(n int32) *v110.Codec {
	c, _ := p.NewCodec(n)
	return c.(*v110.Codec)
}
