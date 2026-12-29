package anticheat

import (
	"math/rand"
	"testing"
	"time"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/world"
)

type sim struct {
	p    *Player
	w    *world.World
	now  time.Time
	pos  protocol.Vec3
	bad  []Violation
	last MoveResult
}

func newSim() *sim {
	s := &sim{w: world.NewFlat(80, 63), now: time.Unix(1000, 0), pos: protocol.Vec3{X: 0.5, Y: 64, Z: 0.5}}
	s.p = NewPlayer(nil, func(v Violation) { s.bad = append(s.bad, v) })
	s.move(0, 0, 0)
	return s
}

func (s *sim) move(dx, dy, dz float64) {
	s.now = s.now.Add(50 * time.Millisecond)
	s.packet(s.pos.Add(protocol.Vec3{X: dx, Y: dy, Z: dz}))
}

func (s *sim) packet(to protocol.Vec3) {
	s.last = s.p.Move(s.now, s.w, &protocol.PlayerMove{Pos: to, HasPos: true})
	if s.last.Action == OK {
		s.pos = to
	}
}

func (s *sim) jump(dx float64) {
	v := 0.42
	for range 30 {
		dy := v
		if s.pos.Y+dy <= 64 && v < 0 {
			s.move(dx, 64-s.pos.Y, 0)
			return
		}
		s.move(dx, dy, 0)
		v = predicted(v)
	}
}

func (s *sim) clean(t *testing.T) {
	t.Helper()
	if len(s.bad) > 0 {
		t.Fatalf("false positive: %+v", s.bad[0])
	}
}

func (s *sim) caught(t *testing.T, c Check) {
	t.Helper()
	for _, v := range s.bad {
		if v.Check == c {
			return
		}
	}
	t.Fatalf("%v not detected: %+v", c, s.bad)
}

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

func stone(s *sim) uint16 { return s.w.Block(protocol.BlockPos{Y: 61}) }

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

func (s *sim) attack(target int32, at protocol.Vec3, yaw float32) Action {
	h := &History{}
	h.Add(s.now, at)
	s.p.Move(s.now, s.w, &protocol.PlayerMove{Yaw: yaw, HasRot: true})
	s.p.Move(s.now, s.w, &protocol.PlayerMove{Yaw: yaw, HasRot: true})
	a := s.p.Attack(s.now, s.w, Attack{Target: target, Eye: s.pos.Add(protocol.Vec3{Y: 1.62}), History: h, Width: 0.6, Height: 1.8})
	s.p.Swing(s.now)
	return a
}

func TestCombat(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	s := newSim()
	front := protocol.Vec3{X: 0.5, Y: 64, Z: 3.5} // yaw 0 looks +Z
	for range 30 {
		s.now = s.now.Add(time.Duration(70+r.Intn(80)) * time.Millisecond)
		if s.attack(1, front, 0) != OK {
			t.Fatal("legit hit refused", s.bad)
		}
	}
	s.clean(t)

	s = newSim()
	if s.attack(1, protocol.Vec3{X: 0.5, Y: 64, Z: 5.5}, 0) == OK {
		t.Fatal("reach")
	}
	s.caught(t, Reach)

	s = newSim()
	if s.attack(1, front, 180) == OK { // twice 180: looking away
		s.attack(1, front, 180)
	}
	s.caught(t, KillAura)

	s = newSim()
	s.w.Fill(protocol.BlockPos{X: -2, Y: 64, Z: 2}, protocol.BlockPos{X: 2, Y: 67, Z: 2}, stone(s))
	if s.attack(1, front, 0) == OK {
		t.Fatal("through wall")
	}

	s = newSim()
	s.attack(1, front, 0)
	h := &History{}
	h.Add(s.now, front)
	if s.p.Attack(s.now, s.w, Attack{Target: 2, Eye: s.pos.Add(protocol.Vec3{Y: 1.62}), History: h, Width: 0.6, Height: 1.8}) == OK {
		t.Fatal("multiaura")
	}
}

func TestLagCompensatedReach(t *testing.T) {
	s := newSim()
	s.p.SetPing(300 * time.Millisecond)
	h := &History{}
	for i := range 10 { // target running away
		h.Add(s.now.Add(time.Duration(i-9)*50*time.Millisecond), protocol.Vec3{X: 0.5, Y: 64, Z: 2.5 + 0.28*float64(i)})
	}
	if a := s.p.Attack(s.now, s.w, Attack{Target: 1, Eye: s.pos.Add(protocol.Vec3{Y: 1.62}), History: h, Width: 0.6, Height: 1.8}); a != OK {
		t.Fatal(s.bad)
	}
}

func TestClicker(t *testing.T) {
	r := rand.New(rand.NewSource(2))
	s := newSim()
	for range 200 { // fast human
		s.now = s.now.Add(time.Duration(50+r.Intn(70)) * time.Millisecond)
		s.p.Swing(s.now)
	}
	s.clean(t)
	for range 100 {
		s.now = s.now.Add(80 * time.Millisecond)
		s.p.Swing(s.now)
	}
	s.caught(t, AutoClicker)
}

func TestBlocks(t *testing.T) {
	s := newSim()
	eye := s.pos.Add(protocol.Vec3{Y: 1.62})
	ground := protocol.BlockPos{X: 1, Y: 63, Z: 0}
	look := ground.Center().Sub(eye)
	if s.p.Place(s.now, s.w, eye, look, ground, protocol.FaceTop) != OK {
		t.Fatal("legit place")
	}
	for range 20 {
		s.p.DigStart(s.now, s.w, eye, look, ground, time.Second)
		s.now = s.now.Add(time.Second)
		if s.p.DigFinish(s.now, s.w, eye, look, ground) != OK {
			t.Fatal("legit dig")
		}
	}
	s.clean(t)
	if s.p.Place(s.now, s.w, eye, look, ground, protocol.FaceBottom) == OK {
		t.Fatal("hidden face")
	}
	for range 3 {
		s.p.DigStart(s.now, s.w, eye, look, ground, time.Second)
		s.now = s.now.Add(100 * time.Millisecond)
		s.p.DigFinish(s.now, s.w, eye, look, ground)
	}
	s.caught(t, Break)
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

func TestSight(t *testing.T) {
	s := newSim()
	eye := s.pos.Add(protocol.Vec3{Y: 1.62})
	buried := protocol.BlockPos{X: 1, Y: 62, Z: 0} // under the floor
	if s.p.DigStart(s.now, s.w, eye, buried.Center().Sub(eye), buried, time.Second) == OK {
		t.Fatal("dug a buried block")
	}
	ground := protocol.BlockPos{X: 1, Y: 63, Z: 0}
	if s.p.DigStart(s.now, s.w, eye, protocol.Vec3{Y: 1}, ground, time.Second) == OK {
		t.Fatal("dug without looking")
	}
	// A wall between the player and a block.
	stone := s.w.Block(protocol.BlockPos{Y: 61})
	behind := protocol.BlockPos{X: 3, Y: 65, Z: 0}
	s.w.SetBlock(behind, stone)
	if s.p.DigStart(s.now, s.w, eye, behind.Center().Sub(eye), behind, time.Second) != OK {
		t.Fatal("block in the open")
	}
	for y := int32(64); y <= 68; y++ {
		for z := int32(-3); z <= 3; z++ {
			s.w.SetBlock(protocol.BlockPos{X: 2, Y: y, Z: z}, stone)
		}
	}
	if s.p.DigStart(s.now, s.w, eye, behind.Center().Sub(eye), behind, time.Second) == OK {
		t.Fatal("dug through a wall")
	}
	if s.p.Place(s.now, s.w, eye, behind.Center().Sub(eye), behind, protocol.FaceWest) == OK {
		t.Fatal("used a block through a wall")
	}
}

func TestDigBesideTheCrosshair(t *testing.T) {
	s := newSim()
	eye := s.pos.Add(protocol.Vec3{Y: 1.62})
	neighbour := protocol.BlockPos{X: 2, Y: 63, Z: 0}
	look := protocol.Vec3{X: 1.6, Y: 64, Z: 0.5}.Sub(eye) // on the block before it
	s.p.DigStart(s.now, s.w, eye, look, neighbour, time.Second)
	s.now = s.now.Add(time.Second)
	if s.p.DigFinish(s.now, s.w, eye, look, neighbour) == OK {
		t.Fatal("broke a block beside the crosshair")
	}
}

// A mine puts something solid where the player has just dug, before the client
// knows: the block behind it is already being dug.
func TestDigBehindAMinedBlock(t *testing.T) {
	s := newSim()
	eye := s.pos.Add(protocol.Vec3{Y: 1.62})
	stone := s.w.Block(protocol.BlockPos{Y: 61})
	front, back := protocol.BlockPos{X: 2, Y: 65}, protocol.BlockPos{X: 3, Y: 65}
	for y := int32(64); y <= 67; y++ {
		for z := int32(-2); z <= 2; z++ {
			s.w.SetBlock(protocol.BlockPos{X: 2, Y: y, Z: z}, stone)
		}
	}
	s.w.SetBlock(back, stone)
	look := front.Center().Sub(eye)
	dig := func(pos protocol.BlockPos) Action {
		if a := s.p.DigStart(s.now, s.w, eye, look, pos, 100*time.Millisecond); a != OK {
			return a
		}
		s.now = s.now.Add(100 * time.Millisecond)
		return s.p.DigFinish(s.now, s.w, eye, look, pos)
	}
	if dig(back) == OK {
		t.Fatal("dug through a wall")
	}
	if dig(front) != OK {
		t.Fatal("front block")
	}
	// The server left front solid.
	if dig(back) != OK {
		t.Fatal("block behind the mined one", s.bad)
	}
	s.now = s.now.Add(2 * minedGrace)
	if dig(back) == OK {
		t.Fatal("the mined block stayed see through")
	}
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

// Wurst hacks that need more than one tick to tell apart from play.
func TestEffortCheats(t *testing.T) {
	s := newSim() // NoSlowdown
	s.p.SetMovement(Movement{Using: true})
	for range 30 {
		s.move(0.28, 0, 0)
	}
	s.caught(t, Speed)

	s = newSim() // slowed down as the client should
	s.p.SetMovement(Movement{Using: true})
	for i := range 30 {
		s.move(max(0.06, 0.28-0.03*float64(i)), 0, 0)
	}
	s.clean(t)

	s = newSim() // NoWeb
	web := mcdata.StateWith("cobweb")
	s.w.Fill(protocol.BlockPos{X: -1, Y: 64, Z: -1}, protocol.BlockPos{X: 6, Y: 64, Z: 1}, web)
	for range 12 {
		s.move(0.28, 0, 0)
	}
	s.caught(t, Speed)

	water := mcdata.StateWith("water")
	s = newSim() // Jesus
	s.w.Fill(protocol.BlockPos{X: 1, Y: 63, Z: -2}, protocol.BlockPos{X: 12, Y: 63, Z: 2}, water)
	for i := range 35 {
		s.move(0.28, 0.05*float64(i%2)-0.05*float64((i+1)%2), 0)
	}
	s.caught(t, Fly)

	s = newSim() // glide that never comes down
	s.p.SetMovement(Movement{Flying: true, Gliding: true})
	s.move(0, 5, 0)
	for range 100 {
		s.move(0.7, 0, 0)
	}
	s.caught(t, Fly)

	s = newSim() // a real glide
	s.p.SetMovement(Movement{Flying: true, Gliding: true})
	s.move(0, 8, 0)
	for range 100 {
		s.move(0.7, -0.07, 0)
	}
	s.clean(t)

	s = newSim() // NoLevitation
	s.p.SetMovement(Movement{SlowFall: true, Levitating: true})
	for range 30 {
		s.move(0, 0, 0)
	}
	s.caught(t, Fly)

	s = newSim() // short teleport: never applied
	s.move(5, 0, 0)
	if s.last.Action == OK {
		t.Fatal("jump of 5 blocks accepted")
	}
}

func TestInventoryWalkAndThrow(t *testing.T) {
	s := newSim()
	click := &protocol.ClickWindow{}
	for range 4 {
		s.move(0.2, 0, 0)
	}
	if s.p.Click(s.now, click) != OK {
		t.Fatal("momentum taken for walking")
	}
	for range 8 {
		s.move(0.2, 0, 0)
	}
	if s.p.Click(s.now, click) == OK {
		t.Fatal("clicked while walking")
	}
	for range 10 { // holding right click
		s.now = s.now.Add(200 * time.Millisecond)
		if s.p.Use(s.now) != OK {
			t.Fatal("legit use")
		}
	}
	out := OK
	for range 30 {
		out = max(out, s.p.Use(s.now))
	}
	if out == OK {
		t.Fatal("threw a whole stack at once")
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
