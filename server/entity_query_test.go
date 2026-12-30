package server

import (
	"testing"

	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/world"
)

func TestEntityQueries(t *testing.T) {
	_, w := stopped(t, Options{})
	p, _ := add(w, "Ana")
	at := p.loc.Vec3
	zombie := w.Spawn(NewEntity("zombie", protocol.Location{Vec3: at.Add(protocol.Vec3{X: 3})}))
	cow := w.Spawn(NewEntity("cow", protocol.Location{Vec3: at.Add(protocol.Vec3{X: 1})}))
	if l := w.EntitiesNear(at, 5); len(l) != 3 || l[0] != p.Entity || l[1] != cow || l[2] != zombie {
		t.Fatal("not nearest first", len(l))
	}
	if l := w.EntitiesIn(world.Box(zombie.loc.Vec3, .1, .1)); len(l) != 1 || l[0] != zombie {
		t.Fatal(l)
	}
	if e := w.Nearest(at, 5, func(e *Entity) bool { return e == zombie }); e != zombie {
		t.Fatal(e)
	}
	if w.Nearest(at, .5, func(e *Entity) bool { return e != p.Entity }) != nil || w.NearestPlayer(at, 5) != p {
		t.Fatal("radius")
	}
	p.gamemode.Store(int32(protocol.Spectator))
	cow.dead = true
	if w.NearestPlayer(at, 5) != nil || w.Nearest(at, 5, nil) != p.Entity || len(w.EntitiesNear(at, 5)) != 2 {
		t.Fatal("spectators and the dead")
	}
}
