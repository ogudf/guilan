package server

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/world"
)

// circuit is a redstone world on a stone floor at y 63, ticked by hand.
func circuit(t *testing.T) *World {
	t.Helper()
	s := New(Options{Redstone: true})
	w, err := s.NewWorld("red", world.NewFlat(20, 63))
	if err != nil {
		t.Fatal(err)
	}
	return w
}

func at(x, y, z int32) protocol.BlockPos { return protocol.BlockPos{X: x, Y: y, Z: z} }

func put(w *World, x, y, z int32, name string, kv ...string) {
	w.SetBlock(at(x, y, z), mcdata.StateWith(name, kv...))
}

func run(w *World, ticks int) {
	for range ticks {
		w.timers.tick(w.actor, w.panicked)
		w.tickRedstone()
	}
}

func expect(t *testing.T, w *World, p protocol.BlockPos, prop, want string) {
	t.Helper()
	if got := mcdata.Property(w.Block(p), prop); got != want {
		t.Errorf("%s at %v: %s = %q, want %q", mcdata.BlockName(w.Block(p)), p, prop, got, want)
	}
}

func lever(w *World, x int32, on bool) {
	put(w, x, 64, 0, "lever", "face", "floor", "powered", onOff(on))
}

func TestRedstoneWireAndLamp(t *testing.T) {
	w := circuit(t)
	lever(w, 0, true)
	put(w, 5, 63, 0, "redstone_lamp")
	for x := int32(1); x <= 17; x++ {
		if x != 5 {
			put(w, x, 63, 0, "stone")
		}
		put(w, x, 64, 0, "redstone_wire")
	}
	run(w, 2)
	expect(t, w, at(1, 64, 0), "power", "15")
	expect(t, w, at(10, 64, 0), "power", "6")
	expect(t, w, at(17, 64, 0), "power", "0")
	expect(t, w, at(5, 63, 0), "lit", "true") // under the wire
	lever(w, 0, false)
	run(w, 10)
	expect(t, w, at(1, 64, 0), "power", "0")
	expect(t, w, at(10, 64, 0), "power", "0")
	expect(t, w, at(5, 63, 0), "lit", "false")
}

func TestRedstoneTorchAndRepeater(t *testing.T) {
	w := circuit(t)
	// Lever, stone, torch on its side (an inverter), then a repeater.
	put(w, 0, 64, 0, "lever", "face", "wall", "facing", "west")
	put(w, 1, 64, 0, "stone")
	put(w, -1, 64, 0, "air")
	put(w, 0, 64, 0, "air")
	put(w, 2, 64, 0, "redstone_wall_torch", "facing", "east")
	put(w, 3, 64, 0, "repeater", "facing", "west", "delay", "2")
	put(w, 4, 64, 0, "redstone_lamp")
	run(w, 12)
	expect(t, w, at(2, 64, 0), "lit", "true")
	expect(t, w, at(3, 64, 0), "powered", "true")
	expect(t, w, at(4, 64, 0), "lit", "true")
	put(w, 1, 65, 0, "lever", "face", "floor", "powered", "true")
	run(w, 16)
	expect(t, w, at(2, 64, 0), "lit", "false")
	expect(t, w, at(3, 64, 0), "powered", "false")
	expect(t, w, at(4, 64, 0), "lit", "false")
}

func TestRedstonePiston(t *testing.T) {
	w := circuit(t)
	put(w, 1, 64, 0, "sticky_piston", "facing", "east")
	put(w, 2, 64, 0, "stone")
	lever(w, 0, true)
	run(w, 5)
	expect(t, w, at(1, 64, 0), "extended", "true")
	if mcdata.BlockName(w.Block(at(2, 64, 0))) != "piston_head" || w.Block(at(3, 64, 0)) != mcdata.State("stone") {
		t.Fatal("not pushed")
	}
	lever(w, 0, false)
	run(w, 5)
	if w.Block(at(2, 64, 0)) != mcdata.State("stone") || w.Block(at(3, 64, 0)) != 0 {
		t.Fatal("not pulled back")
	}
	put(w, 2, 64, 0, "obsidian")
	lever(w, 0, true)
	run(w, 5)
	expect(t, w, at(1, 64, 0), "extended", "false")
}

func TestRedstoneComparatorAndEvents(t *testing.T) {
	w := circuit(t)
	put(w, 0, 64, 0, "cake", "bites", "2")
	put(w, 1, 64, 0, "comparator", "facing", "west")
	put(w, 2, 64, 0, "redstone_wire")
	put(w, 3, 64, 0, "redstone_lamp")
	refuse := true
	w.s.Hooks.Redstone.Add(func(e *RedstoneEvent) bool {
		e.Cancelled = refuse && mcdata.BlockName(e.Old) == "redstone_lamp"
		return true
	})
	run(w, 6)
	expect(t, w, at(2, 64, 0), "power", "10")
	expect(t, w, at(3, 64, 0), "lit", "false")
	refuse = false
	put(w, 0, 64, 0, "cake", "bites", "6")
	run(w, 6)
	expect(t, w, at(2, 64, 0), "power", "2")
	expect(t, w, at(3, 64, 0), "lit", "true")
}

func TestRedstoneOffByDefault(t *testing.T) {
	s := New(Options{})
	w, _ := s.NewWorld("red", world.NewFlat(20, 63))
	lever(w, 0, true)
	put(w, 1, 64, 0, "redstone_lamp")
	run(w, 5)
	expect(t, w, at(1, 64, 0), "lit", "false")
}
