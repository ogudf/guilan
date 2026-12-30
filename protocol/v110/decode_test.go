package v110

import (
	"testing"

	p "github.com/ogudf/guilan/protocol"
)

func TestDecode(t *testing.T) {
	c := codec(107)
	w := &p.Writer{}
	w.VarInt(c.rel.IDs[p.StatePlay].Serverbound["block_place"])
	writePosition(w, p.BlockPos{X: -3, Y: 70, Z: -8})
	w.VarInt(1)
	w.VarInt(0)
	for range 3 {
		w.Byte(8)
	}
	pk, err := c.Decode(p.StatePlay, w.B)
	b, ok := pk.(*p.PlayerPlace)
	if err != nil || !ok || b.Pos != (p.BlockPos{X: -3, Y: 70, Z: -8}) || b.Face != p.FaceTop || b.Cursor.X != .5 {
		t.Fatal(err, pk)
	}
}
