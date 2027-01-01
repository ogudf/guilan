package v47

import (
	"encoding/binary"

	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
)

// Column is a chunk as these releases lay it out: which sections it has, and
// for each the wire codes (id<<4|meta) and the light.
type Column struct {
	Mask            uint16
	Blocks          [][4096]uint16
	Light, Sky      []p.LightArray
	Entities        []p.Compound // block entities
	EntityPositions []p.BlockPos
	EntityActions   []byte
}

// NewColumn translates a chunk for c. The mask is never empty: a full chunk
// without sections would unload it.
func NewColumn(c *v110.Codec, chunk *p.ChunkData) *Column {
	d := c.Dialect()
	col := &Column{}
	light := chunk.Lighting()
	var empty p.ChunkSection
	for i, s := range chunk.Sections {
		if s == nil || s.NonAir == 0 {
			if light.Block[i+1] == nil && (i > 0 || chunk.Sections != [16]*p.ChunkSection{}) {
				continue
			}
			s = &empty
		}
		col.Mask |= 1 << i
		var codes [4096]uint16
		for j, b := range s.Blocks {
			codes[j] = uint16(c.State(b))
			if b == 0 {
				continue
			}
			pos := p.BlockPos{X: chunk.X*16 + int32(j&15), Y: int32(i*16 + j>>8), Z: chunk.Z*16 + int32(j>>4&15)}
			if e, action := d.BlockEntity(c, b, pos); e != nil {
				col.Entities = append(col.Entities, e)
				col.EntityPositions = append(col.EntityPositions, pos)
				col.EntityActions = append(col.EntityActions, action)
			}
		}
		col.Blocks = append(col.Blocks, codes)
		sky, block := light.Section(i)
		col.Light = append(col.Light, *block)
		col.Sky = append(col.Sky, *sky)
	}
	return col
}

// Data is the body of a full chunk: the blocks as little endian shorts, block
// light, sky light and the biomes.
func (col *Column) data() []byte {
	b := make([]byte, 0, len(col.Blocks)*(8192+4096)+256)
	for _, s := range col.Blocks {
		for _, v := range s {
			b = binary.LittleEndian.AppendUint16(b, v)
		}
	}
	for _, l := range col.Light {
		b = append(b, l[:]...)
	}
	for _, l := range col.Sky {
		b = append(b, l[:]...)
	}
	for range 256 {
		b = append(b, 1) // plains
	}
	return b
}

func encodeChunk(c *v110.Codec, chunk *p.ChunkData) ([][]byte, error) {
	col := NewColumn(c, chunk)
	data := col.data()
	w := c.Packet("map_chunk")
	w.I32(chunk.X)
	w.I32(chunk.Z)
	w.Bool(true) // full chunk
	w.U16(col.Mask)
	w.VarInt(int32(len(data)))
	w.Bytes(data)
	out := [][]byte{w.B}
	for i, e := range col.Entities {
		t := c.Packet("tile_entity_data")
		c.Dialect().WritePosition(t, col.EntityPositions[i])
		t.Byte(col.EntityActions[i])
		t.NBT(e)
		out = append(out, t.B)
	}
	return out, nil
}
