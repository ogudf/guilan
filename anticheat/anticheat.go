// Package anticheat holds the server side checks against hacked clients. It
// never trusts the client: the caller feeds what arrived, and the answer says
// whether to apply it, cancel it, set the player back or kick.
//
// One Player per connection. Its methods are safe for concurrent use, but the
// World passed in must be read by the goroutine that owns it.
package anticheat

import (
	"math"
	"sync"
	"time"
)

// Check identifies a detection.
type Check int

const (
	KillAura Check = iota // aim, sight line, several targets, no swing
	Reach
	AutoClicker
	Fly // also glide, Jesus, spider, high jump
	Speed
	Step
	Timer // also blink
	NoClip
	AntiKnockback
	Place // scaffold, fast place
	Break // nuker, fast break
	Inventory
	checkCount
)

var names = [checkCount]string{"KillAura", "Reach", "AutoClicker", "Fly", "Speed", "Step", "Timer", "NoClip",
	"AntiKnockback", "Scaffold/FastPlace", "Nuker/FastBreak", "Inventory"}

func (c Check) String() string { return names[c] }

// Limit is the violation level behaviour of one check.
type Limit struct {
	Correct float64 // level from which the action is cancelled or set back
	Alert   float64 // level that warns operators
	Kick    float64 // level that kicks; 0 never
	Decay   float64 // levels forgiven per second
}

// Config holds the thresholds.
type Config struct {
	Enabled        bool
	MaxReach       float64 // eye to hitbox, slack included
	MaxBlockReach  float64
	AimSlack       float64 // blocks added around the target for the aim test
	MaxCPS         float64
	MaxSpeed       float64 // average horizontal blocks per tick, no effects
	MaxSpeedBurst  float64 // single tick
	TimerSlack     time.Duration
	TimerCredit    time.Duration // how much of a lag stall is remembered
	LagWindow      time.Duration // extra target history beyond ping
	MaxPing        time.Duration // cap of the compensation
	KnockbackGrace time.Duration
	Limits         [checkCount]Limit
}

// DefaultConfig is tuned to tolerate lag.
func DefaultConfig() Config {
	c := Config{
		Enabled: true, MaxReach: 3.4, MaxBlockReach: 6, AimSlack: 0.6, MaxCPS: 20,
		MaxSpeed: 0.43, MaxSpeedBurst: 0.85,
		TimerSlack: time.Second, TimerCredit: 2 * time.Second,
		LagWindow: 250 * time.Millisecond, MaxPing: 800 * time.Millisecond,
		KnockbackGrace: 600 * time.Millisecond,
	}
	move := Limit{Correct: 3, Alert: 10, Kick: 60, Decay: 0.5}
	fight := Limit{Correct: 1, Alert: 6, Kick: 25, Decay: 0.2}
	soft := Limit{Correct: 1, Alert: 10, Kick: 40, Decay: 0.5}
	c.Limits = [checkCount]Limit{
		KillAura: fight, Reach: fight, AutoClicker: {Correct: 1, Alert: 10, Kick: 60, Decay: 0.5},
		Fly: move, Speed: move, Step: {Correct: 1, Alert: 5, Kick: 30, Decay: 0.2},
		Timer: {Correct: 2, Alert: 6, Kick: 30, Decay: 0.2}, NoClip: {Correct: 1, Alert: 8, Kick: 40, Decay: 0.5},
		AntiKnockback: {Correct: 100, Alert: 3, Kick: 6, Decay: 0.05},
		Place:         soft, Break: soft, Inventory: soft,
	}
	return c
}

// Action is what the caller must do.
type Action int

const (
	OK      Action = iota
	Correct        // cancel the action, or teleport back for movement
	Kick           // disconnect (also cancel)
)

// Violation is reported to operators.
type Violation struct {
	Check  Check
	Level  float64
	Detail string
	Alert  bool // the level just crossed the alert threshold
	Kick   bool
}

// Player is the state kept for one connection.
type Player struct {
	mu     sync.Mutex
	cfg    func() Config
	report func(Violation)

	level   [checkCount]float64
	updated [checkCount]time.Time
	pending []Violation
	ping    time.Duration

	move   moveState
	hovers []time.Time // outlives the set backs that reset move
	combat combatState
	world  interactState
}

// NewPlayer creates the state. cfg nil means defaults; report nil discards.
// report runs after the Player is unlocked, on the calling goroutine.
func NewPlayer(cfg func() Config, report func(Violation)) *Player {
	if cfg == nil {
		d := DefaultConfig()
		cfg = func() Config { return d }
	}
	return &Player{cfg: cfg, report: report}
}

// SetPing sets the measured round trip time.
func (p *Player) SetPing(d time.Duration) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.ping = max(d, 0)
}

// Level returns the current violation level.
func (p *Player) Level(c Check) float64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.level[c]
}

func (p *Player) flag(cfg Config, now time.Time, c Check, weight float64, detail string) Action {
	l := cfg.Limits[c]
	old := p.level[c]
	if !p.updated[c].IsZero() {
		old = math.Max(0, old-now.Sub(p.updated[c]).Seconds()*l.Decay)
	}
	v := old + weight
	p.level[c], p.updated[c] = v, now
	kick := l.Kick > 0 && v >= l.Kick
	p.pending = append(p.pending, Violation{Check: c, Level: v, Detail: detail, Alert: old < l.Alert && v >= l.Alert, Kick: kick})
	switch {
	case kick:
		return Kick
	case v >= l.Correct:
		return Correct
	}
	return OK
}

// unlock releases the lock and delivers the violations.
func (p *Player) unlock() {
	v := p.pending
	p.pending = nil
	p.mu.Unlock()
	if p.report != nil {
		for _, x := range v {
			p.report(x)
		}
	}
}
