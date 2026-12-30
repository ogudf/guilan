package protocol

import (
	"bytes"
	"errors"
	"testing"
)

func TestBufferRoundTrip(t *testing.T) {
	var w Writer
	id := OfflineUUID("a")
	w.I8(-3)
	w.Bool(true)
	w.I16(-2)
	w.I32(-70000)
	w.I64(-1 << 40)
	w.F32(1.5)
	w.F64(-2.25)
	w.VarInt(-1)
	w.VarLong(-1)
	w.String("olá")
	w.UUID(id)
	w.Position(BlockPos{-5, -64, 30_000_000})
	w.Angle(-90)
	w.Bytes([]byte{9, 8})
	r := Reader{B: w.B}
	if r.I8() != -3 || !r.Bool() || r.I16() != -2 || r.I32() != -70000 || r.I64() != -1<<40 ||
		r.F32() != 1.5 || r.F64() != -2.25 || r.VarInt() != -1 || r.VarLong() != -1 ||
		r.String(3) != "olá" || r.UUID() != id || r.Position() != (BlockPos{-5, -64, 30_000_000}) || r.Byte() != 192 {
		t.Fatal("values differ", r.Err)
	}
	if rest := r.Rest(); r.Err != nil || !bytes.Equal(rest, []byte{9, 8}) {
		t.Fatal(rest, r.Err)
	}
}

func TestReaderRejects(t *testing.T) {
	for name, c := range map[string]struct {
		in   []byte
		read func(*Reader)
		want error
	}{
		"short":          {[]byte{1}, func(r *Reader) { r.I32() }, ErrShort},
		"negative bytes": {[]byte{1}, func(r *Reader) { r.Bytes(-1) }, ErrShort},
		"long varint":    {[]byte{255, 255, 255, 255, 255, 1}, func(r *Reader) { r.VarInt() }, ErrBad},
		"cut varlong":    {[]byte{255}, func(r *Reader) { r.VarLong() }, ErrBad},
		"array over max": {[]byte{3, 1, 2, 3}, func(r *Reader) { r.ByteArray(2) }, ErrBad},
		"string runes":   {[]byte{2, 'a', 'b'}, func(r *Reader) { r.String(1) }, ErrBad},
		"invalid utf8":   {[]byte{1, 0xff}, func(r *Reader) { r.String(4) }, ErrBad},
		"count over max": {[]byte{5}, func(r *Reader) { r.Count(4) }, ErrBad},
		"negative count": {[]byte{255, 255, 255, 255, 15}, func(r *Reader) { r.Count(4) }, ErrBad},
	} {
		r := &Reader{B: c.in}
		c.read(r)
		if !errors.Is(r.Err, c.want) {
			t.Errorf("%s: %v, want %v", name, r.Err, c.want)
		}
		// The first error sticks.
		if r.Byte(); !errors.Is(r.Err, c.want) || r.VarLong() != 0 {
			t.Errorf("%s: error changed to %v", name, r.Err)
		}
	}
}
