package v757

import (
	"testing"

	p "github.com/ogudf/guilan/protocol"
)

// The block entities of a chunk are typed by the 1.18 registry.
func TestBlockEntities(t *testing.T) {
	out, err := codec(757).Encode(p.StatePlay, testChunk())
	if err != nil || len(out) != 1 {
		t.Fatal(out, err)
	}
	r := &p.Reader{B: out[0]}
	r.VarInt()
	r.I32()
	r.I32()
	r.NBT()
	r.Bytes(int(r.VarInt()))
	if n := r.VarInt(); n != 2 {
		t.Fatal("entities", n)
	}
	for _, want := range []int32{1, 23} {
		r.Byte()
		r.I16()
		if got := r.VarInt(); got != want {
			t.Error("type", got, want)
		}
		r.NBT()
	}
}
