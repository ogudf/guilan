package server

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

func block(t *testing.T, w *World, x, y, z int32, name string) {
	t.Helper()
	if got := mcdata.BlockName(w.Block(at(x, y, z))); got != name {
		t.Errorf("block at %d %d %d = %s, want %s", x, y, z, got, name)
	}
}

func TestPistonQuasiConnectivity(t *testing.T) {
	w := circuit(t)
	put(w, 0, 64, 0, "piston", "facing", "east")
	put(w, 0, 66, 0, "redstone_block") // two above: only QC reaches it
	run(w, 6)
	expect(t, w, at(0, 64, 0), "extended", "false") // no update yet
	put(w, 0, 64, 1, "stone")
	run(w, 6)
	expect(t, w, at(0, 64, 0), "extended", "true")
}

func TestPistonTimingAndSlime(t *testing.T) {
	w := circuit(t)
	put(w, 0, 64, 0, "sticky_piston", "facing", "up")
	put(w, 0, 65, 0, "slime_block")
	put(w, 1, 65, 0, "stone")
	put(w, -1, 64, 0, "redstone_block")
	run(w, 1)
	block(t, w, 0, 65, 0, "moving_piston")
	run(w, 2)
	block(t, w, 0, 65, 0, "piston_head")
	block(t, w, 0, 66, 0, "slime_block")
	block(t, w, 1, 66, 0, "stone") // dragged by the slime
	block(t, w, 1, 65, 0, "air")
	put(w, -1, 64, 0, "air")
	run(w, 4)
	block(t, w, 0, 65, 0, "slime_block")
	block(t, w, 1, 65, 0, "stone")
	block(t, w, 1, 66, 0, "air")
}

func TestPistonLimitAndBroken(t *testing.T) {
	w := circuit(t)
	put(w, 0, 64, 0, "piston", "facing", "east")
	for x := int32(1); x <= 13; x++ {
		put(w, x, 64, 0, "stone")
	}
	put(w, 0, 65, 0, "redstone_block")
	run(w, 6)
	expect(t, w, at(0, 64, 0), "extended", "false")
	put(w, 13, 64, 0, "torch")
	put(w, 0, 64, 1, "stone")
	run(w, 6)
	expect(t, w, at(0, 64, 0), "extended", "true")
	block(t, w, 13, 64, 0, "stone")
}

func TestRepeaterDelayLockAndPulse(t *testing.T) {
	w := circuit(t)
	put(w, 1, 64, 0, "repeater", "facing", "west", "delay", "3")
	lever(w, 0, true)
	run(w, 5)
	expect(t, w, at(1, 64, 0), "powered", "false")
	run(w, 1)
	expect(t, w, at(1, 64, 0), "powered", "true")
	// A repeater into the side locks it.
	put(w, 1, 64, 1, "repeater", "facing", "south")
	put(w, 1, 64, 2, "redstone_block")
	run(w, 4)
	expect(t, w, at(1, 64, 0), "locked", "true")
	lever(w, 0, false)
	run(w, 10)
	expect(t, w, at(1, 64, 0), "powered", "true")
	put(w, 1, 64, 2, "air")
	run(w, 12)
	expect(t, w, at(1, 64, 0), "powered", "false")
}

func TestComparatorSubtract(t *testing.T) {
	w := circuit(t)
	put(w, 1, 64, 0, "comparator", "facing", "west", "mode", "subtract")
	put(w, 2, 64, 0, "redstone_wire")
	put(w, 0, 64, 0, "redstone_block")
	put(w, 1, 64, 3, "redstone_block")
	put(w, 1, 64, 2, "redstone_wire")
	put(w, 1, 64, 1, "redstone_wire")
	run(w, 6)
	expect(t, w, at(2, 64, 0), "power", "1") // 15 - 14
}

func TestTorchBurnout(t *testing.T) {
	w := circuit(t)
	// A torch powering, through the block above it and wire, the block it
	// hangs on.
	put(w, 0, 64, 0, "stone")
	put(w, 1, 65, 0, "stone")
	put(w, 0, 65, 0, "redstone_wire")
	put(w, 1, 66, 0, "redstone_wire")
	put(w, 1, 64, 0, "redstone_wall_torch", "facing", "east")
	run(w, 80)
	expect(t, w, at(1, 64, 0), "lit", "false")
}

func TestObserverPulse(t *testing.T) {
	w := circuit(t)
	put(w, 1, 64, 0, "observer", "facing", "west")
	put(w, 2, 64, 0, "redstone_lamp")
	run(w, 8)
	expect(t, w, at(2, 64, 0), "lit", "false")
	put(w, 0, 64, 0, "stone")
	run(w, 2)
	expect(t, w, at(1, 64, 0), "powered", "true")
	expect(t, w, at(2, 64, 0), "lit", "true")
	run(w, 2)
	expect(t, w, at(1, 64, 0), "powered", "false")
	run(w, 4)
	expect(t, w, at(2, 64, 0), "lit", "false")
}

func TestPoweredRailReach(t *testing.T) {
	w := circuit(t)
	for x := int32(0); x < 12; x++ {
		put(w, x, 64, 0, "powered_rail", "shape", "east_west")
	}
	put(w, 0, 64, 1, "redstone_block")
	run(w, 2)
	expect(t, w, at(8, 64, 0), "powered", "true")
	expect(t, w, at(9, 64, 0), "powered", "false")
}

func TestRailJunctionSwitches(t *testing.T) {
	w := circuit(t)
	put(w, 0, 64, 0, "rail")
	put(w, 1, 64, 0, "rail")
	put(w, -1, 64, 0, "rail")
	put(w, 0, 64, 1, "rail")
	put(w, 0, 64, -1, "lever", "face", "floor")
	before := mcdata.Property(w.Block(at(0, 64, 0)), "shape")
	put(w, 0, 64, -1, "lever", "face", "floor", "powered", "true")
	run(w, 2)
	if after := mcdata.Property(w.Block(at(0, 64, 0)), "shape"); after == before {
		t.Errorf("junction kept %s", after)
	}
}

func TestDoorBothHalvesAndBulb(t *testing.T) {
	w := circuit(t)
	put(w, 0, 64, 0, "oak_door", "half", "lower")
	put(w, 0, 65, 0, "oak_door", "half", "upper")
	put(w, 3, 64, 0, "waxed_copper_bulb")
	put(w, 1, 64, 0, "redstone_block")
	put(w, 4, 64, 0, "redstone_block")
	run(w, 2)
	expect(t, w, at(0, 65, 0), "open", "true")
	expect(t, w, at(3, 64, 0), "lit", "true")
	put(w, 1, 64, 0, "air")
	put(w, 4, 64, 0, "air")
	run(w, 2)
	expect(t, w, at(0, 65, 0), "open", "false")
	expect(t, w, at(3, 64, 0), "lit", "true") // it stays
}

func TestTargetTripwireAndTNT(t *testing.T) {
	w := circuit(t)
	put(w, -1, 64, 0, "stone")
	put(w, 4, 64, 0, "stone")
	put(w, 0, 64, 0, "tripwire_hook", "facing", "east")
	put(w, 3, 64, 0, "tripwire_hook", "facing", "west")
	put(w, 1, 64, 0, "tripwire")
	put(w, 2, 64, 0, "tripwire")
	run(w, 2)
	expect(t, w, at(0, 64, 0), "attached", "true")
	e := w.Spawn(NewEntity("pig", protocol.At(1.5, 64, 0.5)))
	run(w, 2)
	expect(t, w, at(0, 64, 0), "powered", "true")
	expect(t, w, at(3, 64, 0), "powered", "true")
	e.Remove()
	run(w, 24)
	expect(t, w, at(0, 64, 0), "powered", "false")

	put(w, 0, 64, 5, "tnt")
	put(w, 1, 64, 5, "redstone_block")
	block(t, w, 0, 64, 5, "air")
	if n := len(w.Entities()); n != 1 || w.Entities()[0].TypeName() != "tnt" {
		t.Errorf("entities %d, want the lit TNT", n)
	}
}

func TestPlate(t *testing.T) {
	w := circuit(t)
	put(w, 0, 64, 0, "oak_pressure_plate")
	put(w, 1, 64, 0, "redstone_lamp")
	e := w.Spawn(NewEntity("pig", protocol.At(0.5, 64, 0.5)))
	run(w, 2)
	expect(t, w, at(0, 64, 0), "powered", "true")
	expect(t, w, at(1, 64, 0), "lit", "true")
	e.Remove()
	run(w, 30)
	expect(t, w, at(0, 64, 0), "powered", "false")
	expect(t, w, at(1, 64, 0), "lit", "false")
}
