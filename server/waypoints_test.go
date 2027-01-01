package server

import (
	"math"
	"testing"

	mcnet "github.com/ogudf/guilan/net"
	"github.com/ogudf/guilan/protocol"
)

type dots struct {
	virtualLink
	got []protocol.Waypoint
}

func (d *dots) Protocol() int32 { return waypointProtocol }

func (d *dots) Send(pk protocol.Packet) bool {
	if w, ok := pk.(*protocol.Waypoint); ok {
		d.got = append(d.got, *w)
	}
	return true
}

func TestLocatorBar(t *testing.T) {
	s := New(Options{})
	w := &World{s: s, players: map[int32]*Player{}, LocatorBar: true}
	join := func(name string) (*Player, *dots) {
		d := &dots{}
		p := newPlayer(s, d, mcnet.Profile{Name: name, UUID: protocol.OfflineUUID(name)}, func() {})
		w.players[p.eid()] = p
		return p, d
	}
	a, seen := join("a")
	b, _ := join("b")
	step := func(want ...protocol.WaypointAction) []protocol.Waypoint {
		t.Helper()
		seen.got = nil
		w.syncWaypoints(w.Players())
		if len(seen.got) != len(want) {
			t.Fatal(seen.got, want)
		}
		for i := range want {
			if seen.got[i].Action != want[i] {
				t.Fatal(seen.got, want)
			}
		}
		return seen.got
	}

	step(protocol.WaypointTrack)
	step()
	b.loc.X = 10
	step(protocol.WaypointUpdate)
	b.loc.X, b.loc.Z = 0, 1000
	if got := step(protocol.WaypointUpdate)[0]; !got.Far || got.Azimuth != 0 {
		t.Fatal("south", got)
	}
	b.loc.X, b.loc.Z = -1000, 0
	if got := step(protocol.WaypointUpdate)[0]; math.Abs(float64(got.Azimuth)-math.Pi/2) > 1e-6 {
		t.Fatal("west", got)
	}
	b.sneaking = true
	step(protocol.WaypointUntrack)
	b.sneaking = false
	step(protocol.WaypointTrack)
	w.LocatorBar = false
	step(protocol.WaypointUntrack)
	w.LocatorBar = true
	step(protocol.WaypointTrack)
	seen.got = nil
	w.forgetWaypoints(b)
	if len(seen.got) != 1 || len(a.waypoints) != 0 {
		t.Fatal("leaving", seen.got)
	}
}
