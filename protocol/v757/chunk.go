package v757

import (
	"maps"
	"math/bits"
	"strings"
	"sync"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
)

const (
	plains     = 1
	sections   = 16        // the dimension is 0..255
	lightAll   = 1<<18 - 1 // the sections plus one below and above
	directBits = 15
)

// Chunks is what the chunk packet of a release numbers on its own.
type Chunks struct {
	Biome      int32 // plains in its registry codec
	TrustEdges bool
	// NoTrustEdges leaves that flag out (1.20).
	NoTrustEdges bool
	// NetworkNBT writes nameless root tags (1.20.2).
	NetworkNBT bool
	// BlockEntities are the block entity types by name.
	BlockEntities map[string]int32
	// Compact is the 1.21.5 form: heightmaps as a list and paletted containers
	// without the length of their data.
	Compact bool
	// FluidCounts puts the number of fluid blocks of each section after that
	// of non air ones (26.1).
	FluidCounts bool
	// ByteMasks writes the light masks as byte arrays (26.3).
	ByteMasks bool
	// DirectBits is the width of a state in a section without palette, which
	// follows the number of states of the release; 0 is 15.
	DirectBits int
}

// blockEntities are the types of 1.18, in registry order.
var blockEntities = func() map[string]int32 {
	m := map[string]int32{}
	for id, name := range strings.Fields(`furnace chest trapped_chest ender_chest jukebox dispenser dropper sign
		mob_spawner piston brewing_stand enchanting_table end_portal beacon skull daylight_detector hopper comparator
		banner structure_block end_gateway command_block shulker_box bed conduit barrel smoker blast_furnace lectern
		bell jigsaw campfire beehive sculk_sensor`) {
		m[name] = int32(id)
	}
	return m
}()

// BlockEntities is a copy of the block entity types of 1.18, for the links
// that number their own.
func BlockEntities() map[string]int32 { return maps.Clone(blockEntities) }

// entityKind is the block entity the client needs to draw a block, "" if none.
func entityKind(n string) string {
	switch {
	case strings.HasSuffix(n, "copper_chest"):
		return "chest"
	case strings.HasSuffix(n, "_shelf"):
		return "shelf"
	case strings.HasSuffix(n, "copper_golem_statue"):
		return "copper_golem_statue"
	case n == "soul_campfire":
		return "campfire"
	case strings.HasSuffix(n, "_bed"):
		return "bed"
	case strings.HasSuffix(n, "_sign"):
		return "sign"
	case strings.HasSuffix(n, "_banner"):
		return "banner"
	case strings.HasSuffix(n, "_head") && n != "piston_head" || strings.HasSuffix(n, "_skull"):
		return "skull"
	case strings.HasSuffix(n, "shulker_box"):
		return "shulker_box"
	}
	switch n {
	case "chest", "ender_chest", "trapped_chest", "bell", "campfire", "beacon", "conduit", "end_portal",
		"end_gateway", "enchanting_table", "lectern":
		return n
	}
	return ""
}

// UseChunks sets the chunk packet of 1.18, its sections and block entities.
// Block Entity Data takes the type from Dialect.BlockEntity where 1.17 had an
// action.
func UseChunks(d *v110.Dialect, o Chunks) {
	// The type of each guilan state, per protocol, plus 1; 0 for none.
	var cache sync.Map
	types := func(protocol int32) []int32 {
		if v, ok := cache.Load(protocol); ok {
			return v.([]int32)
		}
		t := make([]int32, mcdata.States())
		for s := range t {
			shown := mcdata.ShowState(protocol, uint16(s))
			kind := entityKind(mcdata.BlockName(shown))
			if kind == "" {
				kind = entityKind(mcdata.LegacyName(shown))
			}
			// 1.19.3 gave hanging signs a type of their own.
			if _, ok := o.BlockEntities["hanging_sign"]; ok && strings.HasSuffix(mcdata.BlockName(shown), "_hanging_sign") {
				kind = "hanging_sign"
			}
			if id, ok := o.BlockEntities[kind]; ok {
				t[s] = id + 1
			}
		}
		v, _ := cache.LoadOrStore(protocol, t)
		return v.([]int32)
	}

	// The data of the parent says which entity it is; the number changes.
	data := d.BlockEntity
	d.BlockEntity = func(c *v110.Codec, state uint16, pos p.BlockPos) (p.Compound, byte) {
		e, _ := data(c, state, pos)
		if e == nil {
			return nil, 0
		}
		if t := types(c.Protocol()); int(state) < len(t) && t[state] != 0 {
			return e, byte(t[state] - 1)
		}
		name, _ := e["id"].(string)
		id, ok := o.BlockEntities[trim(name)]
		if !ok {
			return nil, 0
		}
		return e, byte(id)
	}
	if o.DirectBits == 0 {
		o.DirectBits = directBits
	}
	var fluids sync.Map // protocol -> []bool by guilan state
	d.Section = func(c *v110.Codec, w *p.Writer, s *p.ChunkSection) {
		var fluid []bool
		if o.FluidCounts {
			v, ok := fluids.Load(c.Protocol())
			if !ok {
				v, _ = fluids.LoadOrStore(c.Protocol(), fluidStates(c.Protocol()))
			}
			fluid = v.([]bool)
		}
		section(c, w, s, o, fluid)
	}
	v110.On(d, p.StatePlay, func(c *v110.Codec, v *p.UpdateLight) ([][]byte, error) {
		w := c.Packet("update_light")
		w.VarInt(v.X)
		w.VarInt(v.Z)
		if !o.NoTrustEdges {
			w.Bool(o.TrustEdges)
		}
		lightData(w, v.Lighting(), o.ByteMasks)
		return v110.One(w)
	})
	v110.On(d, p.StatePlay, func(c *v110.Codec, v *p.ChunkData) ([][]byte, error) {
		return chunk(c, v, o, types(c.Protocol()))
	})
}

// fluidStates tells which guilan states a client of protocol counts as fluid:
// that depends on the block it is shown.
func fluidStates(protocol int32) []bool {
	out := make([]bool, mcdata.States())
	for s := range out {
		shown := mcdata.ShowState(protocol, uint16(s))
		switch mcdata.BlockName(shown) {
		case "water", "lava", "bubble_column", "seagrass", "tall_seagrass", "kelp", "kelp_plant":
			out[s] = true
		default:
			out[s] = mcdata.Property(shown, "waterlogged") == "true"
		}
	}
	return out
}

// section writes the counts and the block container of a section.
func section(c *v110.Codec, w *p.Writer, s *p.ChunkSection, o Chunks, fluid []bool) {
	compact := o.Compact
	w.I16(int16(s.NonAir))
	if fluid != nil {
		n := 0
		for _, b := range s.Blocks {
			if int(b) < len(fluid) && fluid[b] {
				n++
			}
		}
		w.I16(int16(n))
	}
	index := map[uint16]int{}
	var palette []uint16
	states := make([]uint64, len(s.Blocks))
	// Blocks come in runs: each is looked up once.
	var last uint16
	var j int
	for i, b := range s.Blocks {
		if i == 0 || b != last {
			last = b
			shown := uint16(c.State(b))
			var ok bool
			if j, ok = index[shown]; !ok {
				j = len(palette)
				index[shown] = j
				palette = append(palette, shown)
			}
		}
		states[i] = uint64(j)
	}
	if len(palette) == 1 { // single valued: no data
		w.Byte(0)
		w.VarInt(int32(palette[0]))
		if !compact {
			w.VarInt(0)
		}
		return
	}
	size := max(4, bits.Len(uint(len(palette)-1)))
	if size > 8 { // no palette: the states themselves
		size = o.DirectBits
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
	if !compact {
		w.VarInt(int32(len(longs)))
	}
	for _, v := range longs {
		w.I64(v)
	}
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
		for si := sections - 1; si >= 0; si-- {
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

// lightData is the light data after "trust edges".
func lightData(w *p.Writer, l *p.ChunkLight, byteMasks bool) {
	sky, block := l.Masks()
	// Bit sets: sky, block, empty sky and empty block mask.
	for _, mask := range [4]uint32{sky, block, 0, lightAll &^ block} {
		switch {
		case mask == 0:
			w.VarInt(0)
		case byteMasks: // little endian, without trailing zeros
			n := (bits.Len32(mask) + 7) / 8
			w.VarInt(int32(n))
			for i := range n {
				w.Byte(byte(mask >> (8 * i)))
			}
		default:
			w.VarInt(1)
			w.I64(int64(mask))
		}
	}
	w.VarInt(int32(bits.OnesCount32(sky)))
	p.WriteArrays(w, &l.Sky)
	w.VarInt(int32(bits.OnesCount32(block)))
	p.WriteArrays(w, &l.Block)
}

// chunk writes Level Chunk with Light. Every section is sent.
func chunk(c *v110.Codec, v *p.ChunkData, o Chunks, types []int32) ([][]byte, error) {
	d := c.Dialect()
	var data, entities p.Writer
	var empty p.ChunkSection
	count := 0
	for i := range sections {
		s := v.Sections[i]
		if s == nil || s.NonAir == 0 {
			s = &empty
		}
		d.Section(c, &data, s)
		// The biomes of the section: a single one.
		data.Byte(0)
		data.VarInt(o.Biome)
		if !o.Compact {
			data.VarInt(0)
		}
		if s == &empty {
			continue
		}
		for j, b := range s.Blocks {
			if b == 0 || int(b) >= len(types) || types[b] == 0 {
				continue
			}
			pos := p.BlockPos{X: v.X*16 + int32(j&15), Y: int32(i*16 + j>>8), Z: v.Z*16 + int32(j>>4&15)}
			e, _ := d.BlockEntity(c, b, pos)
			entities.Byte(byte(j&15)<<4 | byte(j>>4&15))
			entities.I16(int16(pos.Y))
			entities.VarInt(types[b] - 1)
			if o.NetworkNBT {
				entities.NetworkNBT(e)
			} else {
				entities.NBT(e)
			}
			count++
		}
	}

	w := c.Packet("map_chunk")
	w.I32(v.X)
	w.I32(v.Z)
	list := heightmap(v)
	heights := p.Compound{"MOTION_BLOCKING": list}
	if o.Compact {
		w.VarInt(1)
		w.VarInt(4) // motion blocking
		w.VarInt(int32(len(list)))
		for _, h := range list {
			w.I64(h)
		}
	} else if o.NetworkNBT {
		w.NetworkNBT(heights)
	} else {
		w.NBT(heights)
	}
	w.VarInt(int32(len(data.B)))
	w.Bytes(data.B)
	w.VarInt(int32(count))
	w.Bytes(entities.B)
	if !o.NoTrustEdges {
		w.Bool(o.TrustEdges)
	}
	lightData(w, v.Lighting(), o.ByteMasks)
	return v110.One(w)
}
