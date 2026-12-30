package server

import (
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/world"
)

const (
	relightEvery = 4   // ticks between light updates of changed chunks
	lightPacket  = 477 // 1.14, the first protocol with Update Light
)

// chunk is a column as players get it.
func (w *World) chunk(p world.ChunkPos) *protocol.ChunkData {
	d := w.Blocks.Snapshot(p)
	if !w.Rules.FullBright {
		d.Light = w.Blocks.Light(p)
	}
	return d
}

// flushLight brings the light of the chunks players have up to date.
func (w *World) flushLight() {
	if w.Rules.FullBright != w.fullBright {
		w.fullBright = w.Rules.FullBright
		w.resendLight()
		return
	}
	if w.Age()%relightEvery != 0 {
		return
	}
	for k, old := range w.Blocks.TakeStaleLight() {
		var u *protocol.UpdateLight
		for _, p := range w.players {
			if !p.hasChunk(k) || w.Rules.FullBright {
				continue
			}
			if u == nil {
				u = &protocol.UpdateLight{X: k.X, Z: k.Z, Light: w.Blocks.Light(k)}
				if u.Lighting().Equal((&protocol.UpdateLight{Light: old}).Lighting()) {
					break
				}
			}
			p.Send(u)
		}
	}
}

// resendLight follows a change of Rules.FullBright.
func (w *World) resendLight() {
	w.Blocks.TakeStaleLight()
	for _, p := range w.players {
		for k := range p.chunks {
			if p.virtual {
				break
			}
			if p.Protocol() < lightPacket {
				// The light is in the chunk: it goes again.
				p.Send(w.chunk(k))
				p.sendFakes(&k)
				continue
			}
			u := &protocol.UpdateLight{X: k.X, Z: k.Z}
			if !w.Rules.FullBright {
				u.Light = w.Blocks.Light(k)
			}
			p.Send(u)
		}
	}
}
