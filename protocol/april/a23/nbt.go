package a23

import (
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
)

const play = p.StatePlay

// slots drops the root name of the NBT of item stacks, and gives it back to
// what is read, which the parent does in the named form.
func slots(d *v110.Dialect) {
	write, read := d.WriteSlot, d.ReadSlot
	d.WriteSlot = func(c *v110.Codec, w *p.Writer, s p.ItemStack) {
		var tmp p.Writer
		write(c, &tmp, s)
		r := p.Reader{B: tmp.B}
		if r.Bool() {
			r.VarInt()
			r.I8()
			if at := len(tmp.B) - len(r.B); len(r.B) >= 3 && tmp.B[at] == 10 {
				tmp.B = append(tmp.B[:at+1], tmp.B[at+3:]...)
			}
		}
		w.Bytes(tmp.B)
	}
	d.ReadSlot = func(c *v110.Codec, r *p.Reader) p.ItemStack {
		if !r.Bool() {
			return p.ItemStack{}
		}
		id, count := r.VarInt(), r.I8()
		var named p.Writer
		named.Bool(true)
		named.VarInt(id)
		named.I8(count)
		switch r.Byte() {
		case 0:
			named.Byte(0)
		case 10:
			full := append([]byte{10, 0, 0}, r.B...)
			tag := p.Reader{B: full}
			tag.NBT()
			if tag.Err != nil {
				r.Err = tag.Err
				return p.ItemStack{}
			}
			n := len(full) - len(tag.B)
			named.Bytes(full[:n])
			r.B = r.B[n-3:]
		default:
			if r.Err == nil {
				r.Err = p.ErrBad
			}
		}
		if r.Err != nil {
			return p.ItemStack{}
		}
		return read(c, &p.Reader{B: named.B})
	}
}

// nbtPackets fixes the other packets with NBT: the registry codec of Join Game
// is already stored nameless, and chunks are told by v757.Chunks.
func nbtPackets(d *v110.Dialect) {
	// The block entity data that follows a block change.
	change := v110.EncoderOf[p.BlockChange](d, play)
	block := func(c *v110.Codec, v *p.BlockChange) ([][]byte, error) {
		out, err := change(c, v)
		if len(out) < 2 {
			return out, err
		}
		b := out[1]
		r := p.Reader{B: b}
		r.VarInt()
		r.I64()
		r.VarInt()
		if at := len(b) - len(r.B); r.Err == nil && len(r.B) >= 3 && b[at] == 10 {
			out[1] = append(b[:at+1], b[at+3:]...)
		}
		return out, err
	}
	v110.On(d, play, block)
	v110.On(d, play, func(c *v110.Codec, v *p.DigAck) ([][]byte, error) {
		if v.Success {
			return nil, nil
		}
		return block(c, &p.BlockChange{Pos: v.Pos, State: v.State})
	})
}
