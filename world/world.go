// Package world stores blocks. It has no goroutines: a World is owned by one
// goroutine (the server.World actor, or a builder before the world is added to
// the server).
package world

import (
	"maps"
	"math"
	"sync"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

// Height is the number of block layers (y 0..255).
const Height = 256

// ChunkPos identifies a 16x16 column.
type ChunkPos struct{ X, Z int32 }

// Of returns the chunk containing a block.
func Of(p protocol.BlockPos) ChunkPos { return ChunkPos{p.X >> 4, p.Z >> 4} }

type chunk struct {
	sections [16]*protocol.ChunkSection
}

// World is a sparse voxel world; absent chunks are air.
type World struct {
	// Spawn is where players appear by default.
	Spawn protocol.Location

	chunks map[ChunkPos]*chunk
	track  bool
	dirty  map[protocol.BlockPos]struct{}
	// watch keeps every change, in order, for TakeUpdates.
	watch   bool
	updates []protocol.BlockPos
	light   map[ChunkPos]*protocol.ChunkLight
	stale   map[ChunkPos]*protocol.ChunkLight
	clone   sync.Mutex // serialises Clone of a shared template
}

// New returns an empty (void) world.
func New() *World { return &World{chunks: map[ChunkPos]*chunk{}} }

// NewFlat is the placeholder world: a floor of the given radius whose top
// block layer is at y (players stand at y+1).
func NewFlat(radius, y int32) *World {
	w := New()
	w.Fill(protocol.BlockPos{X: -radius, Y: y - 2, Z: -radius}, protocol.BlockPos{X: radius, Y: y - 1, Z: radius}, mcdata.State("stone"))
	w.Fill(protocol.BlockPos{X: -radius, Y: y, Z: -radius}, protocol.BlockPos{X: radius, Y: y, Z: radius}, mcdata.State("grass_block"))
	w.Spawn = protocol.At(0.5, float64(y+1), 0.5)
	return w
}

// Block returns the state at p (air outside the world).
func (w *World) Block(p protocol.BlockPos) uint16 {
	if p.Y < 0 || p.Y >= Height {
		return 0
	}
	c := w.chunks[Of(p)]
	if c == nil {
		return 0
	}
	s := c.sections[p.Y>>4]
	if s == nil {
		return 0
	}
	return s.Blocks[(p.Y&15)<<8|(p.Z&15)<<4|p.X&15]
}

// SetBlock changes a block and reports whether anything changed.
func (w *World) SetBlock(p protocol.BlockPos, state uint16) bool {
	if !w.SetSimulated(p, state) {
		return false
	}
	if w.watch {
		w.updates = append(w.updates, p)
	}
	return true
}

// SetSimulated is SetBlock for the simulation of blocks itself: the change is
// left out of TakeUpdates.
func (w *World) SetSimulated(p protocol.BlockPos, state uint16) bool {
	if p.Y < 0 || p.Y >= Height || int(state) >= mcdata.States() {
		return false
	}
	cp := Of(p)
	c := w.chunks[cp]
	if c == nil {
		if state == 0 {
			return false
		}
		c = &chunk{}
		w.chunks[cp] = c
	}
	s := c.sections[p.Y>>4]
	if s == nil {
		if state == 0 {
			return false
		}
		s = &protocol.ChunkSection{}
		c.sections[p.Y>>4] = s
	}
	i := (p.Y&15)<<8 | (p.Z&15)<<4 | p.X&15
	old := s.Blocks[i]
	if old == state {
		return false
	}
	if s.Shared { // copy on write: a packet or clone still reads the old one
		n := *s
		n.Shared = false
		s = &n
		c.sections[p.Y>>4] = s
	}
	s.Blocks[i] = state
	if t := lightInfo(); t[old] != t[state] {
		w.forgetLight(cp)
	}
	if old == 0 {
		s.NonAir++
	}
	if state == 0 {
		s.NonAir--
	}
	if w.track {
		w.dirty[p] = struct{}{}
	}
	return true
}

// Fill sets the inclusive box between a and b.
func (w *World) Fill(a, b protocol.BlockPos, state uint16) {
	for y := min(a.Y, b.Y); y <= max(a.Y, b.Y); y++ {
		for z := min(a.Z, b.Z); z <= max(a.Z, b.Z); z++ {
			for x := min(a.X, b.X); x <= max(a.X, b.X); x++ {
				w.SetBlock(protocol.BlockPos{X: x, Y: y, Z: z}, state)
			}
		}
	}
}

// Snapshot returns an immutable view of a chunk column for sending.
func (w *World) Snapshot(p ChunkPos) *protocol.ChunkData {
	d := &protocol.ChunkData{X: p.X, Z: p.Z}
	if c := w.chunks[p]; c != nil {
		for i, s := range c.sections {
			if s != nil && s.NonAir > 0 {
				if !s.Shared {
					s.Shared = true
				}
				d.Sections[i] = s
			}
		}
	}
	return d
}

// Clone copies the world cheaply (sections are shared until written). Safe to
// call from several goroutines on a template that is no longer modified.
func (w *World) Clone() *World {
	w.clone.Lock()
	defer w.clone.Unlock()
	n := New()
	n.Spawn = w.Spawn
	n.light = maps.Clone(w.light) // the entries are never written
	for p, c := range w.chunks {
		cc := &chunk{}
		for i, s := range c.sections {
			if s != nil {
				if !s.Shared {
					s.Shared = true
				}
				cc.sections[i] = s
			}
		}
		n.chunks[p] = cc
	}
	return n
}

// Track starts recording changes for TakeChanges.
func (w *World) Track() {
	w.track = true
	w.dirty = map[protocol.BlockPos]struct{}{}
}

// TakeChanges returns and forgets the positions changed since the last call.
func (w *World) TakeChanges() []protocol.BlockPos {
	if len(w.dirty) == 0 {
		return nil
	}
	out := make([]protocol.BlockPos, 0, len(w.dirty))
	for p := range w.dirty {
		out = append(out, p)
	}
	clear(w.dirty)
	return out
}

// TakeUpdates returns, in order, the positions changed since the last call,
// for the simulation of blocks; it is apart from TakeChanges. The first call
// starts the recording and returns nothing.
func (w *World) TakeUpdates() []protocol.BlockPos {
	w.watch = true
	out := w.updates
	w.updates = nil
	return out
}

// AABB is an axis aligned box.
type AABB struct{ Min, Max protocol.Vec3 }

// Box builds the hitbox of something standing at pos.
func Box(pos protocol.Vec3, width, height float64) AABB {
	h := width / 2
	return AABB{protocol.Vec3{X: pos.X - h, Y: pos.Y, Z: pos.Z - h}, protocol.Vec3{X: pos.X + h, Y: pos.Y + height, Z: pos.Z + h}}
}

// Intersects reports a positive volume overlap.
func (a AABB) Intersects(b AABB) bool {
	return a.Min.X < b.Max.X && a.Max.X > b.Min.X && a.Min.Y < b.Max.Y && a.Max.Y > b.Min.Y &&
		a.Min.Z < b.Max.Z && a.Max.Z > b.Min.Z
}

// Ray returns the distance at which the ray from o along the unit vector d
// enters the box.
func (a AABB) Ray(o, d protocol.Vec3) (float64, bool) {
	lo, hi := 0.0, math.Inf(1)
	for _, ax := range [3][4]float64{{o.X, d.X, a.Min.X, a.Max.X}, {o.Y, d.Y, a.Min.Y, a.Max.Y}, {o.Z, d.Z, a.Min.Z, a.Max.Z}} {
		if ax[1] == 0 {
			if ax[0] < ax[2] || ax[0] > ax[3] {
				return 0, false
			}
			continue
		}
		t1, t2 := (ax[2]-ax[0])/ax[1], (ax[3]-ax[0])/ax[1]
		lo, hi = max(lo, min(t1, t2)), min(hi, max(t1, t2))
	}
	return lo, lo <= hi
}

// BlockBoxes returns the collision boxes of the block at p in world space.
func (w *World) BlockBoxes(p protocol.BlockPos) []AABB {
	shape := mcdata.Collision(w.Block(p))
	out := make([]AABB, len(shape))
	for i, b := range shape {
		x, y, z := float64(p.X), float64(p.Y), float64(p.Z)
		out[i] = AABB{protocol.Vec3{X: x + b.MinX, Y: y + b.MinY, Z: z + b.MinZ}, protocol.Vec3{X: x + b.MaxX, Y: y + b.MaxY, Z: z + b.MaxZ}}
	}
	return out
}

// maxVolume bounds collision queries against absurd boxes.
const maxVolume = 4096

// Collides reports whether the box overlaps any block collision shape.
func (w *World) Collides(a AABB) bool {
	lo, hi := a.Min.Block(), a.Max.Block()
	lo.Y-- // fences are 1.5 tall
	if int64(hi.X-lo.X+1)*int64(hi.Y-lo.Y+1)*int64(hi.Z-lo.Z+1) > maxVolume {
		return true
	}
	for y := lo.Y; y <= hi.Y; y++ {
		for z := lo.Z; z <= hi.Z; z++ {
			for x := lo.X; x <= hi.X; x++ {
				for _, b := range w.BlockBoxes(protocol.BlockPos{X: x, Y: y, Z: z}) {
					if a.Intersects(b) {
						return true
					}
				}
			}
		}
	}
	return false
}

// Hit is the result of a block raycast.
type Hit struct {
	Pos      protocol.BlockPos
	Face     protocol.Face
	Point    protocol.Vec3
	Distance float64
}

// Raycast finds the first block collision along dir within maxDist (<=256).
func (w *World) Raycast(from, dir protocol.Vec3, maxDist float64) (Hit, bool) {
	dir = dir.Normalize()
	maxDist = min(maxDist, 256)
	var best Hit
	found := false
	seen := map[protocol.BlockPos]bool{}
	for t := 0.0; t <= maxDist+0.25 && !found; t += 0.25 {
		at := from.Add(dir.Mul(t)).Block()
		for _, p := range [2]protocol.BlockPos{at, at.Add(0, -1, 0)} {
			if seen[p] {
				continue
			}
			seen[p] = true
			for _, b := range w.BlockBoxes(p) {
				d, ok := b.Ray(from, dir)
				if ok && d <= maxDist && (!found || d < best.Distance) {
					pt := from.Add(dir.Mul(d))
					best, found = Hit{Pos: p, Face: faceOf(b, pt), Point: pt, Distance: d}, true
				}
			}
		}
	}
	return best, found
}

func faceOf(b AABB, p protocol.Vec3) protocol.Face {
	d := [6]float64{p.Y - b.Min.Y, b.Max.Y - p.Y, p.Z - b.Min.Z, b.Max.Z - p.Z, p.X - b.Min.X, b.Max.X - p.X}
	best := 0
	for i := range d {
		if math.Abs(d[i]) < math.Abs(d[best]) {
			best = i
		}
	}
	return protocol.Face(best)
}
