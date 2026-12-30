package v755

import (
	"math/bits"

	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
)

// Plains, and the sections of a chunk plus one below and above.
const (
	plains   = 1
	lightAll = 1<<18 - 1
)

// updateLight is the Update Light packet by itself.
func updateLight(c *v110.Codec, v *p.UpdateLight) ([][]byte, error) {
	w := c.Packet("update_light")
	w.VarInt(v.X)
	w.VarInt(v.Z)
	lightData(w, v.Lighting())
	return v110.One(w)
}

// lightData is the Update Light packet after the chunk position.
func lightData(w *p.Writer, l *p.ChunkLight) {
	w.Bool(true) // trust edges
	sky, block := l.Masks()
	// Bit sets: sky, block, empty sky and empty block mask.
	for _, mask := range [4]uint32{sky, block, 0, lightAll &^ block} {
		if mask == 0 {
			w.VarInt(0)
			continue
		}
		w.VarInt(1)
		w.I64(int64(mask))
	}
	w.VarInt(int32(bits.OnesCount32(sky)))
	p.WriteArrays(w, &l.Sky)
	w.VarInt(int32(bits.OnesCount32(block)))
	p.WriteArrays(w, &l.Block)
}

// packed packs values of the given width into longs, no entry spanning two.
func packed(values []uint64, size int) []int64 {
	per := 64 / size
	out := make([]int64, (len(values)+per-1)/per)
	for i, v := range values {
		out[i/per] |= int64(v << (i % per * size))
	}
	return out
}

// heightmap is the first free y above the highest non-air block of each column.
func heightmap(chunk *p.ChunkData) []int64 {
	heights := make([]uint64, 256)
	for i := range heights {
	column:
		for si := 15; si >= 0; si-- {
			s := chunk.Sections[si]
			if s == nil || s.NonAir == 0 {
				continue
			}
			for y := 15; y >= 0; y-- {
				if s.Blocks[y<<8|i] != 0 {
					heights[i] = uint64(si*16 + y + 1)
					break column
				}
			}
		}
	}
	return packed(heights, 9)
}

// section writes one non-empty chunk section, the one of 1.16 with the wider
// states of 1.17.
func section(c *v110.Codec, w *p.Writer, s *p.ChunkSection) {
	w.I16(int16(s.NonAir))
	index := map[uint16]int{}
	var palette []uint16
	states := make([]uint64, len(s.Blocks))
	for i, b := range s.Blocks {
		b := uint16(c.State(b))
		j, ok := index[b]
		if !ok {
			j = len(palette)
			index[b] = j
			palette = append(palette, b)
		}
		states[i] = uint64(j)
	}
	size := max(4, bits.Len(uint(len(palette)-1)))
	if size > 8 { // no palette: the states themselves
		size = 15
		for i, v := range states {
			states[i] = uint64(palette[v])
		}
		w.Byte(byte(size))
	} else {
		w.Byte(byte(size))
		w.VarInt(int32(len(palette)))
		for _, b := range palette {
			w.VarInt(int32(b))
		}
	}
	longs := packed(states, size)
	w.VarInt(int32(len(longs)))
	for _, v := range longs {
		w.I64(v)
	}
}

// chunk writes Update Light and then Level Chunk.
func chunk(c *v110.Codec, v *p.ChunkData) ([][]byte, error) {
	d := c.Dialect()
	var data p.Writer
	var mask int64
	var entities []p.Compound
	for i, s := range v.Sections {
		if s == nil || s.NonAir == 0 {
			continue
		}
		mask |= 1 << i
		d.Section(c, &data, s)
		for j, b := range s.Blocks {
			if b == 0 {
				continue
			}
			pos := p.BlockPos{X: v.X*16 + int32(j&15), Y: int32(i*16 + j>>8), Z: v.Z*16 + int32(j>>4&15)}
			if e, _ := d.BlockEntity(c, b, pos); e != nil {
				entities = append(entities, e)
			}
		}
	}

	w := c.Packet("map_chunk")
	w.I32(v.X)
	w.I32(v.Z)
	if mask == 0 {
		w.VarInt(0)
	} else {
		w.VarInt(1)
		w.I64(mask)
	}
	w.NBT(p.Compound{"MOTION_BLOCKING": heightmap(v)})
	w.VarInt(1024)
	for range 1024 {
		w.VarInt(plains)
	}
	w.VarInt(int32(len(data.B)))
	w.Bytes(data.B)
	w.VarInt(int32(len(entities)))
	for _, e := range entities {
		w.NBT(e)
	}

	light := c.Packet("update_light")
	light.VarInt(v.X)
	light.VarInt(v.Z)
	lightData(light, v.Lighting())
	return [][]byte{light.B, w.B}, nil
}
