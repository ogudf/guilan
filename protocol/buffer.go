// Package protocol holds the version independent wire primitives, the semantic
// packets exchanged between network and game, and the Codec interface.
package protocol

import (
	"encoding/binary"
	"errors"
	"math"
	"unicode/utf8"
)

// ErrShort is reported when a packet ends before a field does.
var ErrShort = errors.New("protocol: packet too short")

// ErrBad is reported for malformed field values.
var ErrBad = errors.New("protocol: malformed packet")

// Writer appends big-endian Minecraft wire types to B.
type Writer struct{ B []byte }

func (w *Writer) Byte(v byte)     { w.B = append(w.B, v) }
func (w *Writer) I8(v int8)       { w.B = append(w.B, byte(v)) }
func (w *Writer) Bytes(v []byte)  { w.B = append(w.B, v...) }
func (w *Writer) U16(v uint16)    { w.B = binary.BigEndian.AppendUint16(w.B, v) }
func (w *Writer) I16(v int16)     { w.U16(uint16(v)) }
func (w *Writer) I32(v int32)     { w.B = binary.BigEndian.AppendUint32(w.B, uint32(v)) }
func (w *Writer) I64(v int64)     { w.B = binary.BigEndian.AppendUint64(w.B, uint64(v)) }
func (w *Writer) F32(v float32)   { w.I32(int32(math.Float32bits(v))) }
func (w *Writer) F64(v float64)   { w.I64(int64(math.Float64bits(v))) }
func (w *Writer) VarInt(v int32)  { w.B = AppendVarInt(w.B, v) }
func (w *Writer) VarLong(v int64) { w.B = binary.AppendUvarint(w.B, uint64(v)) }
func (w *Writer) String(s string) { w.VarInt(int32(len(s))); w.B = append(w.B, s...) }
func (w *Writer) UUID(u UUID)     { w.B = append(w.B, u[:]...) }

// Angle writes a 1/256 turn byte.
func (w *Writer) Angle(deg float32) {
	w.Byte(byte(int32(math.Floor(float64(deg) * 256 / 360))))
}

func (w *Writer) Bool(v bool) {
	if v {
		w.Byte(1)
	} else {
		w.Byte(0)
	}
}

// Position writes a packed block position (1.14+ layout).
func (w *Writer) Position(p BlockPos) {
	w.I64(int64(p.X&0x3ffffff)<<38 | int64(p.Z&0x3ffffff)<<12 | int64(p.Y&0xfff))
}

// AppendVarInt appends v in VarInt encoding.
func AppendVarInt(b []byte, v int32) []byte {
	return binary.AppendUvarint(b, uint64(uint32(v)))
}

// Reader consumes wire types. The first error sticks and is kept in Err.
type Reader struct {
	B   []byte
	Err error
}

func (r *Reader) take(n int) []byte {
	if r.Err != nil || n < 0 || n > len(r.B) {
		if r.Err == nil {
			r.Err = ErrShort
		}
		return nil
	}
	v := r.B[:n]
	r.B = r.B[n:]
	return v
}

func (r *Reader) Byte() byte {
	if b := r.take(1); b != nil {
		return b[0]
	}
	return 0
}
func (r *Reader) I8() int8   { return int8(r.Byte()) }
func (r *Reader) Bool() bool { return r.Byte() != 0 }
func (r *Reader) U16() uint16 {
	if b := r.take(2); b != nil {
		return binary.BigEndian.Uint16(b)
	}
	return 0
}
func (r *Reader) I16() int16 { return int16(r.U16()) }
func (r *Reader) I32() int32 {
	if b := r.take(4); b != nil {
		return int32(binary.BigEndian.Uint32(b))
	}
	return 0
}
func (r *Reader) I64() int64 {
	if b := r.take(8); b != nil {
		return int64(binary.BigEndian.Uint64(b))
	}
	return 0
}
func (r *Reader) F32() float32 { return math.Float32frombits(uint32(r.I32())) }
func (r *Reader) F64() float64 { return math.Float64frombits(uint64(r.I64())) }

func (r *Reader) VarInt() int32 {
	var v uint32
	for i := 0; i < 5; i++ {
		b := r.Byte()
		v |= uint32(b&0x7f) << (7 * i)
		if b&0x80 == 0 {
			return int32(v)
		}
	}
	r.fail()
	return 0
}

func (r *Reader) VarLong() int64 {
	if r.Err != nil {
		return 0
	}
	v, n := binary.Uvarint(r.B)
	if n <= 0 {
		r.fail()
		return 0
	}
	r.B = r.B[n:]
	return int64(v)
}

func (r *Reader) fail() {
	if r.Err == nil {
		r.Err = ErrBad
	}
}

// Bytes returns the next n bytes (aliasing the input).
func (r *Reader) Bytes(n int) []byte { return r.take(n) }

// Rest returns all remaining bytes.
func (r *Reader) Rest() []byte { return r.take(len(r.B)) }

// ByteArray reads a VarInt prefixed byte array.
func (r *Reader) ByteArray(max int) []byte {
	n := int(r.VarInt())
	if n > max {
		r.fail()
		return nil
	}
	return r.take(n)
}

// String reads a string of at most max characters.
func (r *Reader) String(max int) string {
	b := r.ByteArray(max * 4)
	if !utf8.Valid(b) || utf8.RuneCount(b) > max {
		r.fail()
		return ""
	}
	return string(b)
}

// Count reads a VarInt element count bounded by max.
func (r *Reader) Count(max int) int {
	n := int(r.VarInt())
	if n < 0 || n > max || r.Err != nil {
		r.fail()
		return 0
	}
	return n
}

func (r *Reader) UUID() (u UUID) {
	copy(u[:], r.take(16))
	return
}

// Position reads a packed block position.
func (r *Reader) Position() BlockPos {
	v := r.I64()
	return BlockPos{X: int32(v >> 38), Y: int32(v << 52 >> 52), Z: int32(v << 26 >> 38)}
}
