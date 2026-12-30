package server

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

func TestWorldEntitiesAndBlocks(t *testing.T) {
	_, w := stopped(t, Options{})
	a, al := add(w, "Ana")
	_, bl := add(w, "Bia")
	removed := 0
	e := NewEntity("zombie", protocol.At(5, 65, 0))
	e.OnRemove = func(*Entity) { removed++ }
	if w.Spawn(e) != e || w.Spawn(e).EntityID() != e.id || w.Entity(e.id) != e || len(w.Entities()) != 3 || len(w.Players()) != 2 {
		t.Fatal("spawn")
	}
	hit, d := w.EntityHit(protocol.Vec3{X: 3, Y: 66}, protocol.Vec3{X: 1}, 10, a.Entity)
	if hit != e || d <= 0 || d > 2 {
		t.Fatal("ray", hit, d)
	}
	e.Remove()
	if w.Entity(e.id) != nil || removed != 1 {
		t.Fatal("despawn")
	}
	w.Message(protocol.T("oi"))
	w.BreakEffect(protocol.BlockPos{}, 0, nil)
	w.BreakEffect(protocol.BlockPos{}, mcdata.State("stone"), a)
	if len(sent[*protocol.Chat](al)) != 1 || len(sent[*protocol.WorldEvent](al)) != 0 || len(sent[*protocol.WorldEvent](bl)) != 1 {
		t.Fatal("broadcasts")
	}
	pos := protocol.BlockPos{Y: 70}
	if !w.SetBlock(pos, mcdata.State("stone")) || w.Block(pos) != mcdata.State("stone") {
		t.Fatal("blocks")
	}
}

func TestWorldTickAndQuit(t *testing.T) {
	s, w := stopped(t, Options{})
	p, _ := add(w, "Ana")
	ticks, every, panics := 0, 0, 0
	s.Hooks.Tick = append(s.Hooks.Tick, func(*World) { ticks++ })
	s.Hooks.WorldPanic = append(s.Hooks.WorldPanic, func(*World, any) { panics++ })
	w.Every(1, func() { every++ })
	w.After(1, func() { panic("contained") })
	w.tick()
	w.tick()
	if ticks != 2 || every != 2 || panics != 1 || w.Age() != 2 {
		t.Fatal(ticks, every, panics, w.Age())
	}
	p.Closed()
	w.tick()
	drain(s.coord)
	if len(w.players) != 0 || p.World() != nil || len(s.Players()) != 0 {
		t.Fatal("disconnected player stayed")
	}
}
