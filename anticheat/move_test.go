package anticheat

import (
	"testing"
	"time"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

func TestLegitMovement(t *testing.T) {
	s := newSim()
	for range 40 {
		s.move(0.28, 0, 0) // sprint
	}
	for range 5 {
		s.jump(0.36) // sprint jump
	}
	s.jump(0)
	s.clean(t)
	if s.last.Landed < 1 || s.last.Landed > 1.4 {
		t.Fatal("fall distance", s.last.Landed)
	}
}

func TestLagBurstAndStall(t *testing.T) {
	s := newSim()
	s.now = s.now.Add(3 * time.Second) // stall, then everything at once
	for i := range 60 {
		s.now = s.now.Add(time.Millisecond)
		s.packet(protocol.Vec3{X: 0.5 + 0.28*float64(i+1), Y: 64, Z: 0.5})
	}
	s.clean(t)
}

func TestStairsAndFalling(t *testing.T) {
	s := newSim()
	s.w.Fill(protocol.BlockPos{X: 3, Y: 64, Z: -2}, protocol.BlockPos{X: 8, Y: 64, Z: 2}, stone(s))
	for range 8 {
		s.move(0.2, 0, 0)
	}
	s.move(0.25, 0.42, 0)
	s.move(0.25, 0.333, 0)
	s.move(0.2, 0.248, 0)
	s.move(0.2, 65-s.pos.Y, 0)
	for range 25 {
		s.move(0.25, 0, 0)
	}
	v := 0.0
	for i := 0; i < 40 && s.pos.Y > 64; i++ { // walk off the far edge
		v = predicted(v)
		s.move(0.2, max(v, 64-s.pos.Y), 0)
	}
	s.clean(t)
}

func TestMovementCheats(t *testing.T) {
	s := newSim() // fly: hover
	s.move(0, 0.42, 0)
	for range 10 {
		s.move(0, 0.42, 0)
	}
	s.caught(t, Fly)

	s = newSim()
	s.move(0, 0.42, 0)
	for range 10 {
		s.move(0.2, 0, 0)
	}
	s.caught(t, Fly)

	s = newSim() // glide
	s.move(0, 0.42, 0)
	s.move(0, 0.33, 0)
	for range 20 {
		s.move(0, -0.03, 0)
	}
	s.caught(t, Fly)

	s = newSim()
	for range 40 {
		s.move(0.66, 0, 0)
	}
	s.caught(t, Speed)

	s = newSim()
	s.move(0, 1, 0)
	s.caught(t, Step)

	s = newSim() // timer: 2x game speed
	for range 100 {
		s.now = s.now.Add(25 * time.Millisecond)
		s.packet(s.pos.Add(protocol.Vec3{X: 0.2}))
	}
	s.caught(t, Timer)

	s = newSim()
	s.w.Fill(protocol.BlockPos{X: 2, Y: 64, Z: -3}, protocol.BlockPos{X: 2, Y: 67, Z: 3}, stone(s))
	for range 12 {
		s.move(0.28, 0, 0)
	}
	s.caught(t, NoClip)
	if s.pos.X > 2 {
		t.Fatal("went through the wall", s.pos)
	}
}

func TestKnockback(t *testing.T) {
	s := newSim()
	s.p.Velocity(s.now, protocol.Vec3{X: 0.4, Y: 0.36})
	v, x := 0.36, 0.4
	for i := 0; i < 40 && s.pos.Y+v > 64; i++ {
		s.move(x, v, 0)
		v, x = predicted(v), x*0.91
	}
	s.move(x, 64-s.pos.Y, 0)
	for range 20 {
		s.move(0, 0, 0)
	}
	s.clean(t)

	s = newSim()
	s.p.Velocity(s.now, protocol.Vec3{X: 0.4, Y: 0.36})
	for range 30 {
		s.move(0, 0, 0)
	}
	s.caught(t, AntiKnockback)
}

func TestNoAirJumpAfterSetBack(t *testing.T) {
	s := newSim()
	for range 30 { // fly up, obeying every set back
		s.move(0, 0.42, 0)
		if s.last.Action != OK {
			s.p.Teleport(s.pos, 1)
			s.p.TeleportConfirm(1)
		}
	}
	s.caught(t, Fly)
	if s.pos.Y > 67 {
		t.Fatal("kept climbing", s.pos.Y)
	}
}

func TestTeleportIgnored(t *testing.T) {
	s := newSim()
	s.p.Teleport(protocol.Vec3{X: 30, Y: 64, Z: 30}, 7)
	s.move(0.2, 0, 0)
	if !s.last.Ignore {
		t.Fatal("applied before confirm")
	}
	s.p.TeleportConfirm(7)
	s.pos = protocol.Vec3{X: 30, Y: 64, Z: 30}
	s.move(0.2, 0, 0)
	s.clean(t)
}

func TestGlideMomentumAfterFlight(t *testing.T) {
	s := newSim()
	s.pos.Y = 80
	s.p.move.pos.Y = 80
	s.p.SetMovement(Movement{Flying: true})
	for range 15 {
		s.move(1.8, -1, 0)
	}
	s.p.SetMovement(Movement{}) // glide ends in the air
	h, v := 1.8, -1.0
	for s.pos.Y > 64 {
		h, v = h*0.91, predicted(v)
		s.move(h, max(v, 64-s.pos.Y), 0)
	}
	for range 30 {
		h *= 0.546 // ground friction
		s.move(max(h, 0.28), 0, 0)
	}
	s.clean(t)
}

func TestJumpRightAfterLedge(t *testing.T) {
	for _, late := range []bool{false, true} {
		s := newSim()
		s.w.SetBlock(protocol.BlockPos{Y: 64}, mcdata.State("stone"))
		s.pos.Y, s.p.move.pos.Y, s.p.move.fresh = 65, 65, true
		s.move(0.4, 0, 0)
		s.move(0.5, 0, 0) // leaves the block, still "on ground" for the client
		if late {
			s.move(0.2, 0, 0) // a second tick in the air: no jump
		}
		s.move(0.2, 0.42, 0)
		if late {
			s.caught(t, Fly)
		} else {
			s.clean(t)
		}
	}
}

func TestLandAndLeaveLedge(t *testing.T) {
	s := newSim()
	s.w.SetBlock(protocol.BlockPos{Y: 64}, mcdata.State("stone"))
	s.pos.Y, s.p.move.pos.Y, s.p.move.fresh = 65, 65, true
	s.move(0.5, 0.42, 0)
	for v := predicted(0.42); s.pos.Y+v > 65; v = predicted(v) {
		s.move(0, v, 0)
	}
	s.move(0.4, 65-s.pos.Y, 0) // lands and leaves on the same tick
	s.move(0.2, predicted(0), 0)
	s.move(0.2, predicted(predicted(0)), 0)
	s.clean(t)
}

// The client's OnGround flag is forged by NoFall and Criticals hacks.
func TestOnGroundFromServer(t *testing.T) {
	s := newSim()
	send := func(y float64, claim bool) MoveResult {
		s.now = s.now.Add(50 * time.Millisecond)
		return s.p.Move(s.now, s.w, &protocol.PlayerMove{Pos: protocol.Vec3{X: 0.5, Y: y, Z: 0.5}, HasPos: true, OnGround: claim})
	}
	// Criticals: a tiny hop while claiming to be airborne.
	if !send(64.0625, false).OnGround || !send(64, false).OnGround {
		t.Fatal("packet criticals left the ground")
	}
	// NoFall: claiming the ground in mid air.
	if send(64.42, true).OnGround {
		t.Fatal("airborne player on ground")
	}
	s.clean(t)
}

func TestImpossibleRotation(t *testing.T) {
	s := newSim()
	s.now = s.now.Add(50 * time.Millisecond)
	if r := s.p.Move(s.now, s.w, &protocol.PlayerMove{Pitch: 180, HasRot: true}); !r.Ignore {
		t.Fatal("applied", r)
	}
	s.caught(t, KillAura)
}

// Insisting on a block the server does not have ends on the real ground.
func TestGhostBlockDropsToGround(t *testing.T) {
	s := newSim()
	s.move(0, 0.42, 0)
	s.move(0, 0.333, 0)
	backs := 0
	for range 20 {
		s.move(0, 0, 0)
		if s.last.Dropped {
			break
		}
		if s.last.Hover {
			backs++
			s.p.Teleport(s.pos, 0)
			s.p.TeleportConfirm(0)
		}
	}
	if backs != hoverLimit-1 {
		t.Fatal("set backs before the drop:", backs)
	}
	if !s.last.Dropped || !s.last.Hover || s.last.SetBack.Y != 64 {
		t.Fatalf("not dropped: %+v", s.last)
	}
	s.pos = s.last.SetBack
	s.p.Teleport(s.pos, 0)
	s.p.TeleportConfirm(0)
	s.move(0, 0, 0)
	if !s.last.OnGround || s.last.Landed < 0.7 {
		t.Fatalf("fall not paid: %+v", s.last)
	}
}

// Keeping only the horizontal part of the knockback away is noticed too.
func TestHorizontalKnockback(t *testing.T) {
	for _, taken := range []bool{false, true} {
		s := newSim()
		s.p.Velocity(s.now, protocol.Vec3{X: 0.4, Y: 0.4})
		dx, v := 0.0, 0.42
		if taken {
			dx = 0.35
		}
		for s.pos.Y+v > 64 || v > 0 {
			s.move(dx, v, 0)
			v = predicted(v)
			dx *= 0.91
		}
		s.move(dx, 64-s.pos.Y, 0)
		for range 10 {
			s.move(0, 0, 0)
		}
		for range 10 {
			s.now = s.now.Add(time.Second)
			s.move(0, 0, 0)
		}
		if taken {
			s.clean(t)
		} else {
			s.caught(t, AntiKnockback)
		}
	}
}
