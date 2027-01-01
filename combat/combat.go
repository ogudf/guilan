// Package combat applies the vanilla rules to fights that happen in ordinary
// worlds: melee between players and mobs, armor, the moments without damage
// after a hit, shields, fire, falls, being in combat and who gets the credit
// for a kill.
package combat

import (
	"math/rand/v2"
	"strings"
	"sync"

	"github.com/ogudf/guilan/items"
	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

const (
	immuneTicks = server.TickRate / 2
	shieldWarm  = 5                   // ticks raised before it blocks
	shieldDown  = 5 * server.TickRate // after an axe
	burnEvery   = server.TickRate
)

// Options are all optional. The functions run on the goroutine of the world
// where the fight happens.
type Options struct {
	// Active selects the worlds these rules govern; nil means all.
	Active func(*server.World) bool
	// CanHurt refuses fights: teams, safe zones, levels.
	CanHurt func(attacker, victim *server.Entity) bool
	// Dealt and Taken scale damage, before and after armor; 0 counts as 1.
	Dealt func(attacker, victim *server.Entity) float64
	Taken func(victim *server.Entity) float64
	// FallDamage hurts players who land from high up.
	FallDamage bool
	// BlockDamage applies what blocks do to players and mobs, as vanilla:
	// fire, campfires, lava, magma, cactus, berry bushes, wither roses, powder
	// snow, drowning and suffocation. Water puts fire out, and hay, honey,
	// beds and slime soften falls. Each one goes through Hooks.BlockContact.
	BlockDamage bool
	// Wear wears out weapons and armor.
	Wear bool
	// Combat is for how many ticks a player counts as fighting after giving or
	// taking a hit from another entity; 0 means 5 seconds.
	Combat int
	// Died is told of each death: killer is the last player who hit while the
	// victim was in combat (nil if none) and shares is the part of the damage
	// each attacker dealt, by player ID. Healing or respawning is the game's.
	Died func(victim *server.Entity, killer *server.Player, shares map[protocol.UUID]float64)
}

// Hit is one application of damage.
type Hit struct {
	Amount    float64        // before armor
	Source    *server.Entity // nil for the environment
	Kind      items.DamageSource
	From      protocol.Vec3 // where it came from, for knockback and shields
	Knockback float64       // strength away from From
	Fire      int           // ticks the victim burns
	Axe       bool          // disables a shield
}

type state struct {
	immune, fighting, burn int64
	swing                  int64
	charge                 float64
	last                   *server.Player
	damage                 map[protocol.UUID]float64
	peak                   float64
	glide                  float64 // where slow falling last was
	slowed                 bool
	spent, frozen          int           // ticks without air, ticks in powder snow
	at                     protocol.Vec3 // where it was on the last tick
}

// Manager keeps the fights of a server.
type Manager struct {
	s   *server.Server
	opt Options

	// By world, so that each one only touches its own entities.
	mu sync.Mutex
	m  map[*server.World]map[*server.Entity]*state
}

// Attach registers the hooks; call it in Setup, before the game's own Attack
// hooks. It takes over melee damage in the active worlds.
func Attach(s *server.Server, opt Options) *Manager {
	if opt.Combat <= 0 {
		opt.Combat = 5 * server.TickRate
	}
	c := &Manager{s: s, opt: opt, m: map[*server.World]map[*server.Entity]*state{}}
	h := &s.Hooks
	h.Attack.Default(server.Pass(c.melee))
	h.Tick.Always(server.Pass(c.tick))
	h.Move.Default(server.Pass(c.move))
	h.Teleport.Always(server.Pass2(func(p *server.Player, l protocol.Location) {
		s := c.state(p.World(), p.Entity)
		s.peak, s.slowed = l.Y, false
	}))
	h.LeaveWorld.Always(server.Pass2(func(p *server.Player, w *server.World) { c.forget(w, p.Entity) }))
	h.WorldRemoved.Always(server.Pass(func(w *server.World) {
		c.mu.Lock()
		defer c.mu.Unlock()
		delete(c.m, w)
	}))
	return c
}

func (c *Manager) active(w *server.World) bool {
	return w != nil && (c.opt.Active == nil || c.opt.Active(w))
}

func (c *Manager) state(w *server.World, e *server.Entity) *state {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.m[w] == nil {
		c.m[w] = map[*server.Entity]*state{}
	}
	s := c.m[w][e]
	if s == nil {
		s = &state{swing: -1 << 30, peak: e.Location().Y}
		c.m[w][e] = s
	}
	return s
}

func (c *Manager) peek(w *server.World, e *server.Entity) *state {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.m[w][e]
}

func (c *Manager) forget(w *server.World, e *server.Entity) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.m[w], e)
}

// Reset ends the fight of an entity, as after a respawn. Like the other
// methods, call it on the goroutine of the entity's world.
func (c *Manager) Reset(e *server.Entity) {
	c.forget(e.World(), e)
	e.SetOnFire(false)
}

// InCombat reports whether p is still fighting.
func (c *Manager) InCombat(p *server.Player) bool {
	w := p.World()
	s := c.peek(w, p.Entity)
	return s != nil && w.Age() < s.fighting
}

func armor(e *server.Entity) []protocol.ItemStack {
	return []protocol.ItemStack{e.Equipment(protocol.EquipHead), e.Equipment(protocol.EquipChest),
		e.Equipment(protocol.EquipLegs), e.Equipment(protocol.EquipFeet)}
}

func orOne(f float64) float64 {
	if f == 0 {
		return 1
	}
	return f
}

// Hurt applies a hit by the rules and reports whether it did damage.
func (c *Manager) Hurt(v *server.Entity, h Hit) bool {
	w := v.World()
	if !c.active(w) || !v.Alive() || !v.Living() || v.Health() <= 0 {
		return false
	}
	p := v.Player()
	if p != nil && (p.GameMode() == protocol.Creative || p.GameMode() == protocol.Spectator || p.Restricted()) {
		return false
	}
	if h.Source != nil && h.Source != v && c.opt.CanHurt != nil && !c.opt.CanHurt(h.Source, v) {
		return false
	}
	s, now := c.state(w, v), w.Age()
	// Fire ticks on its own clock.
	if h.Kind != items.DamageBurn && now < s.immune {
		return false
	}
	if p != nil && c.blocked(p, h) {
		s.immune = now + immuneTicks
		c.fight(w, v, h.Source, now)
		return false
	}
	amount := h.Amount
	if p != nil && (h.Kind == items.DamageFire || h.Kind == items.DamageBurn) {
		if _, ok := p.TriggerEffect("fire_resistance", float32(amount)); ok {
			return false
		}
	}
	if h.Source != nil && c.opt.Dealt != nil {
		amount *= orOne(c.opt.Dealt(h.Source, v))
	}
	resistance := 0
	if p != nil {
		resistance = effectLevel(p, "resistance")
	}
	worn := armor(v)
	amount = items.Defend(worn, amount, h.Kind, resistance, 0)
	if c.opt.Taken != nil {
		amount *= orOne(c.opt.Taken(v))
	}
	before := float64(v.Health())
	// Recorded first: a death runs the game's callbacks inside Damage.
	c.fight(w, v, h.Source, now)
	var by protocol.UUID
	share := 0.0
	if h.Source != nil && h.Source.Player() != nil && h.Source != v {
		if s.damage == nil {
			s.damage = map[protocol.UUID]float64{}
		}
		s.last = h.Source.Player()
		by, share = s.last.ID(), max(0, min(amount, before))
		s.damage[by] += share
	}
	if h.Knockback > 0 {
		v.Knockback(h.From, h.Knockback*items.KnockbackScale(worn))
	}
	// The game may heal or respawn inside OnDeath, so health alone cannot say
	// whether this hit killed.
	dead, own := false, v.OnDeath
	v.OnDeath = func(e, source *server.Entity) {
		dead = true
		if own != nil {
			own(e, source)
		}
	}
	hurt := v.Damage(float32(amount), h.Source)
	v.OnDeath = own
	if !hurt {
		// Refused hits earn no share; the knockback still counts for the kill.
		if share > 0 {
			s.damage[by] -= share
		}
		return false
	}
	if h.Kind != items.DamageBurn {
		s.immune = now + immuneTicks
	}
	if h.Fire > 0 && !dead {
		c.Ignite(v, h.Fire)
	}
	if p != nil && c.opt.Wear && h.Kind <= items.DamageExplosion {
		for _, slot := range []int{server.SlotHelmet, server.SlotChestplate, server.SlotLeggings, server.SlotBoots} {
			wear(p, slot, max(1, int(h.Amount/4)))
		}
	}
	if dead {
		c.died(w, v, s, now)
	}
	return true
}

func wear(p *server.Player, slot, n int) {
	it := p.Inventory().Get(slot)
	before := it
	items.Wear(&it, n, rand.Float64())
	if it.Damage != before.Damage || it.Empty() != before.Empty() {
		p.Inventory().Set(slot, it)
	}
}

func (c *Manager) fight(w *server.World, v, source *server.Entity, now int64) {
	if source == nil || source == v {
		return
	}
	c.state(w, v).fighting = now + int64(c.opt.Combat)
	if source.Player() != nil {
		c.state(w, source).fighting = now + int64(c.opt.Combat)
	}
}

func (c *Manager) died(w *server.World, v *server.Entity, s *state, now int64) {
	var killer *server.Player
	if now < s.fighting {
		killer = s.last
	}
	total := 0.0
	for _, d := range s.damage {
		total += d
	}
	shares := map[protocol.UUID]float64{}
	for id, d := range s.damage {
		if d > 0 && total > 0 {
			shares[id] = d / total
		}
	}
	c.forget(w, v)
	v.SetOnFire(false)
	if c.opt.Died != nil {
		c.opt.Died(v, killer, shares)
	}
}

// blocked raises p's shield against a hit, if it faces it.
func (c *Manager) blocked(p *server.Player, h Hit) bool {
	using, ticks := p.UsingItem()
	main, _ := p.Inventory().Hand(protocol.MainHand)
	off, _ := p.Inventory().Hand(protocol.OffHand)
	if !using || ticks < shieldWarm || items.Name(main) != "shield" && items.Name(off) != "shield" ||
		h.Kind > items.DamageExplosion || p.CooldownLeft("combat.shield") > 0 {
		return false
	}
	at := p.Location()
	look, from := protocol.Location{Yaw: at.Yaw}.Direction(), h.From.Sub(at.Vec3)
	if look.X*from.X+look.Z*from.Z <= 0 {
		return false
	}
	p.World().Sound("item.shield.block", at.Vec3, 1, 1)
	if h.Axe {
		p.Cooldown("combat.shield", shieldDown)
		p.StopUsing()
		p.ItemCooldown("shield", shieldDown)
		p.World().Sound("item.shield.break", at.Vec3, 1, 1)
	}
	return true
}

// Ignite sets an entity on fire for ticks; it loses health each second.
func (c *Manager) Ignite(e *server.Entity, ticks int) {
	w := e.World()
	if !c.active(w) || !e.Living() || ticks <= 0 {
		return
	}
	s := c.state(w, e)
	s.burn = max(s.burn, w.Age()+int64(ticks))
	e.SetOnFire(true)
}

func (c *Manager) tick(w *server.World) {
	if !c.active(w) {
		return
	}
	now := w.Age()
	if c.opt.BlockDamage && !w.Manual {
		c.touch(w, now)
	}
	c.mu.Lock()
	var burning []*server.Entity
	for e, s := range c.m[w] {
		switch {
		case !e.Alive() && e.Player() == nil:
			delete(c.m[w], e)
		case s.burn > 0:
			burning = append(burning, e)
		}
	}
	c.mu.Unlock()
	for _, e := range burning {
		s := c.peek(w, e)
		if s == nil {
			continue
		}
		if c.opt.BlockDamage && wet(w, e) {
			s.burn = 0
			e.SetOnFire(false)
			continue
		}
		left := s.burn - now
		if left%burnEvery == 0 {
			var source *server.Entity
			if s.last != nil && s.last.World() == w && now < s.fighting {
				source = s.last.Entity
			}
			c.Hurt(e, Hit{Amount: 1, Kind: items.DamageBurn, Source: source, From: e.Location().Vec3})
		}
		if left <= 0 {
			s.burn = 0
			e.SetOnFire(false)
		}
	}
}

func (c *Manager) move(e *server.MoveEvent) {
	p := e.Player
	if !c.opt.FallDamage || e.Cancelled || !c.active(p.World()) {
		return
	}
	s := c.state(p.World(), p.Entity)
	_, slow := p.Effect("slow_falling")
	in := p.World().Block(e.To.Block())
	switch {
	case p.Flying() || soft(in) || c.opt.BlockDamage && mcdata.BlockName(in) == "powder_snow":
		s.peak, s.slowed = e.To.Y, false
	case e.OnGround:
		// A fall that outlived slow falling counts from where it ended.
		if !slow && s.slowed {
			s.peak = min(s.peak, s.glide)
		}
		if d := s.peak - e.To.Y - 3; d > 0 {
			d -= float64(effectLevel(p, "jump_boost"))
			if d > 0 {
				amount := float64(int(d + 0.999))
				if c.opt.BlockDamage {
					amount = cushion(p, e.To.Vec3, amount)
				}
				if _, ok := p.TriggerEffect("slow_falling", float32(amount)); amount > 0 && !ok {
					c.Hurt(p.Entity, Hit{Amount: amount, Kind: items.DamageFall, From: e.To.Vec3})
				}
			}
		}
		s.peak, s.slowed = e.To.Y, false
	default:
		s.peak = max(s.peak, e.To.Y)
		if slow {
			s.glide, s.slowed = e.To.Y, true
		}
	}
}

// effectLevel is the level of an effect that counts now, 0 without it or if a
// hook refused.
func effectLevel(p *server.Player, name string) int {
	a, ok := p.Effect(name)
	if !ok {
		return 0
	}
	n, ok := p.TriggerEffect(name, float32(int(a)+1))
	if !ok {
		return 0
	}
	return int(n)
}

func (c *Manager) melee(e *server.InteractEvent) {
	p, v := e.Player, e.Target
	w := p.World()
	if e.Cancelled || !c.active(w) || !v.Living() || v.Invulnerable {
		return
	}
	s, now := c.state(w, p.Entity), w.Age()
	weapon := p.Inventory().HeldItem()
	// A sweep uses the charge of the swing that caused it.
	if !e.Sweep {
		s.charge = items.Charge(int(now-s.swing), items.WeaponOf(items.Name(weapon)).Speed)
		s.swing = now
	}
	in := items.MeleeInput{Weapon: weapon, Charge: s.charge, OnGround: p.OnGround(), Sprinting: p.Sprinting(), Target: v.TypeName()}
	in.Strength, in.Weakness = effectLevel(p, "strength"), effectLevel(p, "weakness")
	if peak := s.peak - p.Location().Y; !in.OnGround && peak > 0 {
		in.FallDistance = peak
	}
	r := items.Melee(in)
	at := p.Location().Vec3
	h := Hit{Amount: r.Damage, Source: p.Entity, From: at, Knockback: 0.4 + 0.4*r.Knockback, Fire: r.FireTicks, Axe: r.BreakShield}
	if e.Sweep {
		h = Hit{Amount: max(1, r.Sweep), Source: p.Entity, From: at, Knockback: 0.4}
	}
	if !c.Hurt(v, h) || e.Sweep {
		return
	}
	sound := "entity.player.attack.strong"
	if r.Critical {
		sound = "entity.player.attack.crit"
		w.SendViewers(v, &protocol.Animation{EntityID: v.EntityID(), Kind: 4})
	}
	w.Sound(sound, v.Location().Vec3, 0.8, 1)
	if c.opt.Wear {
		n := 2
		if name := items.Name(weapon); strings.HasSuffix(name, "_sword") {
			n = 1
		}
		wear(p, server.SlotHotbar+p.Inventory().Held(), n)
	}
}

func soft(state uint16) bool {
	switch mcdata.BlockName(state) {
	case "water", "lava", "cobweb", "ladder", "vine", "scaffolding":
		return true
	}
	return false
}
