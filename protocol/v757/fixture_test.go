package v757

import (
	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	v110 "github.com/ogudf/guilan/protocol/v110"
)

func codec(n int32) *v110.Codec {
	c, _ := p.NewCodec(n)
	return c.(*v110.Codec)
}

func testChunk() *p.ChunkData {
	s := &p.ChunkSection{NonAir: 2}
	s.Blocks[1], s.Blocks[255] = mcdata.State("chest"), mcdata.State("red_bed")
	d := &p.ChunkSection{NonAir: 300}
	for i := range 300 {
		d.Blocks[i] = uint16(i + 1)
	}
	c := &p.ChunkData{X: 3, Z: -2}
	c.Sections[0], c.Sections[2] = s, d
	return c
}
