package server_test

import (
	"math"
	"testing"
	"time"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/testbot"
)

// Riding, equipment, metadata, events and visibility seen by real clients.
func TestEntityClients(t *testing.T) {
	f := start(t)
	join := func(name string) (*testbot.Bot, *server.Player) {
		b, err := testbot.Dial(f.h.Addr(), testbot.Options{Name: name})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(b.Close)
		if err := b.Spawned(); err != nil {
			t.Fatal(err)
		}
		var p *server.Player
		f.eventually("join "+name, func() bool { p = f.h.Server.Player(name); return p != nil && p.World() == f.w })
		return b, p
	}
	bot, p := join("ana")
	other, o := join("bia")
	var at protocol.Vec3
	f.do(func() { at = p.Location().Vec3 })
	horse := f.spawn("horse", at.Add(protocol.Vec3{X: 2}))
	var attacked, used bool
	f.do(func() {
		horse.SetCustomName(protocol.T("Pé de Pano"), true)
		horse.SetGlowing(true)
		horse.SetOnFire(true)
		horse.SetEquipment(protocol.EquipHead, protocol.Stack(mcdata.ItemID("golden_helmet"), 1))
		horse.OnAttack = func(*server.InteractEvent) { attacked = true }
		horse.OnInteract = func(e *server.InteractEvent) { used = e.Target.AddPassenger(e.Player.Entity) }
		horse.VisibleTo = func(v *server.Player) bool { return v != o }
	})
	f.eventually("visible", func() bool { return p.Sees(horse) && !o.Sees(horse) })
	use := func(action int32) {
		var w protocol.Writer
		w.VarInt(0x0d)
		f.do(func() { w.VarInt(horse.EntityID()) })
		w.VarInt(action)
		if action == 0 {
			w.VarInt(0)
		}
		w.Bool(false)
		bot.Raw(w.B)
	}
	use(1)
	f.eventually("attack", func() bool { return attacked })

	// A sword also hits who is next to the target, and only them.
	near, far := f.spawn("pig", at.Add(protocol.Vec3{X: 2, Z: 1})), f.spawn("pig", at.Add(protocol.Vec3{X: -2}))
	var nearSweep, farHit bool
	f.do(func() {
		near.OnAttack = func(e *server.InteractEvent) { nearSweep = e.Sweep }
		far.OnAttack = func(*server.InteractEvent) { farHit = true }
		p.Inventory().Set(server.SlotHotbar+p.Inventory().Held(), protocol.Stack(mcdata.ItemID("iron_sword"), 1))
	})
	f.eventually("neighbours visible", func() bool { return p.Sees(near) && p.Sees(far) })
	if err := bot.Move(at); err != nil { // on the ground
		t.Fatal(err)
	}
	time.Sleep(time.Second) // recharge
	use(1)
	f.eventually("sweep", func() bool { return nearSweep })
	f.do(func() {
		if farHit {
			t.Error("sweep reached a distant entity")
		}
		p.Inventory().Set(server.SlotHotbar+p.Inventory().Held(), protocol.ItemStack{})
		near.Remove()
		far.Remove()
	})
	use(0)
	f.eventually("mount", func() bool { return used && p.Vehicle() == horse })
	f.do(func() {
		if horse.AddPassenger(horse) || p.Entity.AddPassenger(horse) {
			t.Error("cycle")
		}
		horse.MoveTo(at.Add(protocol.Vec3{X: 8}), 0.3)
	})
	f.eventually("carried", func() bool { return !horse.Moving() && math.Abs(p.Location().X-horse.Location().X) < 0.01 })
	// Sneaking dismounts.
	var w protocol.Writer
	w.VarInt(0x1b)
	f.do(func() { w.VarInt(p.EntityID()) })
	w.VarInt(0)
	w.VarInt(0)
	bot.Raw(w.B)
	f.eventually("dismount", func() bool { return p.Vehicle() == nil && len(horse.Passengers()) == 0 })
	f.do(func() { horse.VisibleTo = nil })
	f.eventually("shown", func() bool { return o.Sees(horse) })
	f.do(func() { horse.Hide(o) })
	f.eventually("hidden", func() bool { return !o.Sees(horse) })
	f.do(func() { p.Entity.AddPassenger(horse); horse.Show(o) })
	f.eventually("on a player", func() bool { return horse.Vehicle() == p.Entity && o.Sees(horse) })
	other.Close()
	f.do(func() { p.Teleport(nil, p.Location()) })
	f.do(func() { horse.Remove() })
	f.eventually("removed", func() bool { return len(p.Passengers()) == 0 && !p.Sees(horse) })
}

// Every entity type can be spawned and seen without breaking the tick.
func TestSpawnEveryType(t *testing.T) {
	f := start(t)
	b, err := testbot.Dial(f.h.Addr(), testbot.Options{Name: "ana"})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	if err := b.Spawned(); err != nil {
		t.Fatal(err)
	}
	at := protocol.Vec3{X: 1.5, Y: f.ground(), Z: 1.5}
	var p *server.Player
	f.eventually("join", func() bool { p = f.h.Server.Player("ana"); return p != nil && p.World() == f.w })
	var all []*server.Entity
	f.do(func() {
		for _, name := range mcdata.EntityNames() {
			if e, err := f.w.SpawnType(name, protocol.Location{Vec3: at}); err == nil {
				all = append(all, e)
			} else if name != "player" && name != "painting" && name != "experience_orb" {
				t.Error(name, err)
			}
		}
	})
	f.eventually("seen", func() bool {
		for _, e := range all {
			if !p.Sees(e) {
				return false
			}
		}
		return len(all) > 150
	})
}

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
