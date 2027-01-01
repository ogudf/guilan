package server

import (
	"math"

	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/world"
)

// Physics makes the server move a non-player entity. Speeds are blocks per
// tick. Entities without it stay where the game puts them.
type Physics struct {
	Gravity    float64 // subtracted from the vertical speed each tick; 0 flies
	Drag       float64 // speed kept each tick in the air
	GroundDrag float64 // horizontal speed kept each tick on the ground
	Jump       float64 // upward speed to climb an obstacle while navigating
	// Projectile stops at the first block or living entity on its path instead
	// of sliding (see Entity.OnHitBlock and OnHitEntity).
	Projectile bool
}

// MobPhysics walks and jumps one block.
func MobPhysics() *Physics { return &Physics{Gravity: 0.08, Drag: 0.98, GroundDrag: 0.55, Jump: 0.42} }

// FlyingPhysics floats and navigates in three dimensions.
func FlyingPhysics() *Physics { return &Physics{Drag: 0.91, GroundDrag: 0.91} }

// ItemPhysics falls and slides.
func ItemPhysics() *Physics { return &Physics{Gravity: 0.04, Drag: 0.98, GroundDrag: 0.55} }

// ProjectilePhysics flies in an arc and hits things.
func ProjectilePhysics(gravity, drag float64) *Physics {
	return &Physics{Gravity: gravity, Drag: drag, GroundDrag: drag, Projectile: true}
}

type navigation struct {
	active      bool
	target      *Entity
	point       protocol.Vec3
	speed, stop float64
	pause       int // ticks a push overrides the walk
}

const (
	maxSpeed    = 10.0
	moveStep    = 0.4 // longest sweep without a collision test
	pushPause   = 8
	shooterSafe = 5 // ticks a projectile ignores who shot it
)

// MoveTo walks to a point in a straight line, jumping over one block high
// obstacles. There is no path finding. Entities without Physics get
// MobPhysics.
func (e *Entity) MoveTo(point protocol.Vec3, speed float64) {
	e.navigate(navigation{active: true, point: point, speed: speed, stop: 0.05})
}

// Follow chases a target, stopping at distance, until StopMoving or the target
// leaves the world or dies.
func (e *Entity) Follow(target *Entity, speed, distance float64) {
	if target != nil && target != e {
		e.navigate(navigation{active: true, target: target, speed: speed, stop: max(distance, 0.05)})
	}
}

func (e *Entity) navigate(n navigation) {
	if e.player != nil || e.dead {
		return
	}
	if e.Physics == nil {
		e.Physics = MobPhysics()
	}
	n.pause = e.nav.pause
	e.nav = n
}

// StopMoving ends MoveTo and Follow.
func (e *Entity) StopMoving() {
	if e.nav.active {
		e.nav = navigation{}
		e.vel.X, e.vel.Z = 0, 0
	}
}

// Moving reports an unfinished MoveTo or an active Follow.
func (e *Entity) Moving() bool { return e.nav.active }

// step advances a non-player entity one tick.
func (w *World) step(e *Entity) {
	e.age++
	if e.dead {
		if e.deadFor++; e.deadFor >= deathTicks {
			w.despawn(e)
		}
		return
	}
	if e.Lifetime > 0 && e.age > e.Lifetime {
		w.despawn(e)
		return
	}
	if ph := e.Physics; ph != nil && e.vehicle == nil {
		if ph.Projectile {
			w.fly(e, ph)
		} else {
			w.walk(e, ph)
		}
		if e.world == w && e.loc.Y < -64 {
			w.despawn(e)
		}
	}
	if e.OnTouch != nil && e.world == w {
		box := e.Box()
		for _, p := range w.Players() {
			if e.world != w || e.dead {
				break
			}
			if p.GameMode() != protocol.Spectator && !p.restricted && p.Box().Intersects(box) {
				e.guard(func() { e.OnTouch(e, p) })
			}
		}
	}
}

func (w *World) walk(e *Entity, ph *Physics) {
	gravity := ph.Gravity
	if e.meta.NoGravity {
		gravity = 0
	}
	steering := false
	if n := &e.nav; n.pause > 0 {
		n.pause--
	} else if n.active {
		steering = w.steer(e, gravity == 0)
	}
	if e.vel == (protocol.Vec3{}) && gravity == 0 {
		return
	}
	wasGround, wasWall := e.onGround, e.againstWall
	hitX, hitY, hitZ := w.collide(e, e.vel)
	e.onGround = hitY && e.vel.Y <= 0
	e.againstWall = hitX || hitZ
	moved := e.vel
	if hitY {
		e.vel.Y = 0
	}
	drag := ph.Drag
	if e.onGround {
		drag = ph.GroundDrag
	}
	if hitX {
		e.vel.X = 0
	}
	if hitZ {
		e.vel.Z = 0
	}
	// Gravity acts after the move, so that a jump rises the vanilla height.
	e.vel = protocol.Vec3{X: e.vel.X * drag, Y: (e.vel.Y - gravity) * ph.Drag, Z: e.vel.Z * drag}
	for _, v := range []*float64{&e.vel.X, &e.vel.Z} {
		if math.Abs(*v) < 0.003 {
			*v = 0
		}
	}
	if steering && e.againstWall && e.onGround && ph.Jump > 0 {
		e.vel.Y = ph.Jump
	}
	if e.OnHitBlock == nil {
		return
	}
	switch {
	case e.onGround && !wasGround:
		at := e.loc.Add(protocol.Vec3{Y: -0.01}).Block()
		e.guard(func() { e.OnHitBlock(e, world.Hit{Pos: at, Face: protocol.FaceTop, Point: e.loc.Vec3}) })
	case e.againstWall && !wasWall:
		width, _ := e.Size()
		ahead := e.loc.Vec3
		face := protocol.FaceWest
		if hitX {
			ahead.X += math.Copysign(width/2+0.01, moved.X)
			if moved.X < 0 {
				face = protocol.FaceEast
			}
		} else {
			ahead.Z += math.Copysign(width/2+0.01, moved.Z)
			face = protocol.FaceNorth
			if moved.Z < 0 {
				face = protocol.FaceSouth
			}
		}
		e.guard(func() { e.OnHitBlock(e, world.Hit{Pos: ahead.Block(), Face: face, Point: ahead}) })
	}
}

// steer sets the speed towards the goal; false when not walking.
func (w *World) steer(e *Entity, flying bool) bool {
	n := &e.nav
	goal := n.point
	if t := n.target; t != nil {
		if t.world != w || t.dead {
			e.StopMoving()
			return false
		}
		goal = t.loc.Vec3
	}
	d := goal.Sub(e.loc.Vec3)
	if !flying {
		d.Y = 0
	}
	dist := length(d)
	if t := n.target; t != nil {
		e.LookAt(t.Eye())
	}
	if dist <= n.stop {
		e.vel.X, e.vel.Z = 0, 0
		if flying {
			e.vel.Y = 0
		}
		if n.target == nil {
			e.nav = navigation{}
		}
		return false
	}
	v := d.Mul(min(n.speed, dist) / dist)
	e.vel.X, e.vel.Z = v.X, v.Z
	if flying {
		e.vel.Y = v.Y
	}
	if n.target == nil {
		e.SetRotation(float32(math.Atan2(-v.X, v.Z)*180/math.Pi), 0)
	}
	return true
}

func length(v protocol.Vec3) float64 { return v.Distance(protocol.Vec3{}) }

func clampSpeed(v protocol.Vec3) protocol.Vec3 {
	if !finite(v) {
		return protocol.Vec3{}
	}
	if l := length(v); l > maxSpeed {
		return v.Mul(maxSpeed / l)
	}
	return v
}

// collide sweeps the hitbox by d, one axis at a time so that it slides, and
// reports the axes that were blocked. An entity already inside a block moves
// freely, so that it can leave.
func (w *World) collide(e *Entity, d protocol.Vec3) (hitX, hitY, hitZ bool) {
	d = clampSpeed(d)
	width, height := e.Size()
	blocked := func(at protocol.Vec3) bool { return w.Blocks.Collides(world.Box(at, width, height)) }
	at := e.loc.Vec3
	if width == 0 || height == 0 || blocked(at) {
		e.loc.Vec3 = at.Add(d)
		return
	}
	n := max(1, int(math.Ceil(max(math.Abs(d.X), math.Abs(d.Y), math.Abs(d.Z))/moveStep)))
	part := d.Mul(1 / float64(n))
	move := func(delta protocol.Vec3, hit *bool) {
		if *hit || delta == (protocol.Vec3{}) {
			return
		}
		if !blocked(at.Add(delta)) {
			at = at.Add(delta)
			return
		}
		*hit = true
		lo, hi := 0.0, 1.0
		for range 10 { // as close to the block as possible
			if mid := (lo + hi) / 2; blocked(at.Add(delta.Mul(mid))) {
				hi = mid
			} else {
				lo = mid
			}
		}
		at = at.Add(delta.Mul(lo))
	}
	for range n {
		move(protocol.Vec3{Y: part.Y}, &hitY)
		move(protocol.Vec3{X: part.X}, &hitX)
		move(protocol.Vec3{Z: part.Z}, &hitZ)
	}
	e.loc.Vec3 = at
	return
}

// orientation is the rotation the client expects of a flying projectile.
func orientation(v protocol.Vec3) (yaw, pitch float32) {
	return float32(math.Atan2(v.X, v.Z) * 180 / math.Pi), float32(math.Atan2(v.Y, math.Hypot(v.X, v.Z)) * 180 / math.Pi)
}

func (w *World) fly(e *Entity, ph *Physics) {
	if e.stuck {
		if len(w.Blocks.BlockBoxes(e.stuckIn)) > 0 {
			return
		}
		e.stuck = false
		e.SetNoGravity(false)
	}
	e.vel = clampSpeed(e.vel)
	from, length := e.loc.Vec3, length(e.vel)
	if length > 0 {
		dir := e.vel.Mul(1 / length)
		hit, onBlock := w.Blocks.Raycast(from, dir, length)
		reach := length
		if onBlock {
			reach = hit.Distance
		}
		var target *Entity
		for _, o := range w.Entities() {
			if !e.canHit(o) {
				continue
			}
			box := o.Box()
			grow := protocol.Vec3{X: 0.3, Y: 0.3, Z: 0.3}
			box.Min, box.Max = box.Min.Sub(grow), box.Max.Add(grow)
			if d, ok := box.Ray(from, dir); ok && d <= reach {
				target, reach = o, d
			}
		}
		if target != nil || onBlock {
			e.impact(w, from.Add(dir.Mul(reach)), target, hit)
			return
		}
		e.loc.Vec3 = from.Add(e.vel)
		e.loc.Yaw, e.loc.Pitch = orientation(e.vel)
	}
	gravity := ph.Gravity
	if e.meta.NoGravity {
		gravity = 0
	}
	e.vel = e.vel.Mul(ph.Drag)
	e.vel.Y -= gravity
}

func (e *Entity) canHit(o *Entity) bool {
	if o == e || o.dead || o == e.shooter && e.age <= shooterSafe || o == e.ignore && e.age <= e.ignoreUntil {
		return false
	}
	if p := o.player; p != nil {
		return p.GameMode() != protocol.Spectator && !p.restricted && p.health > 0
	}
	return o.living() && o.meta.StandFlags&protocol.StandMarker == 0
}

// impact ends a flight at a point. A callback that gives the projectile a new
// velocity keeps it flying.
func (e *Entity) impact(w *World, at protocol.Vec3, target *Entity, block world.Hit) {
	e.loc.Vec3 = at
	incoming := e.vel
	e.vel = protocol.Vec3{}
	if target == nil {
		w.hitBlock(block, e)
	}
	switch {
	case target != nil && e.OnHitEntity != nil:
		e.vel = incoming // readable by the callback
		e.pushed = false
		e.guard(func() { e.OnHitEntity(e, target) })
	case target == nil && e.OnHitBlock != nil:
		e.vel = incoming
		e.pushed = false
		e.guard(func() { e.OnHitBlock(e, block) })
	default:
		e.pushed = false
	}
	if e.world != w || e.dead {
		return
	}
	switch {
	case e.pushed:
		e.ignore, e.ignoreUntil = target, e.age+shooterSafe
	case target == nil && e.Kind == protocol.KindArrow:
		e.SetNoGravity(true)
		e.SetVelocity(protocol.Vec3{})
		e.stuck, e.stuckIn = true, block.Pos
	default:
		w.despawn(e)
	}
}

// Shooter is who launched the projectile, or nil.
func (e *Entity) Shooter() *Entity { return e.shooter }

const projectileLife = 60 * TickRate

// Gravity and drag of the usual projectiles.
var ballistics = map[string][2]float64{
	"arrow": {0.05, 0.99}, "spectral_arrow": {0.05, 0.99}, "trident": {0.05, 0.99},
	"potion": {0.05, 0.99}, "splash_potion": {0.05, 0.99}, "lingering_potion": {0.05, 0.99},
	"experience_bottle": {0.07, 0.99}, "fishing_bobber": {0.04, 0.92},
	"fireball": {0, 1}, "small_fireball": {0, 1}, "dragon_fireball": {0, 1}, "wither_skull": {0, 1},
	"wind_charge": {0, 1}, "breeze_wind_charge": {0, 1}, "shulker_bullet": {0, 1}, "firework_rocket": {0, 1},
}

// Launch spawns a projectile with a velocity (blocks per tick) and physics to
// match its type (snowball-like for unknown ones). shooter may be nil. Damage
// and other effects are up to OnHitEntity and OnHitBlock, which the game may
// set on the result. It vanishes after a minute.
func (w *World) Launch(typ string, from, velocity protocol.Vec3, shooter *Entity) (*Entity, error) {
	loc := protocol.Location{Vec3: from}
	loc.Yaw, loc.Pitch = orientation(velocity)
	e, err := w.SpawnType(typ, loc)
	if err != nil {
		return nil, err
	}
	b, ok := ballistics[e.TypeName()]
	if !ok {
		b = [2]float64{0.03, 0.99}
	}
	e.Physics = ProjectilePhysics(b[0], b[1])
	e.Lifetime, e.shooter, e.vel = projectileLife, shooter, clampSpeed(velocity)
	if shooter != nil {
		switch {
		case e.Kind == protocol.KindArrow:
			e.Data = shooter.id + 1
		case e.Kind == protocol.KindFishingHook:
			e.Data = shooter.id
		}
	}
	return e, nil
}
