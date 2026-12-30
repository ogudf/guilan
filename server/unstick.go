package server

import (
	"math"
	"slices"

	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/world"
)

// The client drops into a block it dug before the server answers. If the block
// is still there, or comes back later, the player would be stuck inside it, so
// the server puts them back at the height they were standing. Only blocks under
// the feet count, and nobody ends up higher than before: digging a wall must not
// be a way over it.

const dugKept = 4

type dugBlock struct {
	world *World
	pos   protocol.BlockPos
	feet  float64 // height of the player standing on it
}

func (p *Player) noteDig(pk protocol.Packet) {
	v, ok := pk.(*protocol.PlayerDig)
	if !ok || v.Status != protocol.DigStart && v.Status != protocol.DigFinish || !p.inReach(v.Pos) {
		return
	}
	at, c := p.loc.Vec3, v.Pos.Center()
	under := math.Abs(at.X-c.X) < 0.8 && math.Abs(at.Z-c.Z) < 0.8 && // half block + half player
		float64(v.Pos.Y) < at.Y && at.Y-float64(v.Pos.Y) <= 1.01
	d := dugBlock{p.Entity.world, v.Pos, at.Y}
	// A second packet for the same block may arrive after the fall.
	if !under || slices.ContainsFunc(p.dug, func(o dugBlock) bool { return o.world == d.world && o.pos == d.pos }) {
		return
	}
	if len(p.dug) >= dugKept {
		p.dug = slices.Delete(p.dug, 0, 1)
	}
	p.dug = append(p.dug, d)
}

// unstick runs every tick. A dug block is forgotten once the player is away.
func (p *Player) unstick() {
	w := p.Entity.world
	p.dug = slices.DeleteFunc(p.dug, func(d dugBlock) bool {
		return d.world != w || d.pos.Center().Distance(p.loc.Vec3) > maxReach+1
	})
	if p.pendingTeleport != 0 || p.vehicle != nil || p.GameMode() == protocol.Spectator {
		return
	}
	// Slightly smaller than the hitbox: touching a block is not being inside.
	body := func(y float64) world.AABB {
		return world.Box(protocol.Vec3{X: p.loc.X, Y: y + 0.01, Z: p.loc.Z}, 0.58, 1.78)
	}
	inside := func(d dugBlock) bool {
		a := body(p.loc.Y)
		lo := protocol.Vec3{X: float64(d.pos.X), Y: float64(d.pos.Y), Z: float64(d.pos.Z)}
		hi := lo.Add(protocol.Vec3{X: 1, Y: 1, Z: 1})
		a.Min = protocol.Vec3{X: max(a.Min.X, lo.X), Y: max(a.Min.Y, lo.Y), Z: max(a.Min.Z, lo.Z)}
		a.Max = protocol.Vec3{X: min(a.Max.X, hi.X), Y: min(a.Max.Y, hi.Y), Z: min(a.Max.Z, hi.Z)}
		return a.Min.X < a.Max.X && a.Min.Y < a.Max.Y && a.Min.Z < a.Max.Z && w.Blocks.Collides(a)
	}
	i := slices.IndexFunc(p.dug, inside)
	if i < 0 || p.loc.Y >= p.dug[i].feet || w.Blocks.Collides(body(p.dug[i].feet)) {
		return
	}
	to := p.loc
	to.Y = p.dug[i].feet
	p.Teleport(nil, to)
}
