package items

import (
	"cmp"
	"slices"
	"strconv"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

// FluidWorld is the world a Fluids simulation writes to.
type FluidWorld interface {
	Block(protocol.BlockPos) uint16
	SetBlock(protocol.BlockPos, uint16) bool
}

// Fluids runs water and lava poured by players, one per match. It only writes
// where Allow permits and remembers its blocks, so the map is never changed
// and nothing leaves the allowed area. Not safe for concurrent use.
type Fluids struct {
	World FluidWorld
	// Allow reports a position inside the allowed area that may be written.
	Allow func(protocol.BlockPos) bool
	// Changed is called after each write.
	Changed func(protocol.BlockPos)

	tick  int
	due   map[protocol.BlockPos]int
	owned map[protocol.BlockPos]bool
}

var flowSides = []protocol.BlockPos{{X: 1}, {X: -1}, {Z: 1}, {Z: -1}}

var around = append([]protocol.BlockPos{{}, {Y: 1}, {Y: -1}}, flowSides...)

func fluidAt(s uint16) (name string, level int) {
	n := mcdata.BlockName(s)
	if n != "water" && n != "lava" {
		return "", 0
	}
	l, _ := strconv.Atoi(mcdata.Property(s, "level"))
	return n, l
}

func delay(name string) int {
	if name == "lava" {
		return 30
	}
	return 5
}

func (f *Fluids) set(p protocol.BlockPos, s uint16) {
	if f.World.Block(p) == s {
		return
	}
	f.World.SetBlock(p, s)
	if f.owned == nil {
		f.owned = map[protocol.BlockPos]bool{}
	}
	if s == 0 {
		delete(f.owned, p)
	} else {
		f.owned[p] = true
	}
	if f.Changed != nil {
		f.Changed(p)
	}
	f.Update(p)
}

// Owns reports a block written by the simulation (breakable and blastable).
func (f *Fluids) Owns(p protocol.BlockPos) bool { return f.owned[p] }

// Update schedules the fluids around a changed block.
func (f *Fluids) Update(p protocol.BlockPos) {
	if f.due == nil {
		f.due = map[protocol.BlockPos]int{}
	}
	for _, d := range around {
		q := shift(p, d)
		if n, _ := fluidAt(f.World.Block(q)); n != "" && f.owned[q] {
			if _, ok := f.due[q]; !ok {
				f.due[q] = f.tick + delay(n)
			}
		}
	}
}

// Pour empties a bucket of "water", "lava" or "powder_snow" at p.
func (f *Fluids) Pour(p protocol.BlockPos, fluid string) bool {
	state, ok := mcdata.LookupState(fluid)
	if !ok || !Replaceable(f.World.Block(p)) || !f.Allow(p) {
		return false
	}
	f.set(p, state)
	return true
}

// Fill takes a source block placed by a player into a bucket.
func (f *Fluids) Fill(p protocol.BlockPos) (string, bool) {
	s := f.World.Block(p)
	n := mcdata.BlockName(s)
	_, l := fluidAt(s)
	if n != "water" && n != "lava" && n != "powder_snow" || l != 0 || !f.owned[p] {
		return "", false
	}
	f.set(p, 0)
	return n, true
}

// Tick advances the flow by one game tick.
func (f *Fluids) Tick() {
	f.tick++
	var now []protocol.BlockPos
	for p, t := range f.due {
		if t <= f.tick {
			now = append(now, p)
			delete(f.due, p)
		}
	}
	slices.SortFunc(now, func(a, b protocol.BlockPos) int {
		return cmp.Or(cmp.Compare(a.Y, b.Y), cmp.Compare(a.X, b.X), cmp.Compare(a.Z, b.Z))
	})
	for _, p := range now {
		f.flow(p)
	}
}

// flows reports whether a fluid may occupy p (air or a weaker flow of itself).
func (f *Fluids) flows(p protocol.BlockPos, name string, level int) bool {
	s := f.World.Block(p)
	n, l := fluidAt(s)
	if n == name {
		return f.owned[p] && l != 0 && l < 8 && l > level
	}
	return n == "" && Replaceable(s) && f.Allow(p)
}

func (f *Fluids) flow(p protocol.BlockPos) {
	s := f.World.Block(p)
	name, level := fluidAt(s)
	if name == "" || !f.owned[p] {
		return
	}
	step := 1
	if name == "lava" {
		step = 2
		for _, d := range append([]protocol.BlockPos{{Y: 1}}, flowSides...) {
			if n, _ := fluidAt(f.World.Block(shift(p, d))); n == "water" {
				if level == 0 {
					f.set(p, mcdata.State("obsidian"))
				} else {
					f.set(p, mcdata.State("cobblestone"))
				}
				return
			}
		}
	}
	down := shift(p, protocol.BlockPos{Y: -1})
	if level != 0 {
		// Recompute from the feeders: fluid above, or the strongest side.
		next, sources, falling := 16, 0, false
		if n, _ := fluidAt(f.World.Block(shift(p, protocol.BlockPos{Y: 1}))); n == name {
			next, falling = 8, true
		} else {
			for _, d := range flowSides {
				n, l := fluidAt(f.World.Block(shift(p, d)))
				if n != name {
					continue
				}
				if l == 0 {
					sources++
				}
				if l >= 8 {
					l = 0
				}
				next = min(next, l+step)
			}
		}
		below := f.World.Block(down)
		bn, bl := fluidAt(below)
		if name == "water" && sources >= 2 && (len(mcdata.Collision(below)) > 0 || bn == name && bl == 0) {
			next = 0
		} else if !falling && next > 7 {
			f.set(p, 0)
			return
		}
		if next != level {
			f.set(p, mcdata.With(s, "level", strconv.Itoa(next)))
			return
		}
	}
	if f.flows(down, name, 0) {
		f.set(down, mcdata.StateWith(name, "level", "8"))
		if level != 0 {
			return
		}
	} else if n, _ := fluidAt(f.World.Block(down)); n == name && level != 0 {
		return
	}
	spread := level
	if level >= 8 {
		spread = 0
	}
	if spread += step; spread > 7 {
		return
	}
	for _, d := range flowSides {
		if q := shift(p, d); f.flows(q, name, spread) {
			f.set(q, mcdata.StateWith(name, "level", strconv.Itoa(spread)))
		}
	}
}
