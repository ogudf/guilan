package v4

import (
	"bytes"
	"compress/gzip"
	"io"

	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
)

// maxInflatedTag bounds the item tag a client may send.
const maxInflatedTag = 1 << 17

// writeTag writes NBT as these releases do: a short length, -1 for none, and
// the tag gzipped. plain is an NBT as the later releases write it.
func writeTag(w *p.Writer, plain []byte) {
	if len(plain) == 1 { // the end tag: none
		w.I16(-1)
		return
	}
	var b bytes.Buffer
	z := gzip.NewWriter(&b)
	z.Write(plain)
	z.Close()
	if b.Len() > 0x7fff { // it would not fit: better an item without its tag
		w.I16(-1)
		return
	}
	w.I16(int16(b.Len()))
	w.Bytes(b.Bytes())
}

// readTag is the plain NBT of a compressed one.
func readTag(r *p.Reader) []byte {
	n := r.I16()
	if n < 0 {
		return []byte{0}
	}
	data := r.Bytes(int(n))
	if r.Err != nil {
		return nil
	}
	z, err := gzip.NewReader(bytes.NewReader(data))
	var plain []byte
	if err == nil {
		plain, err = io.ReadAll(io.LimitReader(z, maxInflatedTag+1))
	}
	if err != nil || len(plain) == 0 || len(plain) > maxInflatedTag {
		r.Err = p.ErrBad
		return nil
	}
	return plain
}

// slotHead is the size of a slot before its tag: item, count and damage.
const slotHead = 5

func formats(d *v110.Dialect) {
	write, read := d.WriteSlot, d.ReadSlot
	d.WriteSlot = func(c *v110.Codec, w *p.Writer, s p.ItemStack) {
		var plain p.Writer
		write(c, &plain, s)
		if len(plain.B) < slotHead { // empty
			w.Bytes(plain.B)
			return
		}
		w.Bytes(plain.B[:slotHead])
		writeTag(w, plain.B[slotHead:])
	}
	d.ReadSlot = func(c *v110.Codec, r *p.Reader) p.ItemStack {
		if len(r.B) < 2 || int16(r.B[0])<<8|int16(r.B[1]) < 0 {
			return read(c, r)
		}
		head := append([]byte(nil), r.Bytes(slotHead)...)
		tag := readTag(r)
		if r.Err != nil {
			return p.ItemStack{}
		}
		plain := &p.Reader{B: append(head, tag...)}
		s := read(c, plain)
		if plain.Err != nil {
			r.Err = plain.Err
		}
		return s
	}
}
