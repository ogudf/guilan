package v4

import (
	"bytes"
	"compress/zlib"
	"sync"

	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
	"github.com/ogudf/guilan/protocol/v47"
)

var zlibPool = sync.Pool{New: func() any { w, _ := zlib.NewWriterLevel(nil, zlib.BestSpeed); return w }}

// chunkPacket writes Chunk Data with body compressed, as these releases have
// no packet compression.
func chunkPacket(c *v110.Codec, x, z int32, mask uint16, body []byte) *p.Writer {
	var b bytes.Buffer
	zw := zlibPool.Get().(*zlib.Writer)
	defer zlibPool.Put(zw)
	zw.Reset(&b)
	zw.Write(body)
	zw.Close()
	w := c.Packet("map_chunk")
	w.I32(x)
	w.I32(z)
	w.Bool(true) // full chunk
	w.U16(mask)
	w.U16(0) // no block needs more than a byte
	w.I32(int32(b.Len()))
	w.Bytes(b.Bytes())
	return w
}

func encodeChunk(c *v110.Codec, chunk *p.ChunkData) ([][]byte, error) {
	col := v47.NewColumn(c, chunk)
	body := make([]byte, 0, len(col.Blocks)*(4096+3*2048)+256)
	for _, s := range col.Blocks {
		for _, v := range s {
			body = append(body, byte(v>>4))
		}
	}
	for _, s := range col.Blocks {
		for i := 0; i < len(s); i += 2 {
			body = append(body, byte(s[i]&15|s[i+1]&15<<4))
		}
	}
	for _, l := range col.Light {
		body = append(body, l[:]...)
	}
	for _, l := range col.Sky {
		body = append(body, l[:]...)
	}
	for range 256 {
		body = append(body, 1) // plains
	}
	out := [][]byte{chunkPacket(c, chunk.X, chunk.Z, col.Mask, body).B}
	for i, e := range col.Entities {
		out = append(out, tileEntity(c, col.EntityPositions[i], col.EntityActions[i], e))
	}
	return out, nil
}
