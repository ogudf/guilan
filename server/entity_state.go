package server

import (
	"fmt"
	"math"

	"github.com/ogudf/guilan/items"
	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

// Entity types a game cannot spawn with this API: players need a tab entry
// (use Server.AddVirtualPlayer), the others have their own spawn packets.
var unspawnable = map[string]bool{"player": true, "painting": true, "experience_orb": true}

// SpawnType creates and spawns an entity by name, for names that come from
// outside the code (commands, configuration): unlike NewEntity it returns an
// error instead of panicking. World goroutine.
func (w *World) SpawnType(typ string, loc protocol.Location) (*Entity, error) {
	id, ok := mcdata.LookupEntity(typ)
	if !ok || unspawnable[mcdata.EntityName(id)] {
		return nil, fmt.Errorf("server: cannot spawn entity %q", typ)
	}
	return w.Spawn(NewEntity(mcdata.EntityName(id), loc)), nil
}

// TypeName is the name of the entity type ("zombie").
func (e *Entity) TypeName() string { return mcdata.EntityName(e.Type) }

// Living reports mobs, armor stands and players: what has health and equipment.
func (e *Entity) Living() bool { return e.player != nil || e.living() }

// Alive is false once the entity died or was removed.
func (e *Entity) Alive() bool { return e.world != nil && !e.dead }

// Age is the number of ticks since the entity was spawned.
func (e *Entity) Age() int { return e.age }

// ---- position ----

// Teleport moves the entity within its world; a passenger dismounts first. For
// players it is Entity.Player().Teleport.
func (e *Entity) Teleport(loc protocol.Location) {
	if e.player != nil {
		e.player.Teleport(nil, loc)
		return
	}
	e.Dismount()
	e.loc, e.stuck, e.onGround = loc, false, false
}

// SetRotation turns a non-player entity, in degrees.
func (e *Entity) SetRotation(yaw, pitch float32) {
	if e.player == nil {
		e.loc.Yaw, e.loc.Pitch = yaw, pitch
	}
}

// Eye is where the entity looks from.
func (e *Entity) Eye() protocol.Vec3 {
	_, h := e.Size()
	return e.loc.Add(protocol.Vec3{Y: h * 0.85})
}

// LookAt turns a non-player entity towards a point.
func (e *Entity) LookAt(at protocol.Vec3) {
	d := at.Sub(e.Eye())
	flat := math.Hypot(d.X, d.Z)
	if flat == 0 && d.Y == 0 {
		return
	}
	e.SetRotation(float32(math.Atan2(-d.X, d.Z)*180/math.Pi), float32(-math.Atan2(d.Y, flat)*180/math.Pi))
}

// ---- appearance ----

func (e *Entity) setFlag(bit byte, on bool) {
	e.UpdateMeta(func(m *protocol.Metadata) {
		if m.Flags &^= bit; on {
			m.Flags |= bit
		}
	})
}

// SetInvisible hides the model (not the equipment).
func (e *Entity) SetInvisible(on bool) { e.setFlag(protocol.FlagInvisible, on) }

// SetGlowing outlines the entity through walls.
func (e *Entity) SetGlowing(on bool) { e.setFlag(protocol.FlagGlowing, on) }

// SetOnFire shows flames; no damage is applied.
func (e *Entity) SetOnFire(on bool) { e.setFlag(protocol.FlagFire, on) }

// SetCustomName names the entity; always shows the name even when the
// crosshair is elsewhere. The zero Text removes it. Clients ignore it on
// players.
func (e *Entity) SetCustomName(name protocol.Text, always bool) {
	e.UpdateMeta(func(m *protocol.Metadata) {
		if name.Text == "" && len(name.Extra) == 0 {
			m.CustomName, m.NameVisible = nil, false
			return
		}
		m.CustomName, m.NameVisible = &name, always
	})
}

// SetPose changes the pose (protocol.PoseSleeping...).
func (e *Entity) SetPose(pose int32) { e.UpdateMeta(func(m *protocol.Metadata) { m.Pose = pose }) }

// SetSilent mutes the sounds the client makes for the entity.
func (e *Entity) SetSilent(on bool) { e.UpdateMeta(func(m *protocol.Metadata) { m.Silent = on }) }

// SetNoGravity stops gravity, on the client and in the server physics.
func (e *Entity) SetNoGravity(on bool) { e.UpdateMeta(func(m *protocol.Metadata) { m.NoGravity = on }) }

// Equipment in a slot (protocol.EquipMainHand...).
func (e *Entity) Equipment(slot int) protocol.ItemStack {
	if slot < 0 || slot >= protocol.EquipCount {
		return protocol.ItemStack{}
	}
	if e.player != nil {
		return e.player.inv.equipment()[slot]
	}
	return e.equip[slot]
}

// ---- visibility ----

// Hide removes the entity from one player's screen until Show.
func (e *Entity) Hide(p *Player) {
	if e.hidden == nil {
		e.hidden = map[int32]bool{}
	}
	e.hidden[p.eid()] = true
}

// Show undoes Hide. VisibleTo and Hooks.CanSee still apply.
func (e *Entity) Show(p *Player) { delete(e.hidden, p.eid()) }

// ---- health ----

// DamageEvent is damage about to be applied; cancel it or change Amount.
type DamageEvent struct {
	Cancel
	Entity *Entity
	Source *Entity // may be nil
	Amount float32
}

// BlockContactEvent is a block about to act on who touches it: lava, a lit
// campfire, water over the eyes... Cancel it to spare the entity this time, or
// change what it does. Package combat publishes it.
type BlockContactEvent struct {
	Cancel
	Entity    *Entity
	Pos       protocol.BlockPos
	State     uint16
	Damage    float32 // before armor; 0 for none
	Kind      items.DamageSource
	Fire      int    // ticks the entity burns, if the damage gets through
	Effect    string // potion effect given to a player, "" none
	Amplifier int8
	Ticks     int32 // duration of Effect
}

const deathTicks = TickRate // the client's death animation

// Health in half hearts; 0 for objects.
func (e *Entity) Health() float32 {
	if e.player != nil {
		return e.player.health
	}
	return e.health
}

// MaxHealth of the entity.
func (e *Entity) MaxHealth() float32 {
	if e.player != nil {
		return e.player.maxHealth()
	}
	return e.maxHealth
}

// SetMaxHealth changes the maximum of a non-player entity and heals it. It
// also gives health to objects, which can then be damaged.
func (e *Entity) SetMaxHealth(h float32) {
	if e.player == nil && h > 0 {
		e.maxHealth = h
		e.SetHealth(h)
	}
}

// SetHealth changes health without events; at 0 a non-player dies.
func (e *Entity) SetHealth(h float32) {
	if e.player != nil {
		e.player.SetHealth(h)
		return
	}
	if e.dead || e.maxHealth <= 0 || h != h { // NaN would never die
		return
	}
	e.health = max(0, min(e.maxHealth, h))
	if e.living() {
		e.UpdateMeta(func(m *protocol.Metadata) { m.Health = e.health })
	}
	if e.health == 0 {
		e.die(nil)
	}
}

// Damage hurts the entity: OnDamage may refuse, viewers see the flash, and at
// zero health OnDeath runs and a non-player is removed after its death
// animation. Players only lose health (and get OnDeath): respawn is the
// game's. source may be nil. It reports whether damage was done.
func (e *Entity) Damage(amount float32, source *Entity) bool {
	w := e.world
	if w == nil || e.dead || e.Invulnerable || !(amount > 0) || e.MaxHealth() <= 0 || e.Health() <= 0 {
		return false
	}
	ev := &DamageEvent{Entity: e, Source: source, Amount: amount}
	if e.OnDamage != nil {
		e.guard(func() { e.OnDamage(ev) })
	}
	if ev.Cancelled || !(ev.Amount > 0) || e.world != w || e.dead {
		return false
	}
	hurt := &protocol.EntityHurt{EntityID: e.id}
	if source != nil {
		hurt.SourceID = source.id
	}
	w.SendViewers(e, hurt)
	if p := e.player; p != nil {
		p.Send(hurt)
		soaked := min(p.hunger.absorption, ev.Amount)
		p.setAbsorption(p.hunger.absorption - soaked)
		p.exhaust(0.1, ExhaustHurt)
		// A hit this tick or the last one is the attacker's own swing.
		if a := source; a != nil && a != e && a.player != nil && a.world == w && a.player.ticks-a.player.swungAt <= 1 {
			a.player.exhaust(0.1, ExhaustAttack)
		}
		p.SetHealth(p.health - (ev.Amount - soaked))
		p.hurtEffects()
		if p.health <= 0 {
			if source != nil && source.player != nil && source != e {
				source.player.killed(e)
			}
			if source != nil && source != e {
				p.killedBy()
			}
			if e.OnDeath != nil {
				e.guard(func() { e.OnDeath(e, source) })
			}
		}
		return true
	}
	e.health = max(0, e.health-ev.Amount)
	if e.living() {
		e.UpdateMeta(func(m *protocol.Metadata) { m.Health = e.health })
	}
	if e.health == 0 {
		e.die(source)
	}
	return true
}

// Kill makes a non-player entity die now, even an invulnerable one.
func (e *Entity) Kill() {
	if e.player == nil && e.world != nil && !e.dead {
		e.health = 0
		e.die(nil)
	}
}

func (e *Entity) die(source *Entity) {
	w := e.world
	if w == nil || e.dead {
		return
	}
	e.dead, e.deadFor = true, 0
	e.vel, e.nav = protocol.Vec3{}, navigation{}
	for _, r := range e.Passengers() {
		r.Dismount()
	}
	e.Dismount()
	living := e.living()
	if living && source != nil && source.player != nil {
		source.player.killed(e)
	}
	if living {
		w.SendViewers(e, &protocol.EntityStatus{EntityID: e.id, Status: protocol.StatusDeath})
	}
	if e.OnDeath != nil {
		e.guard(func() { e.OnDeath(e, source) })
	}
	if !living && e.world == w && e.dead {
		w.despawn(e)
	}
}

// Knockback pushes the entity away from a point.
func (e *Entity) Knockback(from protocol.Vec3, strength float64) {
	d := e.loc.Sub(from)
	d.Y = 0
	v := d.Normalize().Mul(strength)
	// As in vanilla, only a grounded target is lifted; in the air it keeps
	// falling, so hits cannot juggle it.
	switch {
	case e.onGround:
		v.Y = min(0.4, strength)
	case e.player != nil:
		v.Y = max(-3.9, min(3.9, e.player.dy))
	default:
		v.Y = e.vel.Y
	}
	e.SetVelocity(v)
}

// guard runs a game callback so that a panic in it stays contained.
func (e *Entity) guard(fn func()) {
	if w := e.world; w != nil {
		w.actor.guard(fn, w.panicked)
	}
}
