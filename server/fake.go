package server

import (
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/world"
)

// SetFakeBlock shows this player a block that the world does not have. It is
// sent again when the chunk is, and lasts until ClearFakeBlock or the player
// leaves the world. Movement is still checked against the real world.
func (p *Player) SetFakeBlock(at protocol.BlockPos, state uint16) {
	if p.fakes == nil {
		p.fakes = map[protocol.BlockPos]uint16{}
	}
	p.fakes[at] = state
	p.Send(&protocol.BlockChange{Pos: at, State: state})
}

// ClearFakeBlock shows the real block again.
func (p *Player) ClearFakeBlock(at protocol.BlockPos) {
	if _, ok := p.fakes[at]; !ok {
		return
	}
	delete(p.fakes, at)
	p.Send(&protocol.BlockChange{Pos: at, State: p.Entity.world.Block(at)})
}

// sendFakes repeats the fake blocks of one chunk, or of all loaded ones.
func (p *Player) sendFakes(only *world.ChunkPos) {
	for at, state := range p.fakes {
		if c := world.Of(at); p.hasChunk(c) && (only == nil || c == *only) {
			p.Send(&protocol.BlockChange{Pos: at, State: state})
		}
	}
}
