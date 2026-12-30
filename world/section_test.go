package world

import (
	"testing"

	"github.com/ogudf/guilan/protocol"
)

func TestSections(t *testing.T) {
	w := New()
	at := protocol.BlockPos{X: 17, Y: 20, Z: -1}
	w.SetBlock(at, 1)
	s := w.Section(1, 1, -1)
	if s == nil || !s.Shared || w.Section(1, 2, -1) != nil || w.Section(1, -1, -1) != nil || w.Section(9, 0, 9) != nil {
		t.Fatal("views")
	}
	w.SetBlock(at, 2)
	if s.Blocks == w.Section(1, 1, -1).Blocks {
		t.Fatal("write went into the shared view")
	}
	if got := w.Sections(); len(got) != 1 || got[0] != (protocol.BlockPos{X: 1, Y: 1, Z: -1}) {
		t.Fatal(got)
	}
	w.PutSection(5, 16, 5, s)
	w.PutSection(5, 0, 5, nil)
	if len(w.chunks) != 1 {
		t.Fatal("empty chunk created")
	}
	w.PutSection(5, 0, 5, s)
	w.PutSection(1, 1, -1, nil)
	if w.Block(at) != 0 || w.Block(protocol.BlockPos{X: 81, Y: 4, Z: 95}) != 1 {
		t.Fatal("replaced sections")
	}
}
