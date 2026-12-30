package antibot

import (
	"math"
	"time"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/world"
)

// Terrain is what the Monitor reads; *world.World implements it.
type Terrain interface {
	Block(protocol.BlockPos) uint16
	Collides(world.AABB) bool
}

// Verdict is what the Monitor concluded.
type Verdict int

const (
	Fine    Verdict = iota
	Suspect         // resend the blocks around: the client may see one that is not there
	Bot             // remove the player
)

const (
	probeUp     = 0.25 // vertical velocity of a probe, blocks/tick
	probeRise   = 0.1  // height a client that obeyed reaches at least
	probeWait   = 5 * time.Second
	probeMisses = 2
	pushGrace   = 500 * time.Millisecond
)

// Monitor keeps checking, for the whole session, that a player moves like a
// real client: it falls with vanilla gravity, keeps sending its position and
// obeys a push. Cheats are the anticheat's job; this looks for clients that
// do not simulate the game. The zero value is ready. Not safe for concurrent
// use.
type Monitor struct {
	pos     protocol.Vec3
	dy      float64
	known   bool
	strikes []time.Time
	quiet   time.Time // airborne mismatches are ignored until then

	seen time.Time // last position packet, or last time none was expected

	probed, deadline time.Time
	probeY           float64
	misses           int
}

// Reset forgets the trajectory, after a teleport or a set back.
func (m *Monitor) Reset() {
	m.known, m.dy = false, 0
	m.deadline = time.Time{}
}

// Hold ignores the gravity check until then: the terrain may still be loading.
func (m *Monitor) Hold(until time.Time) {
	if until.After(m.quiet) {
		m.quiet = until
	}
}

// Push records a velocity sent by the server.
func (m *Monitor) Push(now time.Time, ping time.Duration) { m.Hold(now.Add(ping + pushGrace)) }

// Seen records that a position packet arrived.
func (m *Monitor) Seen(now time.Time) { m.seen = now }

// Idle records that no movement is expected now: riding, dead or held in place.
func (m *Monitor) Idle(now time.Time) {
	m.seen = now
	m.Reset()
}

// Move feeds one accepted position. free skips the physics, for a player who
// flies or has an effect that changes the fall. held reports something under
// the player that is not a block, such as a boat; it is only asked before a
// strike, and may be nil.
func (m *Monitor) Move(c Config, now time.Time, w Terrain, pos protocol.Vec3, free bool, held func() bool) Verdict {
	if !m.deadline.IsZero() && pos.Y-m.probeY >= probeRise {
		m.deadline, m.misses = time.Time{}, 0
	}
	from, last, known := m.pos, m.dy, m.known
	m.pos, m.dy, m.known = pos, pos.Y-from.Y, true
	if !known {
		m.dy = 0
		return Fine
	}
	if free || c.MovementStrikes <= 0 || now.Before(m.quiet) || !airborne(w, from) || !airborne(w, pos) {
		return Fine
	}
	// Vanilla does not send the tick that barely moves, so two may arrive as one.
	one := (last - 0.08) * 0.98
	two := one + (one-0.08)*0.98
	if math.Abs(m.dy-one) < 0.03 || math.Abs(m.dy-two) < 0.03 {
		if math.Abs(m.dy-two) < math.Abs(m.dy-one) {
			m.dy = (one - 0.08) * 0.98
		}
		return Fine
	}
	if held != nil && held() {
		return Fine
	}
	i := 0
	for i < len(m.strikes) && now.Sub(m.strikes[i]) > c.MovementWindow {
		i++
	}
	m.strikes = append(m.strikes[i:], now)
	switch n := len(m.strikes); {
	case n >= c.MovementStrikes:
		m.strikes = nil
		return Bot
	case n == c.MovementStrikes/2:
		return Suspect
	}
	return Fine
}

// Check runs the checks that depend on time; call it every tick while movement
// is expected.
func (m *Monitor) Check(c Config, now time.Time, ping time.Duration) Verdict {
	if m.seen.IsZero() {
		m.seen = now
	}
	if c.MovementSilence > 0 && now.Sub(m.seen) > c.MovementSilence+ping {
		m.seen = now
		return Bot
	}
	if !m.deadline.IsZero() && now.After(m.deadline) {
		m.deadline = time.Time{}
		if m.misses++; m.misses >= probeMisses {
			m.misses = 0
			return Bot
		}
	}
	return Fine
}

// Probe reports whether it is time to push the player, and the velocity to
// send. It only asks of a player standing with room above, so that a real
// client can always obey.
func (m *Monitor) Probe(c Config, now time.Time, ping time.Duration, w Terrain) (protocol.Vec3, bool) {
	// A missed probe is confirmed right away.
	due := m.misses > 0 || now.Sub(m.probed) >= c.ProbeEvery
	if c.ProbeEvery <= 0 || !due || !m.deadline.IsZero() || !m.known || airborne(w, m.pos) || !open(w, m.pos) {
		return protocol.Vec3{}, false
	}
	m.probed, m.deadline, m.probeY = now, now.Add(probeWait+ping), m.pos.Y
	return protocol.Vec3{Y: probeUp}, true
}

// airborne reports that only gravity acts on a player at pos: no floor, no
// ceiling and nothing around that slows or holds.
func airborne(w Terrain, pos protocol.Vec3) bool {
	const half = 0.33
	if w.Collides(world.AABB{Min: protocol.Vec3{X: pos.X - half, Y: pos.Y - 0.1, Z: pos.Z - half},
		Max: protocol.Vec3{X: pos.X + half, Y: pos.Y + 0.001, Z: pos.Z + half}}) {
		return false
	}
	return open(w, pos)
}

// open reports room to move up from pos.
func open(w Terrain, pos protocol.Vec3) bool {
	if w.Collides(world.Box(protocol.Vec3{X: pos.X, Y: pos.Y + 0.6, Z: pos.Z}, 0.6, 1.8)) {
		return false
	}
	lo := protocol.Vec3{X: pos.X - 0.31, Y: pos.Y + 0.01, Z: pos.Z - 0.31}.Block()
	hi := protocol.Vec3{X: pos.X + 0.31, Y: pos.Y + 1.8, Z: pos.Z + 0.31}.Block()
	for x := lo.X; x <= hi.X; x++ {
		for y := lo.Y; y <= hi.Y; y++ {
			for z := lo.Z; z <= hi.Z; z++ {
				if s := w.Block(protocol.BlockPos{X: x, Y: y, Z: z}); s != 0 && holds(s) {
					return false
				}
			}
		}
	}
	return true
}

// holds reports a block that changes the fall of whoever is inside it.
func holds(state uint16) bool {
	switch mcdata.BlockName(state) {
	case "water", "lava", "ladder", "vine", "cobweb", "scaffolding", "powder_snow", "bubble_column",
		"honey_block", "sweet_berry_bush", "twisting_vines", "twisting_vines_plant", "weeping_vines",
		"weeping_vines_plant", "cave_vines", "cave_vines_plant", "kelp", "kelp_plant", "seagrass", "tall_seagrass":
		return true
	}
	return mcdata.Property(state, "waterlogged") == "true"
}
