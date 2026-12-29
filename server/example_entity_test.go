package server_test

import (
	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

// A guard that chases whoever comes close, a mount and a fire ball. Call it on
// the world goroutine (World.Post, a command or a hook).
func ExampleWorld_SpawnType() {
	var arena *server.World // from Server.NewWorld
	if arena == nil {
		return
	}
	at := arena.Blocks.Spawn

	guard, err := arena.SpawnType("zombie", at)
	if err != nil {
		return
	}
	guard.SetCustomName(protocol.C("red", "Guarda"), true)
	guard.SetEquipment(protocol.EquipMainHand, protocol.Stack(mcdata.ItemID("iron_sword"), 1))
	guard.Physics = server.MobPhysics()
	guard.Tick = func(e *server.Entity) {
		if e.Age()%10 != 0 {
			return
		}
		if p := arena.NearestPlayer(e.Location().Vec3, 16); p != nil {
			e.Follow(p.Entity, 0.2, 1.5)
		} else {
			e.StopMoving()
		}
	}
	guard.OnAttack = func(ev *server.InteractEvent) {
		if ev.Target.Damage(4, ev.Player.Entity) {
			ev.Target.Knockback(ev.Player.Location().Vec3, 0.4)
		}
	}
	guard.OnDeath = func(_, killer *server.Entity) {
		if killer != nil && killer.Player() != nil {
			killer.Player().Message(protocol.T("Você derrotou o guarda."))
		}
	}

	horse, err := arena.SpawnType("horse", at)
	if err != nil {
		return
	}
	horse.Invulnerable = true
	horse.OnInteract = func(ev *server.InteractEvent) { ev.Target.AddPassenger(ev.Player.Entity) }

	ball, err := arena.Launch("snowball", guard.Eye(), protocol.Vec3{X: 1, Y: 0.2}, guard)
	if err != nil {
		return
	}
	ball.OnHitEntity = func(ball, target *server.Entity) { target.Damage(2, ball.Shooter()) }
}
