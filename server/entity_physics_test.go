package server_test

import (
	"math"
	"testing"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/world"
)

func TestEntityPhysicsAndNavigation(t *testing.T) {
	f := start(t)
	y := f.ground()
	pig := f.spawn("pig", protocol.Vec3{X: 2.5, Y: y + 3, Z: 2.5})
	landed := 0
	f.do(func() {
		pig.Physics = server.MobPhysics()
		pig.OnHitBlock = func(*server.Entity, world.Hit) { landed++ }
	})
	f.eventually("falls", func() bool { return pig.OnGround() && math.Abs(pig.Location().Y-y) < 0.01 })
	// A one block step is jumped over.
	f.do(func() {
		if landed == 0 {
			t.Error("no landing event")
		}
		for z := int32(0); z < 6; z++ {
			f.w.SetBlock(protocol.BlockPos{X: 4, Y: int32(y), Z: z}, mcdata.State("stone"))
		}
		pig.MoveTo(protocol.Vec3{X: 7.5, Y: y, Z: 2.5}, 0.2)
	})
	f.eventually("arrives", func() bool { return !pig.Moving() && math.Abs(pig.Location().X-7.5) < 0.3 })
	wolf := f.spawn("wolf", protocol.Vec3{X: 12.5, Y: y, Z: 2.5})
	f.do(func() { wolf.Follow(pig, 0.3, 1.5) })
	f.eventually("follows", func() bool { d := wolf.Location().Distance(pig.Location().Vec3); return d < 1.6 && d > 1 })
	f.do(func() { pig.Remove() })
	f.eventually("stops", func() bool { return !wolf.Moving() })
	f.do(func() {
		if l := f.w.EntitiesNear(wolf.Location().Vec3, 1); len(l) != 1 || l[0] != wolf {
			t.Error("near", l)
		}
		if _, err := f.w.SpawnType("nope", protocol.Location{}); err == nil {
			t.Error("unknown type")
		}
		if _, err := f.w.SpawnType("player", protocol.Location{}); err == nil {
			t.Error("player spawned")
		}
	})
}

func TestEntityDamageAndProjectiles(t *testing.T) {
	f := start(t)
	y := f.ground()
	zombie := f.spawn("zombie", protocol.Vec3{X: 6.5, Y: y, Z: 0.5})
	var died, removed, stuck bool
	var arrow *server.Entity
	f.do(func() {
		zombie.OnDeath = func(*server.Entity, *server.Entity) { died = true }
		zombie.OnRemove = func(*server.Entity) { removed = true }
		zombie.OnDamage = func(e *server.DamageEvent) { e.Cancelled = e.Amount == 3 }
		if zombie.Health() != 20 || zombie.Damage(3, nil) {
			t.Error("cancel")
		}
		a, err := f.w.Launch("arrow", protocol.Vec3{X: 1.5, Y: y + 1.4, Z: 0.5}, protocol.Vec3{X: 1.5}, nil)
		if err != nil {
			t.Error(err)
			return
		}
		a.OnHitEntity = func(a, target *server.Entity) { target.Damage(6, a) }
	})
	f.eventually("arrow hits", func() bool { return zombie.Health() == 14 })
	f.do(func() {
		zombie.Damage(50, nil)
		if zombie.Alive() || !died || zombie.Damage(1, nil) {
			t.Error("death")
		}
	})
	f.eventually("removed", func() bool { return removed && zombie.World() == nil })
	f.do(func() {
		arrow, _ = f.w.Launch("arrow", protocol.Vec3{X: 1.5, Y: y + 2, Z: 8.5}, protocol.Vec3{X: 1, Y: -1}, nil)
		arrow.OnHitBlock = func(*server.Entity, world.Hit) { stuck = true }
	})
	f.eventually("arrow sticks", func() bool {
		return stuck && arrow.World() != nil && arrow.Velocity() == (protocol.Vec3{}) && math.Abs(arrow.Location().Y-y) < 0.1
	})
}
