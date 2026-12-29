package server

import (
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/world"
)

// SendChanges tells the players who have the chunk about blocks of one section
// that were replaced without SetBlock (see world.World.PutSection), and reports
// whether anyone was told.
func (w *World) SendChanges(chunk world.ChunkPos, changes []protocol.BlockChange) (sent bool) {
	if len(changes) == 0 || w.Manual {
		return false
	}
	var pk protocol.Packet = &protocol.MultiBlockChange{Changes: changes}
	if len(changes) == 1 {
		pk = &changes[0]
	}
	for _, p := range w.players {
		if p.hasChunk(chunk) {
			p.Send(pk)
			sent = true
		}
	}
	return sent
}
