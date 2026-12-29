package protocol

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"slices"
	"unicode/utf16"
	"unicode/utf8"
)

// NBT values are represented by Go types: int8, int16, int32, int64, float32,
// float64, []byte, string, []any (list, homogeneous), Compound, []int32, []int64.

// Compound is an NBT compound tag.
type Compound = map[string]any

func nbtType(v any) byte {
	switch v.(type) {
	case int8:
		return 1
	case int16:
		return 2
	case int32:
		return 3
	case int64:
		return 4
	case float32:
		return 5
	case float64:
		return 6
	case []byte:
		return 7
	case string:
		return 8
	case []any:
		return 9
	case Compound:
		return 10
	case []int32:
		return 11
	case []int64:
		return 12
	}
	panic(fmt.Sprintf("nbt: unsupported type %T", v))
}

// NBT strings are Java's "modified UTF-8": NUL takes two bytes and a character
// beyond U+FFFF (emoji) is two surrogates of three bytes each. Plain UTF-8 there
// makes the client fail to decode the packet.
func (w *Writer) nbtString(s string) {
	at := len(w.B)
	w.U16(0)
	for _, r := range s {
		// The length is 16 bits: a longer string is cut between characters.
		if len(w.B)-at-2 > math.MaxUint16-6 {
			break
		}
		switch {
		case r == 0:
			w.B = append(w.B, 0xc0, 0x80)
		case r > 0xffff:
			hi, lo := utf16.EncodeRune(r)
			for _, u := range [2]rune{hi, lo} {
				w.B = append(w.B, 0xe0|byte(u>>12), 0x80|byte(u>>6)&0x3f, 0x80|byte(u)&0x3f)
			}
		default:
			w.B = utf8.AppendRune(w.B, r)
		}
	}
	binary.BigEndian.PutUint16(w.B[at:], uint16(len(w.B)-at-2))
}

// NBT writes a named (empty name) root compound, as used up to 1.20.1.
// A nil compound is written as TAG_End ("no NBT").
func (w *Writer) NBT(c Compound) {
	if c == nil {
		w.Byte(0)
		return
	}
	w.Byte(10)
	w.nbtString("")
	w.nbtPayload(c)
}

// NetworkNBT writes a nameless root tag (1.20.2+).
func (w *Writer) NetworkNBT(v any) {
	w.Byte(nbtType(v))
	w.nbtPayload(v)
}

func (w *Writer) nbtPayload(v any) {
	switch x := v.(type) {
	case int8:
		w.I8(x)
	case int16:
		w.I16(x)
	case int32:
		w.I32(x)
	case int64:
		w.I64(x)
	case float32:
		w.F32(x)
	case float64:
		w.F64(x)
	case []byte:
		w.I32(int32(len(x)))
		w.Bytes(x)
	case string:
		w.nbtString(x)
	case []any:
		t := byte(0)
		if len(x) > 0 {
			t = nbtType(x[0])
		}
		w.Byte(t)
		w.I32(int32(len(x)))
		for _, e := range x {
			w.nbtPayload(e)
		}
	case Compound:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		for _, k := range keys {
			w.Byte(nbtType(x[k]))
			w.nbtString(k)
			w.nbtPayload(x[k])
		}
		w.Byte(0)
	case []int32:
		w.I32(int32(len(x)))
		for _, e := range x {
			w.I32(e)
		}
	case []int64:
		w.I32(int32(len(x)))
		for _, e := range x {
			w.I64(e)
		}
	default:
		nbtType(v)
	}
}

// NBT reads a named root compound; TAG_End yields nil.
func (r *Reader) NBT() Compound {
	t := r.Byte()
	if t == 0 {
		return nil
	}
	if t != 10 {
		r.fail()
		return nil
	}
	r.nbtString()
	budget := 1 << 16
	c, _ := r.nbtPayload(10, 0, &budget).(Compound)
	return c
}

func (r *Reader) nbtString() string {
	b := r.take(int(r.U16()))
	// Only NUL (c0) and surrogates (ed) differ from UTF-8.
	if bytes.IndexByte(b, 0xc0) < 0 && bytes.IndexByte(b, 0xed) < 0 {
		return string(b)
	}
	var units []uint16
	for i := 0; i < len(b); {
		switch c := b[i]; {
		case c&0xe0 == 0xc0 && i+1 < len(b):
			units = append(units, uint16(c&0x1f)<<6|uint16(b[i+1]&0x3f))
			i += 2
		case c&0xf0 == 0xe0 && i+2 < len(b):
			units = append(units, uint16(c&0x0f)<<12|uint16(b[i+1]&0x3f)<<6|uint16(b[i+2]&0x3f))
			i += 3
		default:
			units = append(units, uint16(c))
			i++
		}
	}
	return string(utf16.Decode(units))
}

func (r *Reader) nbtLen(size int) int {
	n := int(r.I32())
	if n < 0 || n > len(r.B)/size {
		r.fail()
		return 0
	}
	return n
}

// nbtPayload bounds depth and element count: the input is untrusted.
func (r *Reader) nbtPayload(t byte, depth int, budget *int) any {
	*budget--
	if depth > 32 || *budget < 0 || r.Err != nil {
		r.fail()
		return nil
	}
	switch t {
	case 1:
		return r.I8()
	case 2:
		return r.I16()
	case 3:
		return r.I32()
	case 4:
		return r.I64()
	case 5:
		return r.F32()
	case 6:
		return r.F64()
	case 7:
		return slices.Clone(r.take(r.nbtLen(1)))
	case 8:
		return r.nbtString()
	case 9:
		et := r.Byte()
		n := r.nbtLen(1)
		var l []any
		for i := 0; i < n && r.Err == nil; i++ {
			l = append(l, r.nbtPayload(et, depth+1, budget))
		}
		return l
	case 10:
		c := Compound{}
		for r.Err == nil {
			et := r.Byte()
			if et == 0 {
				break
			}
			k := r.nbtString()
			c[k] = r.nbtPayload(et, depth+1, budget)
		}
		return c
	case 11:
		l := make([]int32, r.nbtLen(4))
		for i := range l {
			l[i] = r.I32()
		}
		return l
	case 12:
		l := make([]int64, r.nbtLen(8))
		for i := range l {
			l[i] = r.I64()
		}
		return l
	}
	r.fail()
	return nil
}
