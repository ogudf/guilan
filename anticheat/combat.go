package anticheat

import (
	"math"
	"time"

	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/world"
)

// History keeps recent positions of an entity for lag compensation. It belongs
// to the goroutine that owns the entity.
type History struct {
	at  [40]time.Time
	pos [40]protocol.Vec3
	n   int
}

// Add records a position; call once per tick.
func (h *History) Add(now time.Time, pos protocol.Vec3) {
	h.at[h.n%len(h.at)], h.pos[h.n%len(h.at)] = now, pos
	h.n++
}

// Since returns the positions valid at or after t.
func (h *History) Since(t time.Time) []protocol.Vec3 {
	var out []protocol.Vec3
	for i := h.n - 1; i >= 0 && i >= h.n-len(h.at); i-- {
		j := i % len(h.at)
		out = append(out, h.pos[j])
		if h.at[j].Before(t) { // this one was still current at t
			break
		}
	}
	return out
}

// Attack describes a UseEntity attack.
type Attack struct {
	Target        int32
	Eye           protocol.Vec3 // attacker's eye, server side
	History       *History      // target positions
	Width, Height float64       // target hitbox
	Reach         float64       // weapon reach with slack; 0 = Config.MaxReach
}

const clickSamples = 40

type combatState struct {
	targets  []int32 // attacked since the last movement packet
	noSwing  int     // attacks still without a swing
	noSwingT int     // movement packets waited
	swung    bool    // a swing arrived since the last movement packet

	clicks  []time.Time
	digging bool
}

func (p *Player) combatTick(c Config, now time.Time) {
	s := &p.combat
	s.targets = s.targets[:0]
	if s.noSwing > 0 {
		if s.noSwingT++; s.noSwingT >= 3 {
			p.flag(c, now, KillAura, 1, "ataque sem braçada")
			s.noSwing, s.noSwingT = 0, 0
		}
	}
	s.swung = false
}

// Swing records an ArmSwing; the result only matters for clicks.
func (p *Player) Swing(now time.Time) Action {
	p.mu.Lock()
	defer p.unlock()
	c, s := p.cfg(), &p.combat
	s.swung, s.noSwing, s.noSwingT = true, 0, 0
	if !c.Enabled || s.digging { // mining swings every tick
		return OK
	}
	const window = 6 * time.Second // wide, so lag bursts average out
	s.clicks = append(s.clicks, now)
	for len(s.clicks) > 0 && (now.Sub(s.clicks[0]) > window || len(s.clicks) > 256) {
		s.clicks = s.clicks[1:]
	}
	if float64(len(s.clicks)) > c.MaxCPS*window.Seconds() {
		return p.flag(c, now, AutoClicker, 1, "cliques por segundo")
	}
	if n := len(s.clicks); n > clickSamples {
		last := s.clicks[n-clickSamples-1:]
		mean := last[len(last)-1].Sub(last[0]).Seconds() / clickSamples
		var dev float64
		for i := 1; i < len(last); i++ {
			d := last[i].Sub(last[i-1]).Seconds() - mean
			dev += d * d
		}
		// Very fast means are lag bursts, slow ones are not worth checking.
		if mean > 0.04 && mean < 0.125 && math.Sqrt(dev/clickSamples) < 0.002 {
			s.clicks = s.clicks[n-1:]
			return p.flag(c, now, AutoClicker, 4, "cliques regulares demais")
		}
	}
	return OK
}

// Attack validates a hit. Apply damage only if the result is OK.
func (p *Player) Attack(now time.Time, w World, a Attack) Action {
	p.mu.Lock()
	defer p.unlock()
	c, m, s := p.cfg(), &p.move, &p.combat
	if !c.Enabled {
		return OK
	}
	if !s.swung {
		s.noSwing++
	}
	out := OK
	fail := func(ch Check, detail string) {
		// Illegal hits never land, whatever the level says.
		out = max(out, Correct, p.flag(c, now, ch, 1, detail))
	}
	known := false
	for _, t := range s.targets {
		known = known || t == a.Target
	}
	if !known {
		s.targets = append(s.targets, a.Target)
		if len(s.targets) > 1 {
			fail(KillAura, "vários alvos no mesmo tick")
		}
	}
	if a.History == nil {
		return out
	}
	best := math.Inf(1)
	aimed, seen := false, false
	dirs := [2]protocol.Vec3{
		protocol.Location{Yaw: m.yaw, Pitch: m.pitch}.Direction(),
		protocol.Location{Yaw: m.prevYaw, Pitch: m.prevPitch}.Direction(),
	}
	for _, pos := range a.History.Since(now.Add(-min(p.ping, c.MaxPing) - c.LagWindow)) {
		box := world.Box(pos, a.Width, a.Height)
		near := protocol.Vec3{X: clamp(a.Eye.X, box.Min.X, box.Max.X), Y: clamp(a.Eye.Y, box.Min.Y, box.Max.Y),
			Z: clamp(a.Eye.Z, box.Min.Z, box.Max.Z)}
		dist := near.Distance(a.Eye)
		best = math.Min(best, dist)
		wide := world.Box(protocol.Vec3{X: pos.X, Y: pos.Y - c.AimSlack, Z: pos.Z}, a.Width+2*c.AimSlack, a.Height+2*c.AimSlack)
		for _, d := range dirs {
			if _, ok := wide.Ray(a.Eye, d); ok || dist < 0.8 {
				aimed = true
			}
		}
		for _, at := range [4]protocol.Vec3{near, pos.Add(protocol.Vec3{Y: a.Height - 0.1}), pos.Add(protocol.Vec3{Y: a.Height / 2}), pos.Add(protocol.Vec3{Y: 0.1})} {
			if seen {
				break
			}
			v := at.Sub(a.Eye)
			if _, blocked := w.Raycast(a.Eye, v, v.Len()-0.05); !blocked {
				seen = true
			}
		}
	}
	reach := c.MaxReach
	if a.Reach > 0 {
		reach = a.Reach
	}
	switch {
	case best > reach:
		fail(Reach, "alcance")
	case !aimed:
		fail(KillAura, "fora da mira")
	case !seen:
		fail(KillAura, "através de parede")
	}
	return out
}

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }
