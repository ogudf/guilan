package server

import (
	"math/rand/v2"

	"github.com/ogudf/guilan/items"
	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

// Potion effects. What the client simulates by itself (speed, jumps, mining,
// levitation, sight...) needs only the effect packet; the rest runs here.

// EffectEvent is an effect about to be given to a player, by AddEffect, a meal
// or a potion. Cancel it to refuse the effect; the other fields may be changed.
type EffectEvent struct {
	Cancel
	Player    *Player
	Name      string
	Amplifier int8
	Ticks     int32
	Particles bool
}

// EffectActionEvent is an active effect about to do something; cancel it to
// skip this time only, the effect stays. Amount may be changed and depends on
// the effect:
//
//	poison, wither, freezing, instant_damage: damage
//	regeneration, instant_health: health healed
//	hunger: exhaustion
//	saturation: food points
//	absorption, health_boost: extra health
//	fire_resistance: fire damage avoided
//	resistance, strength, weakness, jump_boost: level counted by combat
//	slow_falling: fall damage avoided
//	infested, oozing: mobs spawned
//	weaving: cobwebs placed
//	wind_charged: knockback strength
//	invisibility, glowing: unused
type EffectActionEvent struct {
	Cancel
	Player *Player
	Name   string
	Level  int // 1 = I
	Amount float32
}

const (
	infestedChance = 0.1
	windRadius     = 4
)

// TriggerEffect asks the hooks whether the active effect name may act now, and
// returns the amount they left. It is false if p lacks the effect or it was
// refused. Rules outside this package (see combat) use it.
func (p *Player) TriggerEffect(name string, amount float32) (float32, bool) {
	e := p.effects[mcdata.EffectID(name)]
	if e == nil {
		return 0, false
	}
	return p.effectAction(name, int(e.amplifier)+1, amount)
}

func (p *Player) effectAction(name string, level int, amount float32) (float32, bool) {
	ev := &EffectActionEvent{Player: p, Name: name, Level: level, Amount: amount}
	ask(&p.s.Hooks.EffectAction, ev)
	return ev.Amount, !ev.Cancelled
}

// manualEffects reports a world that runs its own game: effects are only shown.
func (p *Player) manualEffects() bool { return p.Entity.world != nil && p.Entity.world.Manual }

// vulnerable reports whether harmful effects act on the player now.
func (p *Player) vulnerable() bool {
	m := p.GameMode()
	return !p.restricted && m != protocol.Creative && m != protocol.Spectator
}

// AddEffect applies a potion effect by name for ticks (0 or less lasts until
// removed), replacing the one of the same name. instant_health and
// instant_damage act once and are not kept. It reports false if a hook
// refused.
func (p *Player) AddEffect(name string, amplifier int8, ticks int32, particles bool) bool {
	ev := &EffectEvent{Player: p, Name: name, Amplifier: amplifier, Ticks: ticks, Particles: particles}
	ask(&p.s.Hooks.Effect, ev)
	if ev.Cancelled {
		return false
	}
	name = ev.Name
	id := mcdata.EffectID(name)
	level := max(1, int(ev.Amplifier)+1)
	if items.Instant(name) {
		p.instantEffect(name, level)
		return true
	}
	flags := int8(4) // icon
	if ev.Particles {
		flags |= 2
	}
	if old := p.effects[id]; old != nil {
		p.endEffect(name, old)
	}
	e := &effect{amplifier: ev.Amplifier, ticks: ev.Ticks, flags: flags}
	p.effects[id] = e
	p.Send(&protocol.EntityEffect{EntityID: p.eid(), Effect: id, Amplifier: e.amplifier, Ticks: e.ticks, Flags: flags})
	if !p.manualEffects() {
		p.startEffect(name, level, e)
	}
	p.clampHealth()
	return true
}

func (p *Player) instantEffect(name string, level int) {
	if p.manualEffects() || p.health <= 0 {
		return
	}
	harm := name == "instant_damage"
	if harm && !p.vulnerable() {
		return
	}
	// Beyond this the amount overflows; it is already far past any health.
	amount, ok := p.effectAction(name, level, float32(items.InstantAmount(name, min(level, 16))))
	switch {
	case !ok || !(amount > 0):
	case harm:
		p.Damage(amount, nil)
	default:
		p.SetHealth(p.health + amount)
	}
}

// startEffect does what an effect changes for as long as it lasts.
func (p *Player) startEffect(name string, level int, e *effect) {
	switch name {
	case "invisibility", "glowing":
		flag := effectFlag(name)
		if p.meta.Flags&flag == 0 {
			if _, ok := p.effectAction(name, level, 0); ok {
				e.flagged = true
				p.setFlag(flag, true)
			}
		}
	case "absorption":
		if a, ok := p.effectAction(name, level, float32(4*level)); ok {
			p.setAbsorption(a)
		}
	case "health_boost":
		if a, ok := p.effectAction(name, level, float32(4*level)); ok && a > 0 {
			p.healthBoost = a
			p.sendMaxHealth()
		}
	}
}

// endEffect undoes startEffect.
func (p *Player) endEffect(name string, e *effect) {
	switch name {
	case "invisibility", "glowing":
		if e.flagged {
			p.setFlag(effectFlag(name), false)
		}
	case "absorption":
		p.setAbsorption(0)
	case "health_boost":
		if p.healthBoost != 0 {
			p.healthBoost = 0
			p.sendMaxHealth()
		}
	}
}

func effectFlag(name string) byte {
	if name == "glowing" {
		return protocol.FlagGlowing
	}
	return protocol.FlagInvisible
}

// maxHealth is 20 plus the health boost.
func (p *Player) maxHealth() float32 { return 20 + p.healthBoost }

func (p *Player) sendMaxHealth() {
	p.Send(&protocol.EntityAttributes{EntityID: p.eid(), Attributes: []protocol.Attribute{
		{Key: "generic.max_health", Value: float64(p.maxHealth())},
	}})
}

// clampHealth drops the health a boost no longer holds.
func (p *Player) clampHealth() {
	if p.health > p.maxHealth() {
		p.SetHealth(p.maxHealth())
	}
}

// tickEffect runs one tick of an active effect.
func (p *Player) tickEffect(id int8, e *effect) {
	e.age++
	if p.health <= 0 || p.manualEffects() {
		return
	}
	name, level := mcdata.EffectName(id), max(1, int(e.amplifier)+1)
	switch name {
	case "regeneration", "poison", "wither":
		change := items.PeriodicHealth(name, min(level, 16), int(e.age), float64(p.health))
		switch {
		case change > 0 && p.health < p.maxHealth():
			if a, ok := p.effectAction(name, level, float32(change)); ok && a > 0 {
				p.SetHealth(p.health + a)
			}
		case change < 0 && p.vulnerable():
			p.effectDamage(name, level, float32(-change))
		}
	case "freezing":
		if e.age%40 == 0 && p.vulnerable() {
			p.effectDamage(name, level, items.FreezeDamage)
		}
	case "hunger":
		if p.exhausts() {
			if a, ok := p.effectAction(name, level, 0.005*float32(level)); ok {
				p.exhaust(a, ExhaustEffect)
			}
		}
	case "saturation":
		if p.HungerEnabled() && (p.food < maxFood || p.hunger.saturation < float32(p.food)) {
			if a, ok := p.effectAction(name, level, float32(level)); ok && a > 0 {
				p.changeFood(p.food+int32(a), p.hunger.saturation+2*a, FoodSaturationEffect)
			}
		}
	}
}

func (p *Player) effectDamage(name string, level int, amount float32) {
	if a, ok := p.effectAction(name, level, amount); ok {
		p.Damage(a, nil)
	}
}

// hurtEffects runs what a player's effects do when damage is taken.
func (p *Player) hurtEffects() {
	e := p.effects[mcdata.EffectID("infested")]
	if e == nil || p.manualEffects() || p.health <= 0 || rand.Float64() >= infestedChance {
		return
	}
	if a, ok := p.effectAction("infested", int(e.amplifier)+1, float32(1+rand.IntN(2))); ok {
		p.spawnAround("silverfish", int(a))
	}
}

// deathEffects runs what a player's effects do on death.
func (p *Player) deathEffects() {
	w := p.Entity.world
	if w == nil || p.manualEffects() {
		return
	}
	if a, ok := p.TriggerEffect("oozing", 2); ok {
		p.spawnAround("slime", int(a))
	}
	if a, ok := p.TriggerEffect("weaving", 3); ok && !p.protected() {
		at := p.loc.Block()
		for _, i := range rand.Perm(9) {
			if pos := at.Add(int32(i%3-1), 0, int32(i/3-1)); a >= 1 && w.Block(pos) == 0 {
				w.SetBlock(pos, mcdata.State("cobweb"))
				a--
			}
		}
	}
	if a, ok := p.TriggerEffect("wind_charged", 1.2); ok {
		w.Sound("entity.breeze.wind_burst", p.loc.Vec3, 1, 1)
		for _, o := range w.EntitiesNear(p.loc.Vec3, windRadius) {
			if o != p.Entity && o.Living() {
				o.Knockback(p.loc.Vec3, float64(a))
			}
		}
	}
}

func (p *Player) spawnAround(typ string, n int) {
	for range min(n, 16) {
		p.Entity.world.SpawnType(typ, p.loc) // a type this build lacks is skipped
	}
}
