package v759

import (
	"sync/atomic"
	"time"

	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
)

// prediction is the block prediction of a connection: the client keeps its
// guess until the server acknowledges the sequence number. pending is
// sequence+1, 0 for none; since is when it arrived (unix nanoseconds).
type prediction struct{ pending, since atomic.Int64 }

type predictionKey struct{}

func predictionOf(c *v110.Codec) *prediction {
	return c.Local(predictionKey{}, func() any { return &prediction{} }).(*prediction)
}

func sequence(c *v110.Codec, seq int32) {
	a := predictionOf(c)
	if a.pending.Swap(int64(seq)+1) == 0 {
		a.since.Store(time.Now().UnixNano())
	}
}

// ackDelay is how long an action may go without a block update before it is
// acknowledged with the next packet.
const ackDelay = 100 * time.Millisecond

// acknowledge appends the pending acknowledgement after a block update, or
// after any packet once it is overdue.
func acknowledge(d *v110.Dialect) {
	after := d.After
	d.After = func(c *v110.Codec, pk p.Packet, out [][]byte) [][]byte {
		if after != nil {
			out = after(c, pk, out)
		}
		a := predictionOf(c)
		seq := a.pending.Load()
		if seq == 0 {
			return out
		}
		switch pk.(type) {
		case *p.BlockChange, *p.MultiBlockChange, *p.DigAck:
		default:
			if time.Since(time.Unix(0, a.since.Load())) < ackDelay {
				return out
			}
		}
		if !a.pending.CompareAndSwap(seq, 0) {
			return out
		}
		w := c.Packet("acknowledge_player_digging")
		w.VarInt(int32(seq - 1))
		return append(out, w.B)
	}
}

// serverbound reads the chat of 1.19, which carries signatures and
// acknowledgements that are dropped, and the sequence numbers.
func serverbound(d *v110.Dialect) {
	for name, prefix := range map[string]string{"chat_message": "", "chat_command": "/"} {
		d.Read(play, name, func(_ *v110.Codec, r *p.Reader) p.Packet {
			text := r.String(256)
			r.Rest() // timestamp, salt, signatures, acknowledgements
			return &p.ChatMessage{Message: prefix + text}
		})
	}
	dig := d.Decoder(play, "block_dig")
	d.Read(play, "block_dig", func(c *v110.Codec, r *p.Reader) p.Packet {
		pk := dig(c, r)
		seq := r.VarInt()
		// Only digging is predicted; dropping and swapping are not.
		if v, ok := pk.(*p.PlayerDig); ok && v.Status <= p.DigFinish && r.Err == nil {
			sequence(c, seq)
		}
		return pk
	})
	for _, name := range []string{"block_place", "use_item"} {
		parent := d.Decoder(play, name)
		d.Read(play, name, func(c *v110.Codec, r *p.Reader) p.Packet {
			pk := parent(c, r)
			if seq := r.VarInt(); r.Err == nil {
				sequence(c, seq)
			}
			return pk
		})
	}
}
