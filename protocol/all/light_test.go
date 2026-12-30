package all_test

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/world"
)

func TestLightAndWeatherEveryVersion(t *testing.T) {
	w := world.NewFlat(20, 63)
	w.SetBlock(protocol.BlockPos{X: 1, Y: 64, Z: 1}, mcdata.State("torch"))
	// Lights an empty section above the floor.
	w.SetBlock(protocol.BlockPos{X: 1, Y: 79, Z: 1}, mcdata.State("glowstone"))
	lit := w.Snapshot(world.ChunkPos{})
	lit.Light = w.Light(world.ChunkPos{})
	packets := []protocol.Packet{lit, w.Snapshot(world.ChunkPos{}),
		&protocol.GameState{Reason: protocol.GameRainLevel, Value: 1}}
	for n := int32(107); n <= 779; n++ {
		codec, ok := protocol.NewCodec(n)
		if !ok {
			continue
		}
		// Update Light exists from 1.14 on.
		u, err := codec.Encode(protocol.StatePlay, &protocol.UpdateLight{Light: lit.Light})
		if err != nil || (len(u) == 1) != (n >= 477) {
			t.Fatalf("%d light: %d packets, %v", n, len(u), err)
		}
		for _, pk := range packets {
			out, err := codec.Encode(protocol.StatePlay, pk)
			if err != nil || len(out) == 0 {
				t.Fatalf("%d %T: %d packets, %v", n, pk, len(out), err)
			}
		}
	}
}
