package server_test

import (
	"math"
	"testing"
	"time"

	"github.com/ogudf/guilan"
	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/testbot"
	"github.com/ogudf/guilan/world"
)

type fixture struct {
	t *testing.T
	h *guilan.Host
	w *server.World
}

func start(t *testing.T) *fixture {
	f := &fixture{t: t}
	h, err := guilan.Start(guilan.Config{Addr: "127.0.0.1:0", Setup: func(s *server.Server) (err error) {
		f.w, err = s.NewWorld("spawn", world.NewFlat(32, 64))
		return err
	}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { h.Stop(protocol.T("fim"), 3*time.Second) })
	f.h = h
	return f
}

func (f *fixture) do(fn func()) {
	done := make(chan struct{})
	f.w.Post(func() { defer close(done); fn() })
	<-done
}

func (f *fixture) eventually(what string, ok func() bool) {
	f.t.Helper()
	for end := time.Now().Add(10 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		var done bool
		f.do(func() { done = ok() })
		if done {
			return
		}
		if time.Now().After(end) {
			f.t.Fatal("timeout: " + what)
		}
	}
}

func (f *fixture) spawn(typ string, at protocol.Vec3) (e *server.Entity) {
	f.do(func() {
		var err error
		if e, err = f.w.SpawnType(typ, protocol.Location{Vec3: at}); err != nil {
			f.t.Error(err)
		}
	})
	if e == nil {
		f.t.FailNow()
	}
	return e
}

// ground is the surface of the flat world.
func (f *fixture) ground() (y float64) {
	f.do(func() { y = f.w.Blocks.Spawn.Y })
	return math.Floor(y)
}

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
