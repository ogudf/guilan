package anticheat

import (
	"math/rand"
	"testing"
	"time"

	"github.com/ogudf/guilan/protocol"
)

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
