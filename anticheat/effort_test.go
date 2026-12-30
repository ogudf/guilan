package anticheat

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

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
