package server

import (
	"slices"

	"github.com/ogudf/guilan/protocol"
)

// Vehicle is what the entity rides, or nil.
func (e *Entity) Vehicle() *Entity { return e.vehicle }

// Passengers riding the entity.
func (e *Entity) Passengers() []*Entity { return slices.Clone(e.riders) }

// AddPassenger makes r ride e; both must be in the same world. A riding player
// cannot move and dismounts by sneaking, unless e.KeepPassengers is set.
func (e *Entity) AddPassenger(r *Entity) bool {
	w := e.world
	if w == nil || r == nil || r.world != w || e.dead || r.dead {
		return false
	}
	for v := e; v != nil; v = v.vehicle {
		if v == r {
			return false
		}
	}
	if r.vehicle == e {
		return true
	}
	r.Dismount()
	r.vehicle, e.riders = e, append(e.riders, r)
	r.vel = protocol.Vec3{}
	if p := r.player; p != nil {
		p.stopUsing()
	}
	e.seat(r)
	w.sendPassengers(e)
	return true
}

// detach breaks the link without moving anyone.
func (r *Entity) detach() *Entity {
	v := r.vehicle
	if v == nil {
		return nil
	}
	r.vehicle = nil
	v.riders = slices.DeleteFunc(v.riders, func(o *Entity) bool { return o == r })
	if w := v.world; w != nil {
		w.sendPassengers(v)
		// A player rider may not see the vehicle any more.
		if p := r.player; p != nil && !p.Sees(v) {
			p.Send(&protocol.SetPassengers{EntityID: v.id, Passengers: v.passengerIDs()})
		}
	}
	return v
}

// Dismount leaves the vehicle, if any, at its position.
func (r *Entity) Dismount() {
	v := r.detach()
	w := r.world
	if v == nil || w == nil {
		return
	}
	r.loc.Vec3, r.onGround = v.loc.Vec3, false
	// Viewers placed the rider on the vehicle themselves: resynchronise.
	w.sendTeleport(r, r.loc, false)
	r.sent = r.loc
	if p := r.player; p != nil {
		p.Teleport(nil, r.loc)
	}
}

func (e *Entity) passengerIDs() []int32 {
	ids := make([]int32, len(e.riders))
	for i, r := range e.riders {
		ids[i] = r.id
	}
	return ids
}

func (w *World) sendPassengers(v *Entity) {
	pk := &protocol.SetPassengers{EntityID: v.id, Passengers: v.passengerIDs()}
	for _, p := range w.players {
		if p.Sees(v) || p.Entity == v || p.vehicle == v {
			p.Send(pk)
		}
	}
}

// seat puts a passenger on its vehicle.
func (e *Entity) seat(r *Entity) {
	_, h := e.Size()
	r.loc.Vec3 = e.loc.Add(protocol.Vec3{Y: h * 0.75})
	if p := r.player; p != nil {
		p.anchor = p.loc
		p.updateChunks()
	}
}

// carry moves every passenger with its vehicle.
func (w *World) carry() {
	var move func(v *Entity)
	move = func(v *Entity) {
		for _, r := range v.riders {
			v.seat(r)
			move(r)
		}
	}
	for _, e := range w.entities {
		if e.vehicle == nil && len(e.riders) > 0 {
			move(e)
		}
	}
}

// unmount removes every riding link of an entity leaving the world.
func (e *Entity) unmount() {
	for _, r := range e.Passengers() {
		r.Dismount()
	}
	e.detach()
}
