package anticheat

import (
	"time"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/world"
)

const (
	eyeSlack = 0.25 // movement not yet received
	aimSlack = 0.5  // blocks added around a clicked block
)

// eyes are the positions the client may be looking from.
func eyes(eye protocol.Vec3) [7]protocol.Vec3 {
	const s = eyeSlack
	return [7]protocol.Vec3{eye, eye.Add(protocol.Vec3{X: s}), eye.Add(protocol.Vec3{X: -s}), eye.Add(protocol.Vec3{Y: s}),
		eye.Add(protocol.Vec3{Y: -s}), eye.Add(protocol.Vec3{Z: s}), eye.Add(protocol.Vec3{Z: -s})}
}

// aimed reports whether looking from eye towards look hits around block b.
func aimed(eye, look protocol.Vec3, b protocol.BlockPos) bool {
	x, y, z := float64(b.X), float64(b.Y), float64(b.Z)
	box := world.AABB{Min: protocol.Vec3{X: x - aimSlack, Y: y - aimSlack, Z: z - aimSlack},
		Max: protocol.Vec3{X: x + 1 + aimSlack, Y: y + 1 + aimSlack, Z: z + 1 + aimSlack}}
	_, ok := box.Ray(eye, look)
	return ok || boxDistance(eye, b) < 0.8
}

// crosshair reports whether the view is on block b itself, and not merely
// around it as in aimed: the first thing hit from some eye position is b. Blocks
// that are not a full cube have outlines unlike their collision, so for them
// aimed has to do.
func crosshair(w World, eye, look protocol.Vec3, b protocol.BlockPos) bool {
	if !fullCube(w.Block(b)) {
		return aimed(eye, look, b)
	}
	for _, from := range eyes(eye) {
		if hit, ok := w.Raycast(from, look, boxDistance(from, b)+2); boxDistance(from, b) == 0 || ok && hit.Pos == b {
			return true
		}
	}
	return false
}

func fullCube(state uint16) bool {
	c := mcdata.Collision(state)
	return len(c) == 1 && c[0].MaxX-c[0].MinX == 1 && c[0].MaxY-c[0].MinY == 1 && c[0].MaxZ-c[0].MinZ == 1
}

// visible reports whether some point of the given sides of block b can be seen:
// the sides that look at the eye, with nothing in the way.
func visible(w World, eye protocol.Vec3, b protocol.BlockPos, faces ...protocol.Face) bool {
	for _, from := range eyes(eye) {
		if boxDistance(from, b) == 0 {
			return true
		}
		for _, f := range faces {
			if !turned(from, b, f) {
				continue
			}
			for _, at := range samples(b, f) {
				v := at.Sub(from)
				hit, blocked := w.Raycast(from, v, v.Len())
				if !blocked || hit.Pos == b {
					return true
				}
			}
		}
	}
	return false
}

var allFaces = []protocol.Face{protocol.FaceBottom, protocol.FaceTop, protocol.FaceNorth, protocol.FaceSouth, protocol.FaceWest, protocol.FaceEast}

// turned reports whether the eye is on the outer side of face f.
func turned(eye protocol.Vec3, b protocol.BlockPos, f protocol.Face) bool {
	x, y, z := float64(b.X), float64(b.Y), float64(b.Z)
	switch f {
	case protocol.FaceBottom:
		return eye.Y < y
	case protocol.FaceTop:
		return eye.Y > y+1
	case protocol.FaceNorth:
		return eye.Z < z
	case protocol.FaceSouth:
		return eye.Z > z+1
	case protocol.FaceWest:
		return eye.X < x
	case protocol.FaceEast:
		return eye.X > x+1
	}
	return false
}

// samples are the center and near the corners of a side, just outside the block
// so that a neighbour covering it is in the way.
func samples(b protocol.BlockPos, f protocol.Face) (out [5]protocol.Vec3) {
	const gap, in = 0.01, 0.05
	for i, uv := range [5][2]float64{{0.5, 0.5}, {in, in}, {in, 1 - in}, {1 - in, in}, {1 - in, 1 - in}} {
		u, v := uv[0], uv[1]
		var p protocol.Vec3
		switch f {
		case protocol.FaceBottom:
			p = protocol.Vec3{X: u, Y: -gap, Z: v}
		case protocol.FaceTop:
			p = protocol.Vec3{X: u, Y: 1 + gap, Z: v}
		case protocol.FaceNorth:
			p = protocol.Vec3{X: u, Y: v, Z: -gap}
		case protocol.FaceSouth:
			p = protocol.Vec3{X: u, Y: v, Z: 1 + gap}
		case protocol.FaceWest:
			p = protocol.Vec3{X: -gap, Y: u, Z: v}
		case protocol.FaceEast:
			p = protocol.Vec3{X: 1 + gap, Y: u, Z: v}
		}
		out[i] = p.Add(protocol.Vec3{X: float64(b.X), Y: float64(b.Y), Z: float64(b.Z)})
	}
	return
}

// Interact validates a right click on the entity with the given hitbox.
func (p *Player) Interact(now time.Time, w World, eye protocol.Vec3, target world.AABB) Action {
	p.mu.Lock()
	defer p.unlock()
	c := p.cfg()
	if !c.Enabled {
		return OK
	}
	near := protocol.Vec3{X: clamp(eye.X, target.Min.X, target.Max.X), Y: clamp(eye.Y, target.Min.Y, target.Max.Y),
		Z: clamp(eye.Z, target.Min.Z, target.Max.Z)}
	if near.Distance(eye) > c.MaxBlockReach {
		return max(Correct, p.flag(c, now, Reach, 1, "interação longe demais"))
	}
	mid := target.Min.Add(target.Max).Mul(0.5)
	for _, from := range eyes(eye) {
		for _, at := range [3]protocol.Vec3{near, mid, {X: mid.X, Y: target.Max.Y - 0.1, Z: mid.Z}} {
			v := at.Sub(from)
			if _, blocked := w.Raycast(from, v, v.Len()-0.05); !blocked {
				return OK
			}
		}
	}
	return max(Correct, p.flag(c, now, KillAura, 1, "interação através de parede"))
}

// CanSee reports whether a player with eyes at eye can see face f of block b,
// or any face if f is negative.
func CanSee(w World, eye protocol.Vec3, b protocol.BlockPos, f protocol.Face) bool {
	if f < 0 {
		return visible(w, eye, b, allFaces...)
	}
	return visible(w, eye, b, f)
}
