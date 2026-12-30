package items

import (
	_ "embed"
	"math"
	"strings"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

//go:embed blocktags.txt
var tagData string

// block name -> tag set, from the 1.17.1 data tags.
var blockTags = map[string]map[string]bool{}

var _ = func() bool {
	for _, line := range strings.Split(tagData, "\n") {
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		for _, b := range f[1:] {
			if blockTags[b] == nil {
				blockTags[b] = map[string]bool{}
			}
			blockTags[b][f[0]] = true
		}
	}
	return true
}()

var tiers = map[string]struct {
	speed float64
	level int
}{"wooden": {2, 0}, "stone": {4, 1}, "copper": {5, 1}, "iron": {6, 2}, "diamond": {8, 3}, "netherite": {9, 3}, "golden": {12, 0}}

// BreakTicks is how long a block takes to break with a tool (without water,
// airborne or haste penalties). -1 means unbreakable.
func BreakTicks(state uint16, tool protocol.ItemStack) int {
	block, name := mcdata.BlockName(state), Name(tool)
	h := mcdata.Hardness(state)
	if h < 0 {
		return -1
	}
	mat, kind, _ := strings.Cut(name, "_")
	tags := blockTags[mcdata.LegacyName(state)] // newer blocks mine like their stand-in
	speed := 1.0
	tier, isTool := tiers[mat]
	correct := isTool && tags[kind]
	if correct {
		speed = tier.speed
		if l := Level(tool, "efficiency"); l > 0 {
			speed += float64(l*l + 1)
		}
	}
	switch {
	case name == "shears" && block == "cobweb", kind == "sword" && block == "cobweb":
		speed = 15
	case name == "shears" && strings.HasSuffix(block, "_wool"):
		speed = 5
	}
	if l := Level(tool, "efficiency"); name == "shears" && speed > 1 && l > 0 {
		speed += float64(l*l + 1)
	}
	need := 0
	switch {
	case tags["needs_diamond_tool"]:
		need = 3
	case tags["needs_iron_tool"]:
		need = 2
	case tags["needs_stone_tool"]:
		need = 1
	}
	harvest := !tags["pickaxe"] || correct && tier.level >= need
	if block == "cobweb" {
		harvest = name == "shears" || kind == "sword"
	}
	div := 100.0
	if harvest {
		div = 30
	}
	return int(math.Ceil(h*div/speed - 1e-9))
}

// Harvests reports whether breaking the block with the tool yields it.
func Harvests(state uint16, tool protocol.ItemStack) bool {
	mat, kind, _ := strings.Cut(Name(tool), "_")
	block := mcdata.BlockName(state)
	tags := blockTags[mcdata.LegacyName(state)]
	if block == "cobweb" {
		return mat == "shears" || kind == "sword"
	}
	if !tags["pickaxe"] {
		return true
	}
	tier, isTool := tiers[mat]
	need := 0
	switch {
	case tags["needs_diamond_tool"]:
		need = 3
	case tags["needs_iron_tool"]:
		need = 2
	case tags["needs_stone_tool"]:
		need = 1
	}
	return isTool && tags[kind] && tier.level >= need
}

// Broken is the state left when a player block breaks: ice over something
// turns into water.
func Broken(g Grid, pos protocol.BlockPos, tool protocol.ItemStack) uint16 {
	if mcdata.BlockName(g.Block(pos)) == "ice" && Level(tool, "silk_touch") == 0 && g.Block(shift(pos, protocol.BlockPos{Y: -1})) != 0 {
		return mcdata.State("water")
	}
	return 0
}

// BlockOf is the default state of the block a stack places.
func BlockOf(it protocol.ItemStack) (uint16, bool) {
	n := Name(it)
	if n == "" {
		return 0, false
	}
	return mcdata.LookupState(n)
}

// PlaceContext is the click that places a block.
type PlaceContext struct {
	Against protocol.BlockPos // clicked block
	Face    protocol.Face
	Yaw     float32
}

// BlockSet is one block to write.
type BlockSet struct {
	Pos   protocol.BlockPos
	State uint16
}

var horizontal = []string{"south", "west", "north", "east"}

var faceNames = []string{"down", "up", "north", "south", "west", "east"}

var sides = map[string]protocol.BlockPos{"north": {Z: -1}, "south": {Z: 1}, "west": {X: -1}, "east": {X: 1}}

func shift(p, d protocol.BlockPos) protocol.BlockPos {
	return protocol.BlockPos{X: p.X + d.X, Y: p.Y + d.Y, Z: p.Z + d.Z}
}

// Replaceable reports a block a placement or fluid may overwrite.
func Replaceable(state uint16) bool {
	switch mcdata.BlockName(state) {
	case "air", "water", "lava", "fire", "short_grass", "tall_grass", "fern", "dead_bush", "vine":
		return true
	}
	return state == 0
}

// PlaceBlock computes the blocks written by placing a catalog block. It fails
// if there is no room. The caller still checks reach, the allowed area and entities
// in the way, and lights TNT when it places it.
func PlaceBlock(g Grid, it protocol.ItemStack, c PlaceContext) ([]BlockSet, bool) {
	i, ok := Get(it.ID)
	if !ok || it.Empty() || i.Kind != Block || c.Face < 0 || c.Face > 5 || g.Block(c.Against) == 0 {
		return nil, false
	}
	state, _ := BlockOf(it)
	pos := c.Against.Offset(c.Face)
	if Replaceable(g.Block(c.Against)) {
		pos = c.Against
	}
	if !Replaceable(g.Block(pos)) {
		return nil, false
	}
	dir := horizontal[int(math.Floor(float64(c.Yaw)/90+.5))&3]
	switch {
	case strings.HasSuffix(i.Name, "_bed"):
		head := shift(pos, sides[dir])
		if !Replaceable(g.Block(head)) {
			return nil, false
		}
		state = mcdata.With(mcdata.With(state, "facing", dir), "part", "foot")
		return []BlockSet{{pos, state}, {head, mcdata.With(state, "part", "head")}}, true
	case i.Name == "ladder":
		face := faceNames[c.Face]
		if _, ok := sides[face]; !ok {
			return nil, false
		}
		state = mcdata.With(state, "facing", face)
	}
	return []BlockSet{{pos, state}}, true
}

// ResetsFall reports a block that cancels the fall of whoever is inside or
// lands on it. Slime bounces instead (not while sneaking).
func ResetsFall(state uint16) bool {
	switch mcdata.BlockName(state) {
	case "water", "cobweb", "ladder", "powder_snow", "slime_block":
		return true
	}
	return false
}

// Bounce is the vertical velocity after landing with vy, and the fraction of
// fall damage taken.
func Bounce(state uint16, vy float64, sneaking bool) (float64, float64) {
	switch n := mcdata.BlockName(state); {
	case n == "slime_block" && !sneaking:
		return -vy, 0
	case strings.HasSuffix(n, "_bed") && !sneaking:
		return -vy * .66, .5
	}
	return 0, 1
}

// Environment damage.
const (
	LavaDamage      = 4.0 // every 10 ticks of contact
	LavaBurnTicks   = 15 * tps
	BurnDamage      = 1.0 // every 20 ticks; water puts it out
	FreezeAfter     = 140 // ticks inside powder snow
	FreezeDamage    = 1.0 // every 40 ticks once frozen
	TurtleHelmetAir = 10 * tps
)

// FrostWalkerRadius is how far frost walker turns (player poured) water into
// ice.
func FrostWalkerRadius(level int) int { return 2 + level }

// ChorusTeleport picks where eating a chorus fruit takes a player: within 8
// blocks, on solid ground, accepted by allow (the allowed area).
func ChorusTeleport(g Grid, from protocol.Vec3, roll func() float64, allow func(protocol.Vec3) bool) (protocol.Vec3, bool) {
	for range 16 {
		p := from.Add(protocol.Vec3{X: (roll() - .5) * 16, Y: math.Floor(roll()*16) - 8, Z: (roll() - .5) * 16})
		b := p.Block()
		for range 16 {
			below := shift(b, protocol.BlockPos{Y: -1})
			if len(mcdata.Collision(g.Block(below))) > 0 {
				p.Y = float64(b.Y)
				if len(mcdata.Collision(g.Block(b))) == 0 && len(mcdata.Collision(g.Block(shift(b, protocol.BlockPos{Y: 1})))) == 0 && allow(p) {
					return p, true
				}
				break
			}
			b = below
		}
	}
	return protocol.Vec3{}, false
}
