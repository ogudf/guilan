package server

import (
	"slices"

	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/world"
)

// EntitiesIn returns the entities (players included) whose hitbox touches box,
// ordered by ID. The dead are left out, as in the other queries.
func (w *World) EntitiesIn(box world.AABB) []*Entity {
	return slices.DeleteFunc(w.Entities(), func(e *Entity) bool { return e.dead || !e.Box().Intersects(box) })
}

// EntitiesNear returns the entities within radius of at, nearest first.
func (w *World) EntitiesNear(at protocol.Vec3, radius float64) []*Entity {
	l := slices.DeleteFunc(w.Entities(), func(e *Entity) bool { return e.dead || e.loc.Distance(at) > radius })
	slices.SortStableFunc(l, func(a, b *Entity) int {
		switch x, y := a.loc.Distance(at), b.loc.Distance(at); {
		case x < y:
			return -1
		case x > y:
			return 1
		}
		return 0
	})
	return l
}

// Nearest returns the closest entity within radius that keep accepts (nil
// accepts all), or nil.
func (w *World) Nearest(at protocol.Vec3, radius float64, keep func(*Entity) bool) *Entity {
	for _, e := range w.EntitiesNear(at, radius) {
		if keep == nil || keep(e) {
			return e
		}
	}
	return nil
}

// NearestPlayer is the closest living, visible to mobs, player within radius:
// spectators and restricted players are skipped. nil if there is none.
func (w *World) NearestPlayer(at protocol.Vec3, radius float64) *Player {
	e := w.Nearest(at, radius, func(e *Entity) bool {
		p := e.player
		return p != nil && !p.restricted && p.health > 0 && p.GameMode() != protocol.Spectator
	})
	if e == nil {
		return nil
	}
	return e.player
}
