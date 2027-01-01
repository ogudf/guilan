package a19

import (
	"time"

	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
)

// The client has no Update View Position: when a chunk arrives it centers its
// storage on where the player is then, and drops what is out of view. The engine
// sends the chunks of a new place before the position that takes the player
// there, so from the first of them on everything waits for that position.

// near is how many chunks the center may move without a position packet: the
// client keeps three more than the view distance.
const near = 2

// patience is how long to wait for it. The engine sends it along with the
// chunks of a teleport, but not at all to who got there by moving.
var patience = time.Second

type view struct {
	known, moving bool
	x, z          int32
	held          [][]byte
	since         time.Time // of the first one held
}

type viewKey struct{}

// follow is Dialect.After. Only the goroutine that encodes uses the view.
func follow(next func(*v110.Codec, p.Packet, [][]byte) [][]byte,
) func(*v110.Codec, p.Packet, [][]byte) [][]byte {
	return func(c *v110.Codec, pk p.Packet, out [][]byte) [][]byte {
		if next != nil {
			out = next(c, pk, out)
		}
		s := c.Local(viewKey{}, func() any { return new(view) }).(*view)
		if len(s.held) > 0 && time.Since(s.since) > patience {
			out = append(s.held, out...)
			s.moving, s.held = false, nil
		}
		switch v := pk.(type) {
		case *p.JoinGame, *p.Respawn: // the player is back at the origin
			*s = view{}
		case *p.UpdateViewPosition:
			if !s.known || max(v.X-s.x, s.x-v.X, v.Z-s.z, s.z-v.Z) > near {
				s.moving = true
			}
			s.known, s.x, s.z = true, v.X, v.Z
		case *p.PlayerPosition:
			out = append(out, s.held...)
			s.moving, s.held = false, nil
			return out
		case *p.Disconnect, *p.KeepAlive:
			return out
		case *p.ChunkData:
			if s.moving {
				if len(s.held) == 0 {
					s.since = time.Now()
				}
				s.held = append(s.held, out...)
				return nil
			}
		}
		if len(s.held) > 0 {
			s.held = append(s.held, out...)
			return nil
		}
		return out
	}
}
