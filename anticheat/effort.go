package anticheat

import (
	"math"
	"time"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

// Checks that need several ticks: slowdowns ignored by the client, walking on
// liquids, level flight on an elytra and levitation.

const (
	walkTicks   = 8   // walking this long rules out momentum left by a closed key
	useGrace    = 10  // ticks for the momentum of before using an item to fade
	webGrace    = 3   // ticks to lose the momentum of before the web
	surfaceRun  = 12  // ticks flat on a liquid before it is walking on it
	glideSlack  = 8.0 // blocks of height an elytra may seem to gain
	glideWindow = 40  // ticks in which a glide without boost has to lose energy
	glideLoss   = 0.3 // least loss in a window
	hoverUp     = 20  // ticks a levitating player may take to go up
)

type effortState struct {
	walking  int // ticks in a row walking on the ground by itself
	walkedAt time.Time

	using, web, surface, sinking int
	surfaceY                     float64

	gliding            int
	energyCap, energy0 float64
}

func liquidAt(w World, x, y, z float64) bool {
	s := w.Block(protocol.Vec3{X: x, Y: y, Z: z}.Block())
	if s == 0 {
		return false
	}
	n := mcdata.BlockName(s)
	return n == "water" || n == "lava"
}

func webAt(w World, v protocol.Vec3) bool {
	s := w.Block(protocol.Vec3{X: v.X, Y: v.Y + 0.01, Z: v.Z}.Block())
	return s != 0 && mcdata.BlockName(s) == "cobweb"
}

// effort runs once per position packet, after the basic physics.
func (p *Player) effort(c Config, now time.Time, w World, from, to protocol.Vec3, grounded bool) Action {
	m := &p.move
	d := to.Sub(from)
	h := math.Hypot(d.X, d.Z)
	free := !m.Flying && !now.Before(m.kbUntil)
	factor := math.Max(1, m.SpeedFactor)
	out := OK
	fail := func(ch Check, detail string) { out = max(out, Correct, p.flag(c, now, ch, 1, detail)) }

	if free && grounded && m.liquid == 0 && m.ice == 0 && h > 0.15 {
		m.walking++
		m.walkedAt = now
	} else {
		m.walking = 0
	}

	if m.Using {
		m.using++
	} else {
		m.using = 0
	}
	if free && m.using > useGrace && m.ice == 0 && h > 0.2*factor {
		fail(Speed, "sem lentidão ao usar item")
	}

	if webAt(w, from) && webAt(w, to) {
		m.web++
	} else {
		m.web = 0
	}
	if free && m.web > webGrace && (h > 0.15*factor || !grounded && math.Abs(d.Y) > 0.2) {
		fail(Speed, "sem lentidão na teia")
	}

	// Swimming bobs and is slow; a flat, fast run over a liquid is not swimming.
	over := free && !grounded && h > 0.15 && liquidAt(w, to.X, to.Y-0.15, to.Z) && !liquidAt(w, to.X, to.Y+0.15, to.Z)
	switch {
	case !over:
		m.surface = 0
	case m.surface == 0 || math.Abs(to.Y-m.surfaceY) > 0.12:
		m.surface, m.surfaceY = 1, to.Y
	default:
		if m.surface++; m.surface > surfaceRun {
			fail(Fly, "andando sobre líquido")
		}
	}

	if m.Levitating && free && d.Y <= 0 && m.ceiling == 0 && m.liquid == 0 {
		if m.sinking++; m.sinking > hoverUp {
			fail(Fly, "sem levitar")
		}
	} else {
		m.sinking = 0
	}

	// An elytra turns height into speed and back, and always loses some.
	if !m.Gliding {
		m.gliding = 0
		return out
	}
	energy := to.Y + d.Len()*d.Len()/0.16
	if m.gliding == 0 || m.Boosting || now.Before(m.kbUntil) || m.liquid > 0 {
		m.gliding, m.energyCap, m.energy0 = 1, energy, energy
		return out
	}
	m.energyCap = math.Min(m.energyCap, energy)
	if energy > m.energyCap+glideSlack {
		m.gliding = 0
		fail(Fly, "élitro subindo sem impulso")
		return out
	}
	if m.gliding++; m.gliding > glideWindow {
		if energy > m.energy0-glideLoss {
			fail(Fly, "élitro sem perder altura")
		}
		m.gliding, m.energy0 = 1, energy
	}
	return out
}
