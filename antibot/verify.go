package antibot

import "math"

// Verifier checks that a joining client falls like a real one. Teleport the
// player high in an empty area and feed every position packet received after
// its TeleportConfirm, starting with the teleport's own position.
type Verifier struct {
	lastY, lastDY float64
	good, bad     int
	started       bool
}

// Result of a verification step.
type Result int

const (
	Pending Result = iota
	Passed
	Failed
)

const needed, maxBad = 15, 6

// Move consumes the y of one position packet. It counts client ticks, not wall
// time, so lag does not matter. The caller applies its own timeout.
func (v *Verifier) Move(y float64) Result {
	if !v.started {
		v.started, v.lastY = true, y
		return v.result()
	}
	dy := y - v.lastY
	v.lastY = y
	// The first packet repeats the teleport position.
	if dy == 0 && v.good == 0 && v.lastDY == 0 {
		return v.result()
	}
	want := (v.lastDY - 0.08) * 0.98
	if math.Abs(dy-want) < 0.01 {
		v.good++
	} else {
		v.bad++
	}
	v.lastDY = dy
	return v.result()
}

func (v *Verifier) result() Result {
	switch {
	case v.bad >= maxBad:
		return Failed
	case v.good >= needed:
		return Passed
	}
	return Pending
}

// Gate blocks chat and commands (except login) until the player has moved.
// The zero value is closed. Not safe for concurrent use.
type Gate struct {
	x, y, z float64
	seen    bool
	open    bool
}

// Move feeds a position; walking half a block horizontally opens the gate.
func (g *Gate) Move(x, y, z float64) {
	if !g.seen {
		g.x, g.y, g.z, g.seen = x, y, z, true
		return
	}
	if math.Hypot(x-g.x, z-g.z) >= 0.5 {
		g.open = true
	}
}

// Open skips the walk, for a player that already did it.
func (g *Gate) Open() { g.open = true }

// IsOpen reports that the player already walked, or Open.
func (g *Gate) IsOpen() bool { return g.open }

// Allows reports whether the line may be processed.
func (g *Gate) Allows(line string) bool {
	if g.open {
		return true
	}
	for _, p := range []string{"/login ", "/registrar "} {
		if len(line) >= len(p) && line[:len(p)] == p {
			return true
		}
	}
	return false
}
