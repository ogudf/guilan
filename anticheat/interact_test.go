package anticheat

import (
	"testing"
	"time"

	"github.com/ogudf/guilan/protocol"
)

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
