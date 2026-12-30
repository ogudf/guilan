package world

import (
	"strconv"
	"strings"
	"sync"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

// lightInfo is, per state, the opacity (0, 1 or 15) in the low nibble, the
// emission in the next and above them the faces that stop light: four bits per
// face, one for each quarter of it that the shape covers.
var lightInfo = sync.OnceValue(func() []uint32 {
	out := make([]uint32, mcdata.States())
	for s := range out {
		state := uint16(s)
		name := mcdata.BlockName(state)
		out[s] = uint32(emission(name, state))<<4 | uint32(opacity(name, state))
		if partial(name) {
			out[s] |= faces(mcdata.Collision(state)) << 8
		}
	}
	return out
})

// partial blocks stop light through the faces their shape fills.
func partial(name string) bool {
	switch name {
	case "snow", "farmland", "dirt_path":
		return true
	}
	return strings.HasSuffix(name, "_slab") || strings.HasSuffix(name, "_stairs")
}

// The faces of a cell, each next to its opposite.
const (
	west = iota
	east
	north
	south
	down
	up
)

// faces tells which quarters of each face the boxes cover. Opposite faces
// number their quarters alike.
func faces(shape []mcdata.Box) (out uint32) {
	for _, b := range shape {
		lo, hi := [3]float64{b.MinX, b.MinY, b.MinZ}, [3]float64{b.MaxX, b.MaxY, b.MaxZ}
		for face := range 6 {
			axis := [3]int{0, 2, 1}[face/2]
			if face%2 == 0 && lo[axis] > 0 || face%2 == 1 && hi[axis] < 1 {
				continue
			}
			u, v := (axis+1)%3, (axis+2)%3
			for q := range 4 {
				a, c := float64(q&1)/2, float64(q>>1)/2
				if lo[u] <= a && hi[u] >= a+.5 && lo[v] <= c && hi[v] >= c+.5 {
					out |= 1 << (face*4 + q)
				}
			}
		}
	}
	return out
}

// passes reports whether light goes from a cell through its face to the next:
// together the two faces must leave some quarter open.
func passes(from, to uint32, face int) bool {
	return (from>>(8+face*4)|to>>(8+(face^1)*4))&15 != 15
}

func opacity(name string, state uint16) uint8 {
	switch {
	case name == "water" || name == "lava" || name == "bubble_column" || name == "cobweb" ||
		name == "ice" || name == "frosted_ice" || strings.HasSuffix(name, "_leaves") ||
		mcdata.Property(state, "waterlogged") == "true":
		return 1
	case strings.HasSuffix(name, "glass") || strings.HasSuffix(name, "copper_grate") ||
		name == "barrier" || name == "beacon" || name == "spawner":
		return 0
	}
	if c := mcdata.Collision(state); len(c) == 1 && c[0].MinX <= 0 && c[0].MinY <= 0 && c[0].MinZ <= 0 &&
		c[0].MaxX >= 1 && c[0].MaxY >= 1 && c[0].MaxZ >= 1 {
		return 15
	}
	return 0
}

func emission(name string, state uint16) uint8 {
	lit := mcdata.Property(state, "lit") == "true"
	number := func(key string) uint8 {
		n, _ := strconv.Atoi(mcdata.Property(state, key))
		return uint8(n)
	}
	when := func(on bool, level uint8) uint8 {
		if on {
			return level
		}
		return 0
	}
	switch name {
	case "glowstone", "sea_lantern", "lantern", "jack_o_lantern", "shroomlight", "beacon", "conduit",
		"end_portal", "end_gateway", "fire", "lava", "lava_cauldron":
		return 15
	case "torch", "wall_torch", "end_rod", "copper_torch", "copper_wall_torch":
		return 14
	case "nether_portal":
		return 11
	case "soul_torch", "soul_wall_torch", "soul_lantern", "soul_fire", "crying_obsidian":
		return 10
	case "ender_chest", "enchanting_table", "glow_lichen":
		return 7
	case "sculk_catalyst", "vault":
		return 6
	case "amethyst_cluster":
		return 5
	case "large_amethyst_bud":
		return 4
	case "magma_block":
		return 3
	case "medium_amethyst_bud", "firefly_bush":
		return 2
	case "small_amethyst_bud", "brewing_stand", "brown_mushroom", "dragon_egg", "sculk_sensor":
		return 1
	case "light":
		return number("level")
	case "redstone_lamp", "campfire":
		return when(lit, 15)
	case "soul_campfire":
		return when(lit, 10)
	case "furnace", "smoker", "blast_furnace":
		return when(lit, 13)
	case "redstone_torch", "redstone_wall_torch":
		return when(lit, 7)
	case "redstone_ore", "deepslate_redstone_ore":
		return when(lit, 9)
	case "cave_vines", "cave_vines_plant":
		return when(mcdata.Property(state, "berries") == "true", 14)
	case "respawn_anchor":
		return [5]uint8{0, 3, 7, 11, 15}[min(number("charges"), 4)]
	case "sea_pickle":
		return when(mcdata.Property(state, "waterlogged") == "true", 3+3*number("pickles"))
	}
	switch {
	case strings.HasSuffix(name, "froglight") || strings.HasSuffix(name, "copper_lantern"):
		return 15
	case strings.HasSuffix(name, "candle_cake"):
		return when(lit, 3)
	case strings.HasSuffix(name, "candle"):
		return when(lit, 3*number("candles"))
	case strings.HasSuffix(name, "copper_bulb"):
		switch {
		case strings.Contains(name, "oxidized"):
			return when(lit, 4)
		case strings.Contains(name, "weathered"):
			return when(lit, 8)
		case strings.Contains(name, "exposed"):
			return when(lit, 12)
		}
		return when(lit, 15)
	}
	return 0
}

// The light of a chunk is computed over it and its neighbours: light reaches
// less than a chunk far.
const (
	side  = 48
	layer = side * side
)

type lightBuffer struct {
	info       []uint32
	sky, block []uint8
	queue      [16][]int32
}

var lightBuffers = sync.Pool{New: func() any { return &lightBuffer{} }}

// Light returns the sky and block light of a chunk column, kept until a block
// around it changes it. It is nil, meaning full sky light, where there are no
// blocks in the chunk or next to it.
func (w *World) Light(p ChunkPos) *protocol.ChunkLight {
	if l, ok := w.light[p]; ok {
		return l
	}
	l := w.computeLight(p)
	if w.light == nil {
		w.light = map[ChunkPos]*protocol.ChunkLight{}
	}
	w.light[p] = l
	return l
}

// TakeStaleLight returns and forgets, for a tracked world, the chunks whose
// kept light was dropped since the last call, with what it was.
func (w *World) TakeStaleLight() map[ChunkPos]*protocol.ChunkLight {
	out := w.stale
	w.stale = nil
	return out
}

// forgetLight drops what a change in the chunk at p may have altered.
func (w *World) forgetLight(p ChunkPos) {
	if len(w.light) == 0 {
		return
	}
	for x := int32(-1); x <= 1; x++ {
		for z := int32(-1); z <= 1; z++ {
			k := ChunkPos{p.X + x, p.Z + z}
			old, ok := w.light[k]
			if !ok {
				continue
			}
			delete(w.light, k)
			if _, seen := w.stale[k]; w.track && !seen {
				if w.stale == nil {
					w.stale = map[ChunkPos]*protocol.ChunkLight{}
				}
				w.stale[k] = old
			}
		}
	}
}

func (w *World) computeLight(p ChunkPos) *protocol.ChunkLight {
	var around [9]*chunk
	top := -1
	for i := range around {
		around[i] = w.chunks[ChunkPos{p.X + int32(i%3) - 1, p.Z + int32(i/3) - 1}]
		if c := around[i]; c != nil {
			for y, s := range c.sections {
				if s != nil && s.NonAir > 0 {
					top = max(top, y)
				}
			}
		}
	}
	if top < 0 {
		return nil
	}
	// One section above the highest block takes its block light.
	height := min(Height, (top+2)*16)
	n := layer * height

	b := lightBuffers.Get().(*lightBuffer)
	defer lightBuffers.Put(b)
	if cap(b.info) < n {
		b.info, b.sky, b.block = make([]uint32, n), make([]uint8, n), make([]uint8, n)
	}
	info, sky, block := b.info[:n], b.sky[:n], b.block[:n]
	clear(info)
	clear(sky)
	clear(block)

	table := lightInfo()
	var emitters []int32
	for i, c := range around {
		if c == nil {
			continue
		}
		for si := range height / 16 {
			s := c.sections[si]
			if s == nil || s.NonAir == 0 {
				continue
			}
			for j, state := range s.Blocks {
				if state == 0 {
					continue
				}
				at := (si*16+j>>8)*layer + (i/3*16+j>>4&15)*side + i%3*16 + j&15
				info[at] = table[state]
				if info[at]>>4&15 != 0 {
					emitters = append(emitters, int32(at))
				}
			}
		}
	}

	// Block light spreads from the emitters.
	for _, at := range emitters {
		level := uint8(info[at] >> 4 & 15)
		block[at] = level
		b.queue[level] = append(b.queue[level], at)
	}
	b.spread(block, info)

	// Sky light falls unchanged through clear blocks and spreads from there.
	for column := range layer {
		above := uint32(0) // air
		for at := n - layer + column; at >= 0 && info[at]&15 == 0 && passes(above, info[at], down); at -= layer {
			sky[at] = 15
			above = info[at]
		}
	}
	for at := range n {
		if sky[at] != 15 {
			continue
		}
		x, z := at%side, at/side%side
		if x > 0 && sky[at-1] != 15 || x < side-1 && sky[at+1] != 15 ||
			z > 0 && sky[at-side] != 15 || z < side-1 && sky[at+side] != 15 ||
			at >= layer && sky[at-layer] != 15 {
			b.queue[15] = append(b.queue[15], int32(at))
		}
	}
	b.spread(sky, info)

	out := &protocol.ChunkLight{}
	for i := range out.Sky {
		switch y := i - 1; {
		case y < 0:
			out.Sky[i] = protocol.Dark
		case y*16 >= height:
			out.Sky[i] = protocol.FullSky
		default:
			if out.Sky[i] = pack(sky, y); out.Sky[i] == nil {
				out.Sky[i] = protocol.Dark
			}
			out.Block[i] = pack(block, y)
		}
	}
	return out
}

// spread floods the queued cells, brightest first.
func (b *lightBuffer) spread(light []uint8, info []uint32) {
	n := len(light)
	var level uint8
	visit := func(from, at, face int) {
		opacity := info[at] & 15
		if opacity == 15 || !passes(info[from], info[at], face) {
			return
		}
		if next := int(level) - max(1, int(opacity)); next > int(light[at]) {
			light[at] = uint8(next)
			b.queue[next] = append(b.queue[next], int32(at))
		}
	}
	for level = 15; level > 0; level-- {
		for _, c := range b.queue[level] {
			at := int(c)
			x, z := at%side, at/side%side
			if x > 0 {
				visit(at, at-1, west)
			}
			if x < side-1 {
				visit(at, at+1, east)
			}
			if z > 0 {
				visit(at, at-side, north)
			}
			if z < side-1 {
				visit(at, at+side, south)
			}
			if at >= layer {
				visit(at, at-layer, down)
			}
			if at+layer < n {
				visit(at, at+layer, up)
			}
		}
		b.queue[level] = b.queue[level][:0]
	}
}

// pack takes section y of the middle chunk, sharing the uniform arrays; nil if
// it is all dark.
func pack(light []uint8, y int) *protocol.LightArray {
	var a protocol.LightArray
	var set, all uint8 = 0, 0xff
	for i := range len(a) * 2 {
		v := light[(y*16+i>>8)*layer+(16+i>>4&15)*side+16+i&15]
		a[i/2] |= v << (i % 2 * 4)
		set |= v
		all &= v
	}
	switch {
	case set == 0:
		return nil
	case all == 15:
		return protocol.FullSky
	}
	return &a
}
