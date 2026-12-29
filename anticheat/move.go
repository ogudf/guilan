package anticheat

import (
	"math"
	"strings"
	"time"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/world"
)

// World is what the checks read; *world.World implements it.
type World interface {
	Block(protocol.BlockPos) uint16
	Collides(world.AABB) bool
	Raycast(from, dir protocol.Vec3, maxDist float64) (world.Hit, bool)
}

// Movement holds what the server knows about the player's movement abilities.
type Movement struct {
	Flying      bool    // spectator or allowed flight: physics checks off
	SpeedFactor float64 // walk speed relative to normal (0 = 1); speed II is 1.4
	JumpBoost   int     // amplifier+1, 0 = none
	SlowFall    bool    // slow falling or levitation
	Using       bool    // eating, drawing a bow or blocking: the client slows down
	Gliding     bool    // elytra; Flying is set too
	Boosting    bool    // firework on the elytra
	Levitating  bool
}

const (
	speedSamples = 20
	maxGlide     = 3.0 // blocks/tick kept after flight ends

	hoverLimit  = 3 // hover set backs within hoverWindow that drop the player
	hoverWindow = 10 * time.Second
)

type moveState struct {
	Movement
	placed     bool
	pos        protocol.Vec3
	yaw, pitch float32
	prevYaw    float32
	prevPitch  float32
	awaiting   int32 // teleport id, valid if waiting
	waiting    bool

	grounded  bool
	fresh     bool // grounded is unknown until the next move
	lastDY    float64
	lastH     float64
	fall      float64
	liquid    int // ticks of leniency after liquid, ladder, web
	ice       int
	ceiling   int
	speeds    [speedSamples]float64
	speedSum  float64
	speedIdx  int
	ticks     int // movement packets
	kbExtra   float64
	kbUp      float64
	kbUntil   time.Time
	kbPending *knock

	effortState

	timerLast time.Time
	balance   time.Duration

	sprinting bool
}

type knock struct {
	at, due time.Time
	packets int
	startY  float64
	rise    float64
	need    float64

	push  protocol.Vec3 // horizontal part still free to happen
	along float64       // best advance towards it
}

// Teleport records a server teleport (spawn, respawn, set back): movement is
// ignored until TeleportConfirm(id).
func (p *Player) Teleport(pos protocol.Vec3, id int32) {
	p.mu.Lock()
	defer p.mu.Unlock()
	m := &p.move
	fall := 0.0
	if pos == m.pos { // a set back must not forgive the fall
		fall = m.fall
	}
	*m = moveState{Movement: m.Movement, placed: true, pos: pos, yaw: m.yaw, pitch: m.pitch, prevYaw: m.prevYaw,
		prevPitch: m.prevPitch, awaiting: id, waiting: true, fresh: true, fall: fall, sprinting: m.sprinting,
		timerLast: m.timerLast, balance: m.balance, ticks: m.ticks}
}

// TeleportConfirm ends the wait started by Teleport.
func (p *Player) TeleportConfirm(id int32) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.move.waiting && id == p.move.awaiting {
		p.move.waiting = false
	}
}

// SetMovement updates abilities and effects. When an effect ends the client
// keeps some momentum for a few ticks, which the limits absorb.
func (p *Player) SetMovement(m Movement) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.move.Movement = m
}

// SetSprinting mirrors EntityAction.
func (p *Player) SetSprinting(v bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.move.sprinting = v
}

// Velocity records knockback or any server imposed velocity (blocks/tick).
func (p *Player) Velocity(now time.Time, v protocol.Vec3) {
	p.mu.Lock()
	defer p.mu.Unlock()
	c, m := p.cfg(), &p.move
	m.kbUntil = now.Add(min(p.ping, c.MaxPing) + c.KnockbackGrace)
	m.kbExtra = math.Max(m.kbExtra, math.Hypot(v.X, v.Z))
	m.kbUp = math.Max(m.kbUp, v.Y)
	// The first push is kept until judged: hits in a row must not renew it.
	// Pushes of one same tick replace each other, as they do in the client.
	if k := m.kbPending; k != nil && now.Sub(k.at) < 100*time.Millisecond {
		m.kbPending = nil
	}
	if v.Y >= 0.2 && !m.Flying && m.kbPending == nil {
		k := &knock{at: now, due: m.kbUntil, startY: m.pos.Y, need: math.Min(0.15, v.Y/2),
			push: protocol.Vec3{X: v.X, Z: v.Z}}
		m.kbPending = k
	}
}

// MoveResult says what to do with a movement packet.
type MoveResult struct {
	Action  Action
	Ignore  bool          // waiting for a teleport confirm: do not apply
	SetBack protocol.Vec3 // where to teleport when Action != OK
	// Landed is the fall distance when the server sees the player land; the
	// game computes damage from it and ignores the client's OnGround.
	Landed float64
	// OnGround is what the server sees under the player. The game must use it
	// instead of the client's flag, which NoFall and Criticals hacks forge.
	OnGround bool
	// Hover reports a set back for flying or standing on a block that only the
	// client has: resend the blocks around it.
	Hover bool
	// Dropped means SetBack is the ground below, not the last position.
	Dropped bool
}

func validPos(v protocol.Vec3) bool {
	for _, f := range [3]float64{v.X, v.Y, v.Z} {
		if math.IsNaN(f) || math.Abs(f) > 3e7 {
			return false
		}
	}
	return true
}

func validRot(yaw, pitch float32) bool {
	y, p := float64(yaw), float64(pitch)
	return !math.IsNaN(y) && !math.IsInf(y, 0) && math.Abs(p) <= 90.01 // false for NaN
}

// Move checks one movement packet. The limits are per packet, that is per
// client tick, so bursts after lag are judged like normal play.
func (p *Player) Move(now time.Time, w World, mv *protocol.PlayerMove) (res MoveResult) {
	p.mu.Lock()
	defer p.unlock()
	c, m := p.cfg(), &p.move
	res = MoveResult{SetBack: m.pos, OnGround: mv.OnGround}
	if !c.Enabled {
		if mv.HasPos {
			m.pos, m.placed = mv.Pos, true
		}
		if mv.HasRot {
			m.prevYaw, m.prevPitch, m.yaw, m.pitch = m.yaw, m.pitch, mv.Yaw, mv.Pitch
		}
		return res
	}
	res.Action = p.timer(c, now)
	if m.waiting {
		res.Ignore = true
		return res
	}
	m.ticks++
	p.combatTick(c, now)
	if mv.HasRot {
		if !validRot(mv.Yaw, mv.Pitch) { // the vanilla client clamps the pitch
			res.Action = max(res.Action, Correct, p.flag(c, now, KillAura, 1, "rotação impossível"))
			res.Ignore = true
			return res
		}
		m.prevYaw, m.prevPitch, m.yaw, m.pitch = m.yaw, m.pitch, mv.Yaw, mv.Pitch
	}
	if !mv.HasPos {
		if m.placed {
			if m.fresh {
				m.grounded, m.fresh = supported(w, m.pos), false
			}
			res.OnGround = m.grounded
		}
		m.walking = 0
		p.knockback(c, now, w, m.pos, protocol.Vec3{})
		return res
	}
	if !validPos(mv.Pos) {
		res.Action = p.flag(c, now, NoClip, 100, "posição inválida")
		res.Ignore = true
		return res
	}
	if !m.placed {
		m.pos, m.placed, m.fresh = mv.Pos, true, true
		res.OnGround = supported(w, mv.Pos)
		return res
	}
	from, to := m.pos, mv.Pos
	if m.fresh {
		m.grounded, m.fresh = supported(w, from), false
	}
	d := to.Sub(from)
	h := math.Hypot(d.X, d.Z)
	worse := func(a Action) { res.Action = max(res.Action, a) }

	if d.Len() > 10 { // never legitimate in one tick
		worse(max(p.flag(c, now, Speed, 3, "salto de posição"), Correct))
		return res
	}
	if !m.Flying && clips(w, from, to) {
		worse(p.flag(c, now, NoClip, 1, "atravessou bloco"))
	}

	// The client collides Y before X/Z: a tick that lands on (or stays on) a
	// ledge and then walks off it still counts as on the ground.
	grounded := supported(w, to) || d.Y <= 0 && supported(w, protocol.Vec3{X: from.X, Y: to.Y, Z: from.Z})
	med := surroundings(w, to)
	if med.slow || surroundings(w, from).slow {
		m.liquid = 10
	} else if m.liquid > 0 {
		m.liquid--
	}
	if med.ice {
		m.ice = 30
	} else if m.ice > 0 {
		m.ice--
	}
	if w.Collides(world.Box(protocol.Vec3{X: to.X, Y: to.Y + 0.3, Z: to.Z}, 0.6, 1.8)) {
		m.ceiling = 20
	} else if m.ceiling > 0 {
		m.ceiling--
	}
	kbActive := now.Before(m.kbUntil)

	if !m.Flying {
		// Horizontal.
		factor := m.SpeedFactor
		if factor <= 0 {
			factor = 1
		}
		factor = math.Max(factor, 1) // slowness is not worth a false positive
		avg, burst := c.MaxSpeed*factor, c.MaxSpeedBurst*factor
		if m.ice > 0 || m.ceiling > 0 {
			avg *= 1.6
			burst *= 1.3
		}
		counted := math.Max(0, h-m.kbExtra)
		m.speedSum += counted - m.speeds[m.speedIdx]
		m.speeds[m.speedIdx] = counted
		m.speedIdx = (m.speedIdx + 1) % speedSamples
		if counted > burst {
			// Lag never merges ticks, so this is never applied.
			worse(max(Correct, p.flag(c, now, Speed, 2, "velocidade instantânea")))
		} else if m.speedSum > avg*speedSamples && counted > avg {
			worse(p.flag(c, now, Speed, 1, "velocidade média"))
		}

		// Vertical.
		jump := 0.42 + 0.1*float64(m.JumpBoost)
		kbOK := kbActive && d.Y <= m.kbUp+0.05
		hover := func(d string) {
			a := p.flag(c, now, Fly, 1, d)
			res.Hover = res.Hover || a != OK
			worse(a)
		}
		switch {
		case kbOK || m.liquid > 0 && d.Y <= 0.45:
		case m.grounded && d.Y > math.Max(0.6, jump)+0.02:
			worse(p.flag(c, now, Step, 1, "degrau/pulo alto"))
		case m.grounded || d.Y <= 0:
			if !m.grounded && !grounded && !m.SlowFall && m.liquid == 0 && d.Y > predicted(m.lastDY)+0.03 {
				hover("queda lenta/pairando")
			}
		case grounded && d.Y <= 0.6: // stepping up a stair or slab
		case d.Y > predicted(m.lastDY)+0.03 && !med.bounce && !(m.SlowFall && d.Y <= 0.5):
			hover("subindo no ar")
		}
		m.kbExtra *= 0.93
		if m.kbExtra < 0.01 {
			m.kbExtra = 0
		}
		if !kbActive {
			m.kbUp = 0
		}
	}
	if m.Flying {
		// Glide momentum outlives the flag; absorb it like knockback.
		m.kbExtra = math.Min(h, maxGlide)
	}
	p.knockback(c, now, w, to, d)
	if a := p.effort(c, now, w, from, to, grounded); a != OK {
		worse(a)
	}

	if res.Action != OK {
		res.SetBack = from // the caller teleports; keep the accepted position
		// Only who insists goes to the ground: lag can cause one or two.
		if res.Hover && count(&p.hovers, now, hoverWindow) >= hoverLimit {
			// The drop counts as a fall, paid on the next move.
			if at, ok := ground(w, from); ok && at.Y < from.Y {
				m.fall += from.Y - at.Y
				m.pos, m.grounded, res.SetBack, res.Dropped = at, true, at, true
			}
		}
		// Falling must still progress, or set backs would hold a player in air.
		m.lastDY, m.lastH = 0, 0
		return res
	}
	// Server side fall distance.
	switch {
	case m.Flying || m.liquid > 0 || m.SlowFall || med.bounce && m.lastDY < 0 && d.Y > 0:
		m.fall = 0
	case d.Y < 0:
		m.fall -= d.Y
	case d.Y > 0 && now.Before(m.kbUntil):
		m.fall = 0
	}
	res.OnGround = grounded
	if grounded {
		res.Landed, m.fall = m.fall, 0
	}
	m.pos, m.grounded, m.lastDY, m.lastH = to, grounded, d.Y, h
	if med.bounce { // slime and beds give the fall speed back
		m.kbUp, m.kbUntil = math.Max(m.kbUp, -d.Y), now.Add(c.KnockbackGrace+min(p.ping, c.MaxPing))
	}
	return res
}

// predicted is the vanilla vertical velocity one tick after v.
func predicted(v float64) float64 { return (v - 0.08) * 0.98 }

// timer compares movement packets (one per client tick at most) with the clock.
func (p *Player) timer(c Config, now time.Time) Action {
	m := &p.move
	if m.timerLast.IsZero() {
		m.timerLast = now
		return OK
	}
	m.balance += 50*time.Millisecond - now.Sub(m.timerLast)
	m.timerLast = now
	m.balance = max(m.balance, -c.TimerCredit)
	if m.balance > c.TimerSlack {
		m.balance = 0
		return p.flag(c, now, Timer, 2, "pacotes de movimento demais")
	}
	return OK
}

func (p *Player) knockback(c Config, now time.Time, w World, pos, d protocol.Vec3) {
	m := &p.move
	k := m.kbPending
	if k == nil {
		return
	}
	k.packets++
	k.rise = math.Max(k.rise, pos.Y-k.startY)
	// A wall takes the push on its axis only.
	blocked := func(x, z float64) bool {
		return w.Collides(world.Box(protocol.Vec3{X: pos.X + x, Y: pos.Y + 0.001, Z: pos.Z + z}, 0.6, 1.798))
	}
	if k.push.X != 0 && blocked(math.Copysign(0.05, k.push.X), 0) {
		k.push.X, k.along = 0, 0
	}
	if k.push.Z != 0 && blocked(0, math.Copysign(0.05, k.push.Z)) {
		k.push.Z, k.along = 0, 0
	}
	// Sneaking at a ledge holds against the push.
	if k.packets == 1 && !supported(w, protocol.Vec3{X: pos.X + k.push.X, Y: k.startY, Z: pos.Z + k.push.Z}) &&
		supported(w, protocol.Vec3{X: pos.X, Y: k.startY, Z: pos.Z}) {
		k.push = protocol.Vec3{}
	}
	// A corner on the way makes the advance anyone's guess.
	if k.packets == 1 && clips(w, protocol.Vec3{X: pos.X, Y: k.startY, Z: pos.Z},
		protocol.Vec3{X: pos.X + k.push.X, Y: pos.Y, Z: pos.Z + k.push.Z}) {
		k.push = protocol.Vec3{}
	}
	// The player's own input takes at most some 0.13 off the first tick.
	needH := 0.0
	if h := math.Hypot(k.push.X, k.push.Z); h >= 0.3 {
		k.along = math.Max(k.along, (d.X*k.push.X+d.Z*k.push.Z)/h)
		needH = math.Min(h-0.18, 0.6*h)
	}
	rose, slid := k.rise >= k.need, k.along >= needH
	switch {
	case rose && slid:
		m.kbPending = nil
	case now.After(k.due) && k.packets >= 5:
		m.kbPending = nil
		// Ceilings, webs and water swallow knockback.
		if m.ceiling == 0 && m.liquid == 0 {
			p.flag(c, now, AntiKnockback, 1, "empurrão ignorado")
		}
	}
}

// clips reports a path entering solid blocks. Already being inside one (a
// block placed on the player) is tolerated.
func clips(w World, from, to protocol.Vec3) bool {
	body := func(v protocol.Vec3) bool {
		return w.Collides(world.Box(protocol.Vec3{X: v.X, Y: v.Y + 0.1, Z: v.Z}, 0.5, 1.3))
	}
	if body(from) {
		return false
	}
	d := to.Sub(from)
	n := int(d.Len()/0.25) + 1
	for i := 1; i <= n; i++ {
		at := from.Add(d.Mul(float64(i) / float64(n)))
		// Stepping up crosses the step's corner; test at the higher feet.
		at.Y = math.Max(at.Y, math.Min(to.Y, from.Y+0.6))
		if body(at) {
			return true
		}
	}
	return false
}

func supported(w World, pos protocol.Vec3) bool {
	const m = 0.33
	return w.Collides(world.AABB{Min: protocol.Vec3{X: pos.X - m, Y: pos.Y - 0.1, Z: pos.Z - m},
		Max: protocol.Vec3{X: pos.X + m, Y: pos.Y + 0.001, Z: pos.Z + m}})
}

// ground is the first place at or below pos where a player can stand; false
// over the void. Block heights are multiples of 1/16.
func ground(w World, pos protocol.Vec3) (protocol.Vec3, bool) {
	const half = 0.3
	for y := math.Floor(pos.Y*16) / 16; y > -64; y -= 1.0 / 16 {
		if w.Collides(world.AABB{Min: protocol.Vec3{X: pos.X - half, Y: y - 0.01, Z: pos.Z - half},
			Max: protocol.Vec3{X: pos.X + half, Y: y - 0.001, Z: pos.Z + half}}) {
			return protocol.Vec3{X: pos.X, Y: y, Z: pos.Z}, true
		}
	}
	return pos, false
}

type medium struct{ slow, ice, bounce bool }

func surroundings(w World, pos protocol.Vec3) medium {
	var out medium
	lo := protocol.Vec3{X: pos.X - 0.31, Y: pos.Y + 0.01, Z: pos.Z - 0.31}.Block()
	hi := protocol.Vec3{X: pos.X + 0.31, Y: pos.Y + 1.8, Z: pos.Z + 0.31}.Block()
	below := protocol.Vec3{X: pos.X, Y: pos.Y - 0.6, Z: pos.Z}.Block().Y
	for x := lo.X; x <= hi.X; x++ {
		for z := lo.Z; z <= hi.Z; z++ {
			for y := below; y <= hi.Y; y++ {
				s := w.Block(protocol.BlockPos{X: x, Y: y, Z: z})
				if s == 0 {
					continue
				}
				name := mcdata.BlockName(s)
				if y < lo.Y {
					out.ice = out.ice || strings.HasSuffix(name, "ice")
					out.bounce = out.bounce || name == "slime_block" || strings.HasSuffix(name, "_bed")
					continue
				}
				switch name {
				case "water", "lava", "ladder", "vine", "cobweb", "scaffolding", "powder_snow", "bubble_column",
					"honey_block", "sweet_berry_bush", "twisting_vines", "twisting_vines_plant", "weeping_vines",
					"weeping_vines_plant", "kelp", "kelp_plant", "seagrass", "tall_seagrass":
					out.slow = true
				default:
					out.slow = out.slow || mcdata.Property(s, "waterlogged") == "true"
				}
			}
		}
	}
	return out
}
