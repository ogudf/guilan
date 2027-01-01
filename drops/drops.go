// Package drops puts items on the ground: they fall, merge, are picked up by
// players and vanish after five minutes.
package drops

import (
	"math"
	"math/rand/v2"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/world"
)

const (
	lifetime    = 5 * 60 * server.TickRate
	blockDelay  = 10 // ticks before it can be picked up
	thrownDelay = 40
	gravity     = 0.04
)

type item struct {
	stack      protocol.ItemStack
	vel        protocol.Vec3
	delay, age int
}

// Manager runs the items on the ground of a server.
type Manager struct {
	// Skip, when set, reports the broken blocks whose item another package
	// drops. Set it before the server starts.
	Skip func(state uint16) bool
}

// Attach adds drops to srv. Call it before the server starts, after the hooks
// that may refuse a dig or a drop.
func Attach(srv *server.Server) *Manager {
	m := &Manager{}
	srv.Hooks.Broken.Default(server.Pass3(func(p *server.Player, pos protocol.BlockPos, state uint16) {
		if p.GameMode() != protocol.Survival || m.Skip != nil && m.Skip(state) {
			return
		}
		for _, it := range Loot(state, p.Inventory().HeldItem()) {
			m.Drop(p.World(), pos.Center(), it)
		}
	}))
	// What a circuit breaks: pistons, lost support, explosions.
	srv.Hooks.BlockDrop.Default(server.Pass3(func(w *server.World, pos protocol.BlockPos, state uint16) {
		if m.Skip != nil && m.Skip(state) {
			return
		}
		for _, it := range Loot(state, protocol.ItemStack{}) {
			m.Drop(w, pos.Center(), it)
		}
	}))
	srv.Hooks.Item.Default(server.Pass(m.throwKey))
	return m
}

// Toss puts a stack on the ground with a velocity, not to be picked up before
// delay ticks, and returns its entity (nil for an empty stack or a manual
// world). World goroutine.
func (m *Manager) Toss(w *server.World, at, velocity protocol.Vec3, it protocol.ItemStack, delay int) *server.Entity {
	return spawn(w, at, velocity, it, delay)
}

// Drop puts a stack at a place, with a small hop. World goroutine.
func (m *Manager) Drop(w *server.World, at protocol.Vec3, it protocol.ItemStack) {
	vel := protocol.Vec3{X: rand.Float64()*0.2 - 0.1, Y: 0.2, Z: rand.Float64()*0.2 - 0.1}
	spawn(w, at.Add(protocol.Vec3{Y: -0.25}), vel, it, blockDelay)
}

// throwKey handles Q and Ctrl+Q; the server removes the item from the hand.
func (m *Manager) throwKey(e *server.ItemEvent) {
	p := e.Player
	if e.Status == protocol.SwapHands || p.Restricted() || p.GameMode() == protocol.Spectator {
		return
	}
	held := p.Inventory().HeldItem()
	// Manual worlds take no item entities: accepting would destroy the item.
	if w := p.World(); w == nil || w.Manual || held.Empty() {
		return
	}
	e.Cancelled = false
	if e.Status != protocol.DropStack {
		held.Count = 1
	}
	look := p.Location().Direction()
	spawn(p.World(), p.Eye().Add(protocol.Vec3{Y: -0.3}), look.Mul(0.3).Add(protocol.Vec3{Y: 0.1}), held, thrownDelay)
}

func spawn(w *server.World, at protocol.Vec3, vel protocol.Vec3, it protocol.ItemStack, delay int) *server.Entity {
	if w == nil || w.Manual || it.Empty() {
		return nil
	}
	e := server.NewEntity("item", protocol.Location{Vec3: at})
	d := &item{stack: it, vel: vel, delay: delay}
	e.Value, e.Tick = d, tick
	e.UpdateMeta(func(md *protocol.Metadata) { md.Item = it })
	e.SetVelocity(vel)
	return w.Spawn(e)
}

// Stack is what an entity on the ground holds; ok is false for other entities.
func Stack(e *server.Entity) (protocol.ItemStack, bool) {
	d, ok := e.Value.(*item)
	if !ok {
		return protocol.ItemStack{}, false
	}
	return d.stack, true
}

func (d *item) set(e *server.Entity, count int8) {
	if d.stack.Count = count; count <= 0 {
		d.stack = protocol.ItemStack{}
		e.Remove()
		return
	}
	e.UpdateMeta(func(md *protocol.Metadata) { md.Item = d.stack })
}

func tick(e *server.Entity) {
	d := e.Value.(*item)
	w := e.World()
	if w == nil || d.stack.Empty() {
		return
	}
	if d.age++; d.age > lifetime || e.Location().Y < -64 {
		d.set(e, 0)
		return
	}
	fall(w, e, d)
	if d.delay > 0 {
		d.delay--
	} else {
		pickup(w, e, d)
	}
	if d.age%10 == 0 && !d.stack.Empty() {
		merge(w, e, d)
	}
}

// fall moves the item one tick, axis by axis so that it slides along blocks.
func fall(w *server.World, e *server.Entity, d *item) {
	d.vel.Y -= gravity
	loc := e.Location()
	grounded := false
	try := func(step protocol.Vec3) bool {
		to := loc.Vec3.Add(step)
		if w.Blocks.Collides(world.Box(to, 0.25, 0.25)) {
			return false
		}
		loc.Vec3 = to
		return true
	}
	if !try(protocol.Vec3{Y: d.vel.Y}) {
		if d.vel.Y < 0 {
			grounded = true
			loc.Y = math.Floor(loc.Y*16) / 16 // rest on the surface
		}
		d.vel.Y = 0
	}
	if !try(protocol.Vec3{X: d.vel.X}) {
		d.vel.X = 0
	}
	if !try(protocol.Vec3{Z: d.vel.Z}) {
		d.vel.Z = 0
	}
	drag := 0.98
	if grounded {
		drag = 0.55
	}
	d.vel = protocol.Vec3{X: d.vel.X * drag, Y: d.vel.Y * 0.98, Z: d.vel.Z * drag}
	if math.Abs(d.vel.X) < 0.003 {
		d.vel.X = 0
	}
	if math.Abs(d.vel.Z) < 0.003 {
		d.vel.Z = 0
	}
	if loc.Vec3 != e.Location().Vec3 {
		e.SetPosition(loc)
	}
}

func pickup(w *server.World, e *server.Entity, d *item) {
	box := e.Box()
	for _, p := range w.Players() {
		if p.Restricted() || p.Virtual() || p.GameMode() == protocol.Spectator || p.Health() <= 0 {
			continue
		}
		reach := p.Box()
		reach.Min = reach.Min.Add(protocol.Vec3{X: -1, Y: -0.5, Z: -1})
		reach.Max = reach.Max.Add(protocol.Vec3{X: 1, Y: 0.5, Z: 1})
		if !reach.Intersects(box) {
			continue
		}
		left := p.Inventory().Add(d.stack)
		taken := d.stack.Count - left.Count
		if left.Empty() {
			taken = d.stack.Count
		}
		if taken <= 0 {
			continue
		}
		w.SendViewers(e, &protocol.CollectItem{Collected: e.EntityID(), Collector: p.EntityID(), Count: int32(taken)})
		w.Sound("entity.item.pickup", e.Location().Vec3, 0.3, 1.6)
		d.set(e, left.Count)
		return
	}
}

// merge absorbs equal items lying next to this one.
func merge(w *server.World, e *server.Entity, d *item) {
	for _, o := range w.Entities() {
		od, ok := o.Value.(*item)
		if !ok || o == e || od.stack.Empty() || !server.SameItem(d.stack, od.stack) ||
			int(d.stack.Count)+int(od.stack.Count) > mcdata.MaxStack(d.stack.ID) || o.Location().Distance(e.Location().Vec3) > 0.75 {
			continue
		}
		d.age, d.delay = min(d.age, od.age), max(d.delay, od.delay)
		d.set(e, d.stack.Count+od.stack.Count)
		od.set(o, 0)
	}
}
