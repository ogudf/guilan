package v110

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
)

// Before 1.9.3 block entities follow the chunk in packets of their own.
func TestChunkBlockEntities(t *testing.T) {
	section := &p.ChunkSection{NonAir: 1}
	section.Blocks[0] = mcdata.State("player_head")
	chunk := &p.ChunkData{Sections: [16]*p.ChunkSection{section}}
	for n, want := range map[int32]int{107: 2, 108: 2, 109: 2, 110: 1} {
		out, err := codec(n).Encode(p.StatePlay, chunk)
		if err != nil || len(out) != want {
			t.Error(n, len(out), err)
		}
	}
}
