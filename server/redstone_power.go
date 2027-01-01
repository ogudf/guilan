package server

import (
	"slices"
	"strings"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

// direction is one of the six sides of a block.
type direction struct {
	name    string
	x, y, z int32
	face    protocol.Face
}

var (
	down  = direction{"down", 0, -1, 0, protocol.FaceBottom}
	up    = direction{"up", 0, 1, 0, protocol.FaceTop}
	north = direction{"north", 0, 0, -1, protocol.FaceNorth}
	south = direction{"south", 0, 0, 1, protocol.FaceSouth}
	west  = direction{"west", -1, 0, 0, protocol.FaceWest}
	east  = direction{"east", 1, 0, 0, protocol.FaceEast}

	// The orders the vanilla game goes through the sides in; they decide the
	// outcome of many circuits.
	directions     = []direction{down, up, north, south, west, east}
	horizontal     = []direction{north, east, south, west}
	neighbourOrder = []direction{west, east, down, up, north, south}
	shapeOrder     = []direction{west, east, north, south, down, up}
)

func (d direction) from(p protocol.BlockPos) protocol.BlockPos { return p.Add(d.x, d.y, d.z) }

func (d direction) opposite() direction {
	switch d.name {
	case "down":
		return up
	case "up":
		return down
	case "north":
		return south
	case "south":
		return north
	case "west":
		return east
	}
	return west
}

// clockwise turns a horizontal direction, seen from above.
func (d direction) clockwise() direction {
	switch d.name {
	case "north":
		return east
	case "east":
		return south
	case "south":
		return west
	}
	return north
}

func (d direction) vertical() bool { return d.y != 0 }

func (d direction) sameAxis(o direction) bool { return d == o || d == o.opposite() }

func directionNamed(name string) direction {
	for _, d := range directions {
		if d.name == name {
			return d
		}
	}
	return north
}

// faceOf is the side in the facing property of s.
func faceOf(s uint16) direction { return directionNamed(mcdata.Property(s, "facing")) }

// connected is the side a lever or button points to, away from its support.
func connected(s uint16) direction {
	switch mcdata.Property(s, "face") {
	case "floor":
		return up
	case "ceiling":
		return down
	}
	return faceOf(s)
}

func isButton(name string) bool { return strings.HasSuffix(name, "_button") }
func isPlate(name string) bool  { return strings.HasSuffix(name, "_pressure_plate") }
func isDoor(name string) bool   { return strings.HasSuffix(name, "_door") }
func isRail(name string) bool   { return name == "rail" || strings.HasSuffix(name, "_rail") }
func isDiode(name string) bool  { return name == "repeater" || name == "comparator" }

func isTorch(name string) bool { return name == "redstone_torch" || name == "redstone_wall_torch" }

func signalSource(name string) bool {
	switch name {
	case "redstone_block", "redstone_wire", "redstone_torch", "redstone_wall_torch", "repeater", "comparator",
		"observer", "lever", "detector_rail", "daylight_detector", "trapped_chest", "tripwire_hook", "target",
		"lectern", "sculk_sensor", "calibrated_sculk_sensor", "jukebox":
		return true
	}
	return isButton(name) || isPlate(name) || strings.HasSuffix(name, "lightning_rod")
}

var fullCube = mcdata.Box{MaxX: 1, MaxY: 1, MaxZ: 1}

// conducts reports a full block that passes power on.
func conducts(s uint16) bool {
	name := mcdata.BlockName(s)
	if name == "soul_sand" || name == "mud" {
		return true
	}
	boxes := mcdata.Collision(s)
	if len(boxes) != 1 || boxes[0] != fullCube {
		return false
	}
	switch name {
	case "glass", "moving_piston", "tnt", "ice", "glowstone", "beacon", "redstone_block", "sea_lantern",
		"frosted_ice", "brittle_ice", "observer", "powder_snow", "tinted_glass", "piston", "sticky_piston":
		return false
	}
	return !strings.HasSuffix(name, "leaves") && !strings.HasSuffix(name, "_stained_glass") &&
		!strings.HasSuffix(name, "copper_grate") && !strings.HasSuffix(name, "copper_bulb")
}

// covers reports that the boxes of s reach the side d over at least the square
// from lo to hi, in block units.
func covers(s uint16, d direction, lo, hi float64) bool {
	const grid = 16
	boxes := mcdata.Collision(s)
	for i := int(lo * grid); i < int(hi*grid); i++ {
		for j := int(lo * grid); j < int(hi*grid); j++ {
			u, v := (float64(i)+.5)/grid, (float64(j)+.5)/grid
			ok := slices.ContainsFunc(boxes, func(b mcdata.Box) bool {
				switch d {
				case up:
					return b.MaxY >= 1 && b.MinY < 1 && u > b.MinX && u < b.MaxX && v > b.MinZ && v < b.MaxZ
				case down:
					return b.MinY <= 0 && u > b.MinX && u < b.MaxX && v > b.MinZ && v < b.MaxZ
				case north:
					return b.MinZ <= 0 && u > b.MinX && u < b.MaxX && v > b.MinY && v < b.MaxY
				case south:
					return b.MaxZ >= 1 && u > b.MinX && u < b.MaxX && v > b.MinY && v < b.MaxY
				case west:
					return b.MinX <= 0 && u > b.MinZ && u < b.MaxZ && v > b.MinY && v < b.MaxY
				}
				return b.MaxX >= 1 && u > b.MinZ && u < b.MaxZ && v > b.MinY && v < b.MaxY
			})
			if !ok {
				return false
			}
		}
	}
	return true
}

// sturdy reports that the side d of the block at p holds things.
func (w *World) sturdy(p protocol.BlockPos, d direction) bool {
	s := w.Block(p)
	return !strings.HasSuffix(mcdata.BlockName(s), "leaves") && covers(s, d, 0, 1)
}

// holdsCenter is enough for torches and plates (fences and walls too).
func (w *World) holdsCenter(p protocol.BlockPos, d direction) bool {
	return covers(w.Block(p), d, 7./16, 9./16)
}

func (w *World) holdsRigid(p protocol.BlockPos) bool {
	return w.sturdy(p, up) || mcdata.BlockName(w.Block(p)) == "hopper"
}

// ownSignal is the power a source has by itself.
func (w *World) ownSignal(p protocol.BlockPos, s uint16, name string) int {
	boolean := func(prop string) int {
		if is(s, prop) {
			return maxPower
		}
		return 0
	}
	switch {
	case name == "redstone_block":
		return maxPower
	case name == "redstone_wire", name == "daylight_detector", name == "target", strings.HasSuffix(name, "sculk_sensor"),
		name == "light_weighted_pressure_plate", name == "heavy_weighted_pressure_plate":
		return prop(s, "power")
	case isTorch(name):
		return boolean("lit")
	case isDiode(name):
		if !is(s, "powered") {
			return 0
		}
		if name == "comparator" {
			return w.redstoneState().outputs[p]
		}
		return maxPower
	case name == "trapped_chest":
		return min(maxPower, w.redstoneState().viewers[p])
	case name == "jukebox":
		return 0
	}
	return boolean("powered")
}

// signal is the power the block at p gives to the neighbour that looks at it
// in direction d.
func (w *World) signal(p protocol.BlockPos, s uint16, d direction) int {
	name := mcdata.BlockName(s)
	if !signalSource(name) {
		return 0
	}
	switch {
	case name == "redstone_wire":
		if w.redstoneState().silent || d == down {
			return 0
		}
		power := prop(s, "power")
		if power == 0 || d != up && mcdata.Property(w.wireState(p, s), d.opposite().name) == "none" {
			return 0
		}
		return power
	case name == "redstone_torch":
		if d == up {
			return 0
		}
	case name == "redstone_wall_torch":
		if faceOf(s) == d {
			return 0
		}
	case isDiode(name) || name == "observer":
		if faceOf(s) != d {
			return 0
		}
	}
	return w.ownSignal(p, s, name)
}

// directSignal is the power that goes through a solid neighbour.
func (w *World) directSignal(p protocol.BlockPos, d direction) int {
	s := w.Block(p)
	name := mcdata.BlockName(s)
	if !signalSource(name) {
		return 0
	}
	switch {
	case name == "redstone_wire" || isDiode(name) || name == "observer":
		return w.signal(p, s, d)
	case isTorch(name):
		if d != down {
			return 0
		}
	case name == "lever" || isButton(name):
		if connected(s) != d {
			return 0
		}
	case isPlate(name) || name == "detector_rail" || name == "trapped_chest" || name == "lectern" ||
		strings.HasSuffix(name, "sculk_sensor"):
		if d != up {
			return 0
		}
	case name == "tripwire_hook" || strings.HasSuffix(name, "lightning_rod"):
		if faceOf(s) != d {
			return 0
		}
	default:
		return 0
	}
	return w.signal(p, s, d)
}

// directSignalTo is the strongest power going into the block at p.
func (w *World) directSignalTo(p protocol.BlockPos) int {
	best := 0
	for _, d := range directions {
		if best = max(best, w.directSignal(d.from(p), d)); best >= maxPower {
			break
		}
	}
	return best
}

// signalAt is the power seen at p by a neighbour looking in direction d.
func (w *World) signalAt(p protocol.BlockPos, d direction) int {
	s := w.Block(p)
	power := w.signal(p, s, d)
	if conducts(s) {
		power = max(power, w.directSignalTo(p))
	}
	return power
}

func (w *World) bestSignal(p protocol.BlockPos) int {
	best := 0
	for _, d := range directions {
		if best = max(best, w.signalAt(d.from(p), d)); best >= maxPower {
			return maxPower
		}
	}
	return best
}

func (w *World) powered(p protocol.BlockPos) bool { return w.bestSignal(p) > 0 }

// controlSignal is what reaches the side of a repeater or comparator.
func (w *World) controlSignal(p protocol.BlockPos, d direction, diodesOnly bool) int {
	s := w.Block(p)
	name := mcdata.BlockName(s)
	switch {
	case diodesOnly:
		if isDiode(name) {
			return w.directSignal(p, d)
		}
		return 0
	case name == "redstone_block":
		return maxPower
	case name == "redstone_wire":
		return prop(s, "power")
	case signalSource(name):
		return w.directSignal(p, d)
	}
	return 0
}

const maxPower = 15
