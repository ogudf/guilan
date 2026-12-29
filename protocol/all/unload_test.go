package all_test

import (
	"testing"

	p "github.com/ogudf/guilan/protocol"
	_ "github.com/ogudf/guilan/protocol/all"
)

// The client reads the unloaded chunk as one long from 1.20.2 (764) on, so Z
// is on the wire before X; swapping them unloads the mirrored chunk.
func TestUnloadChunkOrder(t *testing.T) {
	tested := 0
	for v := int32(107); v <= 800; v++ {
		codec, ok := p.NewCodec(v)
		if !ok {
			continue
		}
		out, err := codec.Encode(p.StatePlay, &p.UnloadChunk{X: 3, Z: -7})
		if err != nil || len(out) != 1 {
			t.Fatal(v, err, len(out))
		}
		r := &p.Reader{B: out[0][len(out[0])-8:]}
		x, z := r.I32(), r.I32()
		if v >= 764 {
			x, z = z, x
		}
		if x != 3 || z != -7 {
			t.Error(v, "unloads", x, z)
		}
		tested++
	}
	if tested == 0 {
		t.Fatal("no protocol versions")
	}
}
