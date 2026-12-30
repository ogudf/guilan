package anticheat

import (
	"testing"
	"time"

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

func stone(s *sim) uint16 { return s.w.Block(protocol.BlockPos{Y: 61}) }

func (s *sim) attack(target int32, at protocol.Vec3, yaw float32) Action {
	h := &History{}
	h.Add(s.now, at)
	s.p.Move(s.now, s.w, &protocol.PlayerMove{Yaw: yaw, HasRot: true})
	s.p.Move(s.now, s.w, &protocol.PlayerMove{Yaw: yaw, HasRot: true})
	a := s.p.Attack(s.now, s.w, Attack{Target: target, Eye: s.pos.Add(protocol.Vec3{Y: 1.62}), History: h, Width: 0.6, Height: 1.8})
	s.p.Swing(s.now)
	return a
}
