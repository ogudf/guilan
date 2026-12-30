package server

import (
	"testing"

	"github.com/ogudf/guilan/protocol"
)

func TestRiding(t *testing.T) {
	_, w := stopped(t, Options{})
	p, l := add(w, "Ana")
	horse := w.Spawn(NewEntity("horse", w.Blocks.Spawn))
	stand := w.Spawn(NewEntity("armor_stand", w.Blocks.Spawn))
	if horse.AddPassenger(nil) || horse.AddPassenger(horse) || !horse.AddPassenger(p.Entity) || !horse.AddPassenger(p.Entity) {
		t.Fatal("mounting")
	}
	if !stand.AddPassenger(horse) || p.Entity.AddPassenger(stand) {
		t.Fatal("a chain must not loop")
	}
	if p.Vehicle() != horse || len(horse.Passengers()) != 1 || len(sent[*protocol.SetPassengers](l)) == 0 {
		t.Fatal("not told")
	}
	stand.loc.X += 4
	w.carry()
	if horse.loc.X != stand.loc.X || p.loc.X != stand.loc.X || p.loc.Y <= stand.loc.Y {
		t.Fatal("passengers left behind", p.loc)
	}
	p.Dismount()
	if p.Vehicle() != nil || len(horse.riders) != 0 || p.loc.Vec3 != horse.loc.Vec3 {
		t.Fatal("dismount")
	}
	horse.unmount()
	if horse.vehicle != nil || len(stand.riders) != 0 {
		t.Fatal("links kept")
	}
}
