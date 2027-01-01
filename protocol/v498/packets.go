package v498

import (
	"math/bits"

	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
)

// ack is the first protocol with Acknowledge Player Digging.
const ack = 498

// packets sets the packets whose layout changed or that are new.
func packets(d *v110.Dialect) {
	const s = p.StatePlay
	v110.On(d, s, func(c *v110.Codec, v *p.JoinGame) ([][]byte, error) {
		w := c.Packet("login")
		w.I32(v.EntityID)
		w.Byte(byte(v.GameMode))
		w.I32(0) // overworld
		w.Byte(byte(max(0, min(v.MaxPlayers, 255))))
		w.String(levelType(v.Flat))
		w.VarInt(v.ViewDistance)
		w.Bool(false) // reduced debug info
		return v110.One(w)
	})
	v110.On(d, s, func(c *v110.Codec, v *p.Respawn) ([][]byte, error) {
		// The client only drops the old world when the dimension changes, so
		// it goes through the nether and back.
		var out [][]byte
		for _, dimension := range []int32{-1, 0} {
			w := c.Packet("respawn")
			w.I32(dimension)
			w.Byte(byte(v.GameMode))
			w.String(levelType(v.Flat))
			out = append(out, w.B)
		}
		return out, nil
	})
	v110.On(d, s, func(c *v110.Codec, v *p.Difficulty) ([][]byte, error) {
		w := c.Packet("difficulty")
		w.Byte(v.Level)
		w.Bool(false) // locked
		return v110.One(w)
	})
	v110.On(d, s, func(c *v110.Codec, v *p.UpdateViewPosition) ([][]byte, error) {
		w := c.Packet("update_view_position")
		w.VarInt(v.X)
		w.VarInt(v.Z)
		return v110.One(w)
	})
	v110.On(d, s, func(c *v110.Codec, v *p.UpdateViewDistance) ([][]byte, error) {
		w := c.Packet("update_view_distance")
		w.VarInt(v.Distance)
		return v110.One(w)
	})
	v110.On(d, s, openWindow)
	v110.On(d, s, tradeList)

	older := v110.EncoderOf[p.DigAck](d, s)
	v110.On(d, s, func(c *v110.Codec, v *p.DigAck) ([][]byte, error) {
		if c.Protocol() < ack {
			return older(c, v)
		}
		w := c.Packet("acknowledge_player_digging")
		d.WritePosition(w, v.Pos)
		w.VarInt(c.State(v.State))
		w.VarInt(int32(v.Status))
		w.Bool(v.Success)
		return v110.One(w)
	})

	d.Section, d.SectionLight = section, nil
	v110.On(d, s, updateLight)
	chunk := v110.EncoderOf[p.ChunkData](d, s)
	v110.On(d, s, func(c *v110.Codec, v *p.ChunkData) ([][]byte, error) {
		out, err := chunk(c, v)
		if err != nil || len(out) == 0 {
			return out, err
		}
		// The height map goes after the section mask.
		r := &p.Reader{B: out[0]}
		r.VarInt()
		r.I32()
		r.I32()
		r.Bool()
		r.VarInt()
		at := len(out[0]) - len(r.B)
		w := &p.Writer{B: append([]byte(nil), out[0][:at]...)}
		w.NBT(p.Compound{"MOTION_BLOCKING": heightmap(v)})
		w.Bytes(out[0][at:])
		out[0] = w.B

		light := c.Packet("update_light")
		light.VarInt(v.X)
		light.VarInt(v.Z)
		lightData(light, v.Lighting())
		return append([][]byte{light.B}, out...), nil
	})

	d.Read(s, "block_place", func(c *v110.Codec, r *p.Reader) p.Packet {
		b := &p.PlayerPlace{Hand: p.Hand(r.VarInt())}
		b.Pos = d.ReadPosition(r)
		b.Face = p.Face(r.VarInt())
		b.Cursor = d.ReadCursor(r)
		b.Inside = r.Bool() // head inside the block
		return b
	})
}

func levelType(flat bool) string {
	if flat {
		return "flat"
	}
	return "default"
}

// Menus 1.14 numbers like the guilan (1.17) stop at the smithing table, which
// it does not have.
const smithing = p.WindowSmoker - 1

func openWindow(c *v110.Codec, v *p.OpenWindow) ([][]byte, error) {
	kind := int32(v.Type)
	switch {
	case kind == smithing:
		kind = 7 // anvil: the same three slots
	case kind > smithing:
		kind--
	}
	w := c.Packet("open_window")
	w.VarInt(int32(v.WindowID))
	w.VarInt(kind)
	w.String(c.Dialect().Text(v.Title))
	return v110.One(w)
}

// section writes one non-empty chunk section, without light.
func section(c *v110.Codec, w *p.Writer, s *p.ChunkSection) {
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
	w.I16(int16(s.NonAir))
	size := max(4, bits.Len(uint(len(palette)-1)))
	if size > 8 { // no palette: the states themselves
		size = 14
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

// packed packs values of the given width into longs; an entry may span two.
func packed(values []uint64, size int) []int64 {
	out := make([]uint64, (len(values)*size+63)/64)
	for i, v := range values {
		bit := i * size
		out[bit/64] |= v << (bit % 64)
		if bit%64+size > 64 {
			out[bit/64+1] |= v >> (64 - bit%64)
		}
	}
	longs := make([]int64, len(out))
	for i, v := range out {
		longs[i] = int64(v)
	}
	return longs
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

const lightAll = 1<<18 - 1 // 16 sections plus one below and above

// updateLight is the Update Light packet by itself.
func updateLight(c *v110.Codec, v *p.UpdateLight) ([][]byte, error) {
	w := c.Packet("update_light")
	w.VarInt(v.X)
	w.VarInt(v.Z)
	lightData(w, v.Lighting())
	return v110.One(w)
}

// lightData is the Update Light packet after what precedes the masks.
func lightData(w *p.Writer, l *p.ChunkLight) {
	sky, block := l.Masks()
	w.VarInt(int32(sky))
	w.VarInt(int32(block))
	w.VarInt(0) // empty sky mask
	w.VarInt(int32(lightAll &^ block))
	p.WriteArrays(w, &l.Sky)
	p.WriteArrays(w, &l.Block)
}
