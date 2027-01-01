// Package mobs has ready behaviours for the entities of a game. Everything
// here runs on the goroutine of the entity's world.
package mobs

import (
	"math"
	"strconv"

	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/world"
)

// Chaser hunts the nearest player in its area and hits it.
type Chaser struct {
	Area  world.AABB    // empty means anywhere within Sight
	Home  protocol.Vec3 // where it returns if it gets out of Area
	Sight float64       // 0 means 16 blocks
	Speed float64       // blocks per tick
	Reach float64       // 0 means 1.8
	Every int           // ticks between hits, 0 means one second
	// Target filters who is hunted; nil hunts players in survival or adventure.
	Target func(*server.Player) bool
	// Hit hurts the target (required): combat.Manager.Hurt, or Entity.Damage.
	Hit func(mob *server.Entity, target *server.Player)
	// Recover refills the health once a second while there is no target.
	Recover bool
	// Name, if set, is shown over the mob with its health.
	Name protocol.Text
}

// Start makes e behave so, replacing its Tick. It needs physics, and gets
// server.MobPhysics if it has none.
func (c Chaser) Start(e *server.Entity) {
	if e.Physics == nil {
		e.Physics = server.MobPhysics()
	}
	if c.Sight == 0 {
		c.Sight = 16
	}
	if c.Reach == 0 {
		c.Reach = 1.8
	}
	if c.Every == 0 {
		c.Every = server.TickRate
	}
	bounded := c.Area != (world.AABB{})
	inside := func(v protocol.Vec3) bool {
		return !bounded || v.X >= c.Area.Min.X && v.X < c.Area.Max.X && v.Y >= c.Area.Min.Y && v.Y < c.Area.Max.Y &&
			v.Z >= c.Area.Min.Z && v.Z < c.Area.Max.Z
	}
	wait, age, shown := 0, 0, float32(-1)
	e.Tick = func(e *server.Entity) {
		age++
		wait = max(0, wait-1)
		if c.Name.Text != "" && e.Health() != shown {
			shown = e.Health()
			HealthTag(e, c.Name)
		}
		at := e.Location().Vec3
		if !inside(at) {
			e.Teleport(protocol.Location{Vec3: c.Home})
			return
		}
		var target *server.Player
		best := c.Sight
		for _, p := range e.World().Players() {
			mode := p.GameMode()
			ok := mode == protocol.Survival || mode == protocol.Adventure
			if c.Target != nil {
				ok = c.Target(p)
			}
			if d := p.Location().Distance(at); ok && p.Health() > 0 && d <= best && inside(p.Location().Vec3) {
				target, best = p, d
			}
		}
		if target == nil {
			e.StopMoving()
			if c.Recover && age%server.TickRate == 0 && e.Health() < e.MaxHealth() {
				e.SetHealth(e.MaxHealth())
			}
			return
		}
		e.LookAt(target.Eye())
		if best > c.Reach*0.7 {
			if age%5 == 0 || !e.Moving() {
				e.MoveTo(target.Location().Vec3, c.Speed)
			}
		} else {
			e.StopMoving()
		}
		if best <= c.Reach && wait == 0 && c.Hit != nil {
			wait = c.Every
			e.World().SendViewers(e, &protocol.Animation{EntityID: e.EntityID()})
			c.Hit(e, target)
		}
	}
}

// HealthTag writes "name · health❤" over an entity.
func HealthTag(e *server.Entity, name protocol.Text) {
	name.Text += " · " + strconv.Itoa(int(math.Ceil(float64(e.Health())))) + "❤"
	e.SetCustomName(name, true)
}

// Respawn spawns a mob and another one ticks after each dies, until stop.
func Respawn(w *server.World, ticks int, spawn func() *server.Entity) (stop func()) {
	stopped := false
	var next func()
	next = func() {
		if stopped {
			return
		}
		e := spawn()
		if e == nil { // could not spawn now: try again later
			w.After(ticks, next)
			return
		}
		died := e.OnDeath
		e.OnDeath = func(e, source *server.Entity) {
			if died != nil {
				died(e, source)
			}
			w.After(ticks, next)
		}
	}
	next()
	return func() { stopped = true }
}

// Follow moves e through the points in straight lines, ignoring walls, at
// speed blocks per tick, then calls done. It replaces the entity's Tick, which
// is put back at the end.
func Follow(e *server.Entity, speed float64, points []protocol.Vec3, done func()) {
	own := e.Tick
	e.Tick = func(e *server.Entity) {
		if len(points) == 0 {
			e.Tick = own
			if done != nil {
				done()
			}
			return
		}
		at := e.Location()
		d := points[0].Sub(at.Vec3)
		if d.Len() <= speed {
			at.Vec3, points = points[0], points[1:]
		} else {
			at.Vec3 = at.Vec3.Add(d.Normalize().Mul(speed))
			at.Yaw = float32(math.Atan2(-d.X, d.Z) * 180 / math.Pi)
		}
		e.SetPosition(at)
	}
}
