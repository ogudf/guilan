package v110

import (
	"math/bits"
	"strconv"
	"strings"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
)

// colors are the dye colors, in wool order.
var colors = []string{"white", "orange", "magenta", "light_blue", "yellow", "lime", "pink", "gray",
	"light_gray", "cyan", "purple", "blue", "brown", "green", "red", "black"}

// Skull types of the block entity.
var skulls = map[string]int8{"skeleton": 0, "wither_skeleton": 1, "zombie": 2, "player": 3, "creeper": 4, "dragon": 5}

// blockEntity is the banner color or skull a state needs.
func blockEntity(c *Codec, state uint16, pos p.BlockPos) (p.Compound, byte) {
	state = mcdata.Legacy(mcdata.ShowState(c.rel.Protocol, state))
	n := mcdata.BlockName(state)
	at := func(kind string) p.Compound {
		return p.Compound{"id": c.rel.d.BlockEntityIDs[kind], "x": pos.X, "y": pos.Y, "z": pos.Z}
	}
	for _, suffix := range []string{"_wall_banner", "_banner"} {
		name, ok := strings.CutSuffix(n, suffix)
		for i, v := range colors {
			if ok && v == name {
				e := at("banner")
				e["Base"] = 15 - int32(i) // dye numbering
				return e, 6
			}
		}
	}
	kind := strings.TrimSuffix(strings.TrimSuffix(strings.TrimSuffix(n, "_skull"), "_head"), "_wall")
	if v, ok := skulls[kind]; ok && kind != n {
		rotation, _ := strconv.Atoi(mcdata.Property(state, "rotation"))
		e := at("skull")
		e["SkullType"], e["Rot"] = v, int8(rotation)
		return e, 4
	}
	return nil, 0
}

// section writes one non-empty chunk section.
func section(c *Codec, w *p.Writer, s *p.ChunkSection) {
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
		size = 13
		for i, v := range states {
			states[i] = uint64(palette[v])
		}
		w.Byte(13)
		w.VarInt(0)
	} else {
		w.Byte(byte(size))
		w.VarInt(int32(len(palette)))
		for _, b := range palette {
			w.VarInt(int32(b))
		}
	}
	longs := make([]uint64, (len(states)*size+63)/64) // entries span longs
	for i, v := range states {
		bit := i * size
		longs[bit/64] |= v << (bit % 64)
		if bit%64+size > 64 {
			longs[bit/64+1] |= v >> (64 - bit%64)
		}
	}
	w.VarInt(int32(len(longs)))
	for _, v := range longs {
		w.I64(int64(v))
	}
}

func biomes(_ *Codec, w *p.Writer) {
	for range 256 {
		w.Byte(1) // plains
	}
}

func encodeChunk(c *Codec, chunk *p.ChunkData) ([][]byte, error) {
	d := c.rel.d
	var body p.Writer
	var mask int32
	var entities []p.Compound
	var later [][]byte
	var empty p.ChunkSection
	light := chunk.Lighting()
	for i, s := range chunk.Sections {
		if s == nil || s.NonAir == 0 {
			// Where light travels in the sections, a lit one goes even if empty.
			if d.SectionLight == nil || light.Block[i+1] == nil {
				continue
			}
			s = &empty
		}
		mask |= 1 << i
		d.Section(c, &body, s)
		if d.SectionLight != nil {
			d.SectionLight(&body, light, i)
		}
		for j, b := range s.Blocks {
			if b == 0 {
				continue
			}
			pos := p.BlockPos{X: chunk.X*16 + int32(j&15), Y: int32(i*16 + j>>8), Z: chunk.Z*16 + int32(j>>4&15)}
			e, action := d.BlockEntity(c, b, pos)
			switch {
			case e == nil:
			case c.rel.NoChunkEntities:
				later = append(later, c.tileEntity(pos, action, e))
			default:
				entities = append(entities, e)
			}
		}
	}
	d.Biomes(c, &body)
	w := c.Packet("map_chunk")
	w.I32(chunk.X)
	w.I32(chunk.Z)
	w.Bool(true) // full chunk
	w.VarInt(mask)
	w.VarInt(int32(len(body.B)))
	w.Bytes(body.B)
	if !c.rel.NoChunkEntities {
		w.VarInt(int32(len(entities)))
		for _, e := range entities {
			w.NBT(e)
		}
	}
	return append([][]byte{w.B}, later...), nil
}

// sectionLight follows a section until 1.14: block light, then sky light.
func sectionLight(w *p.Writer, l *p.ChunkLight, i int) {
	sky, block := l.Section(i)
	w.Bytes(block[:])
	w.Bytes(sky[:])
}
