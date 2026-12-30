package server

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/world"
)

func TestUnstickFromDugBlock(t *testing.T) {
	blocks := world.New()
	under := protocol.BlockPos{Y: 63}
	blocks.SetBlock(under, mcdata.State("stone"))
	s := &Server{}
	w := &World{s: s, Blocks: blocks, players: map[int32]*Player{}}
	p := &Player{s: s, sess: &barLink{}}
	p.Entity = &Entity{world: w, player: p}
	p.loc.Vec3 = protocol.Vec3{X: 0.5, Y: 64, Z: 0.5}

	p.noteDig(&protocol.PlayerDig{Status: protocol.DigFinish, Pos: under})
	p.unstick()
	if p.pendingTeleport != 0 {
		t.Fatal("standing on the block is not being stuck")
	}
	p.loc.Y = 63.4 // the client fell into the block the server kept
	p.unstick()
	if p.loc.Y != 64 || p.pendingTeleport == 0 {
		t.Fatalf("not lifted: y=%v", p.loc.Y)
	}

	// A wall being dug is not a way up.
	wall := protocol.BlockPos{X: 1, Y: 64}
	blocks.SetBlock(wall, mcdata.State("stone"))
	p.pendingTeleport, p.dug = 0, nil
	p.noteDig(&protocol.PlayerDig{Status: protocol.DigStart, Pos: wall})
	p.loc.X = 1.2
	p.unstick()
	if p.pendingTeleport != 0 {
		t.Fatalf("lifted over a wall: y=%v", p.loc.Y)
	}
}

// The client breaks the block, falls, and only then the server puts another
// one in its place.
func TestUnstickFromReplacedBlock(t *testing.T) {
	blocks := world.New()
	under := protocol.BlockPos{Y: 63}
	blocks.SetBlock(under, mcdata.State("stone"))
	s := &Server{}
	w := &World{s: s, Blocks: blocks, players: map[int32]*Player{}}
	p := &Player{s: s, sess: &barLink{}}
	p.Entity = &Entity{world: w, player: p}
	p.loc.Vec3 = protocol.Vec3{X: 0.5, Y: 64, Z: 0.5}

	p.noteDig(&protocol.PlayerDig{Status: protocol.DigStart, Pos: under})
	blocks.SetBlock(under, 0)
	p.loc.Y = 63.2
	p.noteDig(&protocol.PlayerDig{Status: protocol.DigFinish, Pos: under})
	p.unstick()
	if p.pendingTeleport != 0 {
		t.Fatal("lifted out of an open hole")
	}
	blocks.SetBlock(under, mcdata.State("dirt"))
	p.unstick()
	if p.loc.Y != 64 || p.pendingTeleport == 0 {
		t.Fatalf("still stuck: y=%v", p.loc.Y)
	}
}
