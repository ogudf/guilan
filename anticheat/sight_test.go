package anticheat

import (
	"testing"
	"time"

	"github.com/ogudf/guilan/protocol"
)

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
