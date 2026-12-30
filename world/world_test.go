package world

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

func TestBlocksAndChanges(t *testing.T) {
	w := New()
	w.Track()
	p := protocol.BlockPos{X: -1, Y: 3, Z: -1}
	if w.SetBlock(p, 0) || w.SetBlock(protocol.BlockPos{Y: -1}, 1) || w.SetBlock(protocol.BlockPos{Y: Height}, 1) ||
		w.SetBlock(p, uint16(mcdata.States())) || w.TakeChanges() != nil {
		t.Fatal("refused writes changed something")
	}
	if !w.SetBlock(p, 1) || w.SetBlock(p, 1) || w.Block(p) != 1 || Of(p) != (ChunkPos{-1, -1}) {
		t.Fatal("set")
	}
	if c := w.TakeChanges(); len(c) != 1 || c[0] != p || w.TakeChanges() != nil {
		t.Fatal(c)
	}
	if d := w.Snapshot(Of(p)); d.Sections[0] == nil || d.Sections[0].NonAir != 1 {
		t.Fatal("snapshot")
	}
	n := w.Clone()
	n.SetBlock(p, 2)
	if w.Block(p) != 1 || n.Block(p) != 2 {
		t.Fatal("clone shares writes")
	}
	w.SetBlock(p, 0)
	if w.Snapshot(Of(p)).Sections[0] != nil {
		t.Fatal("empty section sent")
	}
	w.Fill(protocol.BlockPos{X: 1, Y: 1, Z: 1}, protocol.BlockPos{}, 1)
	if len(w.TakeChanges()) != 9 { // eight filled and the one removed
		t.Fatal("fill")
	}
}

func TestFlat(t *testing.T) {
	w := NewFlat(4, 64)
	if w.Block(protocol.BlockPos{Y: 64}) == 0 || w.Block(protocol.BlockPos{Y: 65}) != 0 || w.Spawn.Y != 65 {
		t.Fatal("floor", w.Spawn)
	}
}

func TestCollisionAndRay(t *testing.T) {
	w := New()
	w.SetBlock(protocol.BlockPos{}, mcdata.State("stone"))
	w.SetBlock(protocol.BlockPos{X: 5}, mcdata.State("oak_fence"))
	if !w.Collides(Box(protocol.Vec3{X: .5, Y: .5, Z: .5}, .6, 1.8)) || w.Collides(Box(protocol.Vec3{X: .5, Y: 1, Z: .5}, .6, 1.8)) {
		t.Fatal("standing on a block is not inside it")
	}
	if !w.Collides(Box(protocol.Vec3{X: 5.5, Y: 1.2, Z: .5}, .6, 1)) {
		t.Fatal("fences are 1.5 tall")
	}
	if !w.Collides(AABB{Max: protocol.Vec3{X: 1000, Y: 1000, Z: 1000}}) {
		t.Fatal("absurd boxes are refused")
	}
	hit, ok := w.Raycast(protocol.Vec3{X: .5, Y: 3, Z: .5}, protocol.Vec3{Y: -2}, 10)
	if !ok || hit.Face != protocol.FaceTop || hit.Distance != 2 || hit.Pos != (protocol.BlockPos{}) {
		t.Fatalf("%+v %v", hit, ok)
	}
	if _, ok := w.Raycast(protocol.Vec3{X: .5, Y: 3, Z: .5}, protocol.Vec3{Y: -1}, 1); ok {
		t.Fatal("beyond reach")
	}
	a := Box(protocol.Vec3{}, 1, 1)
	if _, ok := a.Ray(protocol.Vec3{X: 2}, protocol.Vec3{Y: 1}); ok {
		t.Fatal("parallel ray outside")
	}
	if a.Intersects(Box(protocol.Vec3{X: 1}, 1, 1)) {
		t.Fatal("touching faces do not intersect")
	}
}
