package server

import (
	"math"
	"strings"

	"github.com/ogudf/guilan/items"
	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/world"
)

// The sweep attack of vanilla Java Edition.

// sweeps reports whether an attack made now is a sweep: a charged sword, on
// the ground, neither sprinting nor moving faster than a walk.
func (p *Player) sweeps() bool {
	name := items.Name(p.inv.HeldItem())
	if !strings.HasSuffix(name, "_sword") || !p.onGround || p.sprinting || p.vehicle != nil {
		return false
	}
	// 2.5 times the movement speed attribute, which the speed effect raises.
	limit := 0.25
	if e := p.effects[mcdata.EffectID("speed")]; e != nil {
		limit *= 1 + 0.2*float64(int(e.amplifier)+1)
	}
	if p.ticks-p.strideAt <= 1 && p.stride >= limit {
		return false
	}
	return items.Charge(p.ticks-p.swungAt, items.WeaponOf(name).Speed) > 0.9
}

// sweep attacks the living entities around the one hit, whose box was box.
func (p *Player) sweep(hit *Entity, box world.AABB, hand protocol.Hand) {
	w := p.Entity.world
	at := p.loc
	area := world.AABB{Min: box.Min.Add(protocol.Vec3{X: -1, Y: -0.25, Z: -1}), Max: box.Max.Add(protocol.Vec3{X: 1, Y: 0.25, Z: 1})}
	w.Sound("entity.player.attack.sweep", at.Vec3, 1, 1)
	look := protocol.Location{Yaw: at.Yaw}.Direction()
	w.SendViewers(p.Entity, &protocol.Particles{Name: "sweep_attack", Pos: at.Add(protocol.Vec3{X: look.X, Y: 0.9, Z: look.Z}), Count: 1})
	p.Send(&protocol.Particles{Name: "sweep_attack", Pos: at.Add(protocol.Vec3{X: look.X, Y: 0.9, Z: look.Z}), Count: 1})
	for _, e := range w.EntitiesIn(area) {
		// An earlier hit may have killed or moved the attacker.
		if p.Entity.world != w || !p.canAct() || p.health <= 0 {
			return
		}
		if e == hit || e == p.Entity || e.dead || p.viewing[e.EntityID()] != e || !e.Living() ||
			e.meta.StandFlags&protocol.StandMarker != 0 || math.Pow(e.loc.Distance(at.Vec3), 2) >= 9 {
			continue
		}
		p.fire(&InteractEvent{Player: p, Target: e, Hand: hand, Sweep: true}, &p.s.Hooks.Attack, e.OnAttack)
	}
}
