package server

import (
	"math"

	"github.com/ogudf/guilan/protocol"
)

const (
	// Protocol 771 (1.21.6) introduced the locator bar.
	waypointProtocol = 771
	// Beyond this the client only learns the direction, as in vanilla.
	waypointFar = 332
)

// onLocator is visible without the limits of what the client has loaded.
// Sneaking and invisible players are left out, and spectators are only shown to
// spectators.
func (w *World) onLocator(v, o *Player) bool {
	e := o.Entity
	if o == v || !w.LocatorBar || v.restricted || o.restricted || o.sneaking ||
		e.meta.Flags&protocol.FlagInvisible != 0 || e.hidden[v.eid()] {
		return false
	}
	if o.GameMode() == protocol.Spectator && v.GameMode() != protocol.Spectator {
		return false
	}
	if e.VisibleTo != nil && !e.VisibleTo(v) {
		return false
	}
	if !w.s.Hooks.CanSee.Run(func(h func(*Player, *Entity) bool) bool { return h(v, e) }) {
		return false
	}
	return true
}

func waypoint(v, o *Player) protocol.Waypoint {
	wp := protocol.Waypoint{UUID: o.uuid}
	dx, dz := o.loc.X-v.loc.X, o.loc.Z-v.loc.Z
	if math.Hypot(dx, dz) > waypointFar {
		// Whole degrees, so that small movements send nothing.
		deg := math.Round(math.Atan2(-dx, dz) * 180 / math.Pi)
		wp.Far, wp.Azimuth = true, float32(deg*math.Pi/180)
	} else {
		wp.Pos = o.loc.Block()
	}
	return wp
}

// syncWaypoints sends what changed on each player's locator bar.
func (w *World) syncWaypoints(players []*Player) {
	for _, v := range players {
		if v.Protocol() < waypointProtocol {
			continue
		}
		for _, o := range players {
			id := o.eid()
			old, shown := v.waypoints[id]
			if !w.onLocator(v, o) {
				if shown {
					v.untrack(id)
				}
				continue
			}
			wp := waypoint(v, o)
			if shown && wp == old {
				continue
			}
			if v.waypoints == nil {
				v.waypoints = map[int32]protocol.Waypoint{}
			}
			v.waypoints[id] = wp
			if shown {
				wp.Action = protocol.WaypointUpdate
			}
			v.Send(&wp)
		}
	}
}

func (p *Player) untrack(id int32) {
	if wp, ok := p.waypoints[id]; ok {
		delete(p.waypoints, id)
		p.Send(&protocol.Waypoint{Action: protocol.WaypointUntrack, UUID: wp.UUID})
	}
}

// forgetWaypoints clears the bar of a player leaving the world, and takes it
// off everyone else's.
func (w *World) forgetWaypoints(p *Player) {
	for id := range p.waypoints {
		p.untrack(id)
	}
	for _, o := range w.players {
		o.untrack(p.eid())
	}
}
