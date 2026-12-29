package items

import (
	"fmt"
	"math"
	"strings"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

// Explosion powers. Explosions leave no fire on the ground.
const (
	PowerTNT     = 4.0
	PowerCrystal = 6.0
	PowerAnchor  = 5.0 // charged respawn anchor or bed
	FuseTicks    = 60  // TNT lights when placed and explodes in 3 s
)

// Flint and steel fire is contained: it never spreads nor damages blocks, and
// goes out by itself.
const (
	FireLifeTicks = 8 * tps // block fire lifetime
	FireDamage    = 1.0     // every 10 ticks of contact
	FireBurnTicks = 8 * tps // set on whoever touches it
)

// Ignite is flint and steel (or a fire charge) used on a face of the clicked block. On lit or
// placed TNT it detonates at once; otherwise it returns where to put fire.
// The caller checks reach and the allowed area, and removes the fire after
// FireLifeTicks.
func Ignite(g Grid, clicked protocol.BlockPos, face protocol.Face) (fire BlockSet, detonate, ok bool) {
	if mcdata.BlockName(g.Block(clicked)) == "tnt" {
		return BlockSet{Pos: clicked}, true, true
	}
	if face < 0 || face > 5 || g.Block(clicked) == 0 {
		return BlockSet{}, false, false
	}
	pos := clicked.Offset(face)
	below := g.Block(shift(pos, protocol.BlockPos{Y: -1}))
	if g.Block(pos) != 0 || len(mcdata.Collision(below)) == 0 {
		return BlockSet{}, false, false
	}
	return BlockSet{pos, mcdata.State("fire")}, false, true
}

// ChainFuse is the fuse of TNT lit by another explosion, roll in [0,1).
func ChainFuse(roll float64) int { return 10 + int(roll*20) }

// FuseLabel is the countdown shown above lit TNT, green turning red.
func FuseLabel(ticksLeft int) protocol.Text {
	color := "red"
	switch {
	case ticksLeft > 40:
		color = "green"
	case ticksLeft > 20:
		color = "yellow"
	}
	t := max(0, ticksLeft+1) / 2 // tenths of a second, rounded up
	return protocol.C(color, fmt.Sprintf("%d.%ds", t/10, t%10))
}

// Activate is the right click on a placed respawn anchor or bed. It returns
// the block to write (charging) or reports that it explodes (remove it first).
func Activate(state uint16, held protocol.ItemStack) (next uint16, consumes, explodes bool) {
	n := mcdata.BlockName(state)
	switch {
	case strings.HasSuffix(n, "_bed"):
		return 0, false, true
	case n != "respawn_anchor":
		return state, false, false
	}
	charges := int(mcdata.Property(state, "charges")[0] - '0')
	if Name(held) == "glowstone" && charges < 4 {
		return mcdata.With(state, "charges", string(rune('1'+charges))), true, false
	}
	if charges > 0 {
		return 0, false, true
	}
	return state, false, false
}

// CrystalBase reports a block an end crystal may be placed on.
func CrystalBase(state uint16) bool {
	n := mcdata.BlockName(state)
	return n == "obsidian" || n == "bedrock"
}

// BlastResistance of the blocks a player may place.
func BlastResistance(state uint16) float64 {
	n := mcdata.BlockName(state)
	switch {
	case n == "obsidian" || n == "respawn_anchor":
		return 1200
	case n == "water" || n == "lava":
		return 100
	case n == "end_stone":
		return 9
	case n == "cobblestone":
		return 6
	case strings.HasSuffix(n, "_planks"):
		return 3
	case strings.HasSuffix(n, "terracotta"):
		return 4.2
	}
	h := mcdata.Hardness(state)
	if h < 0 {
		return 3600000
	}
	return h
}

// Grid is read access to a world.
type Grid interface {
	Block(protocol.BlockPos) uint16
}

// Blast returns the blocks an explosion destroys, using the vanilla ray march.
// destroy must accept only player placed blocks: the others still stop rays.
func Blast(g Grid, center protocol.Vec3, power float64, roll func() float64, destroy func(protocol.BlockPos) bool) []protocol.BlockPos {
	var out []protocol.BlockPos
	seen := map[protocol.BlockPos]bool{}
	for x := range 16 {
		for y := range 16 {
			for z := range 16 {
				if x != 0 && x != 15 && y != 0 && y != 15 && z != 0 && z != 15 {
					continue
				}
				d := protocol.Vec3{X: float64(x)/7.5 - 1, Y: float64(y)/7.5 - 1, Z: float64(z)/7.5 - 1}.Normalize().Mul(.3)
				p := center
				for left := power * (.7 + roll()*.6); left > 0; left -= .225 {
					pos := p.Block()
					if s := g.Block(pos); s != 0 {
						left -= (BlastResistance(s) + .3) * .3
						if left > 0 && !seen[pos] && destroy(pos) {
							seen[pos] = true
							out = append(out, pos)
						}
					}
					p = p.Add(d)
				}
			}
		}
	}
	return out
}

// ExplosionDamage for a blast of the given power at dist, exposure 0..1
// (normal difficulty, before armor). impact is the knockback strength.
func ExplosionDamage(power, dist, exposure float64) (damage, impact float64) {
	if dist > 2*power {
		return 0, 0
	}
	i := (1 - dist/(2*power)) * exposure
	return math.Floor((i*i+i)/2*7*2*power + 1), i
}
