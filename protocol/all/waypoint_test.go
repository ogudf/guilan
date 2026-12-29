package all_test

import (
	"testing"

	p "github.com/ogudf/guilan/protocol"
	_ "github.com/ogudf/guilan/protocol/all"
)

// The locator bar exists from 1.21.6 (771) on.
func TestWaypointEveryVersion(t *testing.T) {
	for _, v := range p.Versions() {
		codec, _ := p.NewCodec(v)
		out, err := codec.Encode(p.StatePlay, &p.Waypoint{Action: p.WaypointUpdate, UUID: p.UUID{1}, Pos: p.BlockPos{X: -3, Y: 70, Z: 5}})
		if v < 771 {
			if err == nil {
				t.Fatal(v, "should not encode")
			}
			continue
		}
		if err != nil || len(out) != 1 {
			t.Fatal(v, len(out), err)
		}
		r := &p.Reader{B: out[0]}
		r.VarInt() // packet
		op, byID, id := r.VarInt(), r.Bool(), r.UUID()
		style, color, kind := r.String(64), r.Bool(), r.VarInt()
		x, y, z := r.VarInt(), r.VarInt(), r.VarInt()
		if op != 2 || !byID || id != (p.UUID{1}) || style != "minecraft:default" || color || kind != 1 || x != -3 || y != 70 || z != 5 || r.Err != nil {
			t.Fatal(v, op, byID, id, style, color, kind, x, y, z, r.Err)
		}
	}
}
