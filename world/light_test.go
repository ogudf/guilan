package world

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

func level(l *protocol.ChunkLight, block bool, x, y, z int) int {
	a := l.Sky[y>>4+1]
	if block {
		a = l.Block[y>>4+1]
	}
	if a == nil {
		return 0
	}
	i := (y&15)<<8 | z<<4 | x
	return int(a[i/2] >> (i % 2 * 4) & 15)
}

func TestLight(t *testing.T) {
	w := New()
	if w.Light(ChunkPos{}) != nil {
		t.Fatal("void has light of its own")
	}
	// A stone roof over the chunk and its neighbours, a torch below it.
	w.Fill(protocol.BlockPos{X: -16, Y: 70, Z: -16}, protocol.BlockPos{X: 31, Y: 70, Z: 31}, mcdata.State("stone"))
	l := w.Light(ChunkPos{})
	if got := [3]int{level(l, false, 8, 71, 8), level(l, false, 8, 69, 8), level(l, true, 8, 69, 8)}; got != [3]int{15, 0, 0} {
		t.Fatalf("roof: %v", got)
	}
	w.SetBlock(protocol.BlockPos{X: -1, Y: 60, Z: 8}, mcdata.State("torch"))
	l = w.Light(ChunkPos{})
	if got := [2]int{level(l, true, 0, 60, 8), level(l, true, 3, 62, 8)}; got != [2]int{13, 8} {
		t.Fatalf("torch from the next chunk: %v", got)
	}
	// Light enters through a hole and fades to the sides.
	w.SetBlock(protocol.BlockPos{X: 8, Y: 70, Z: 8}, 0)
	l = w.Light(ChunkPos{})
	if got := [2]int{level(l, false, 8, 10, 8), level(l, false, 11, 69, 8)}; got != [2]int{15, 12} {
		t.Fatalf("hole: %v", got)
	}
}

func TestLightSlabsAndRelight(t *testing.T) {
	for _, c := range []struct {
		block         string
		inside, under int
	}{{"stone_slab", 15, 0}, {"stone", 0, 0}, {"glass", 15, 15}} {
		w := New()
		w.Track()
		w.Fill(protocol.BlockPos{X: -16, Y: 70, Z: -16}, protocol.BlockPos{X: 31, Y: 70, Z: 31}, mcdata.State(c.block))
		l := w.Light(ChunkPos{})
		if got := [2]int{level(l, false, 8, 70, 8), level(l, false, 8, 69, 8)}; got != [2]int{c.inside, c.under} {
			t.Fatalf("%s: %v", c.block, got)
		}
		w.SetBlock(protocol.BlockPos{X: 8, Y: 60, Z: 8}, mcdata.State("torch"))
		if stale := w.TakeStaleLight(); stale[ChunkPos{}] != l || l.Equal(w.Light(ChunkPos{})) {
			t.Fatalf("%s: not stale", c.block)
		}
	}
}

func BenchmarkLight(b *testing.B) {
	w := NewFlat(32, 64)
	for b.Loop() {
		w.computeLight(ChunkPos{})
	}
}
