package all_test

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

// Every block state and block item must encode for every version.
func TestEveryBlockEveryVersion(t *testing.T) {
	const perSection = 4096
	var chunks []*protocol.ChunkData
	for first := 0; first < mcdata.States(); {
		c := &protocol.ChunkData{}
		for i := range c.Sections {
			s := &protocol.ChunkSection{}
			for j := range perSection {
				if first < mcdata.States() {
					s.Blocks[j] = uint16(first)
					if first != 0 {
						s.NonAir++
					}
					first++
				}
			}
			c.Sections[i] = s
		}
		chunks = append(chunks, c)
	}
	cherry := mcdata.State("cherry_stairs")
	if mcdata.LegacyName(cherry) != "birch_stairs" || mcdata.Hardness(cherry) == 0 || mcdata.ItemID("cherry_planks") == 0 {
		t.Fatal("cherry: ", mcdata.LegacyName(cherry))
	}
	items := &protocol.WindowItems{WindowID: 1}
	for _, n := range []string{"cherry_planks", "copper_bulb", "crafter", "stone"} {
		items.Items = append(items.Items, protocol.Stack(mcdata.ItemID(n), 1))
	}
	for n := int32(107); n <= 779; n++ {
		codec, ok := protocol.NewCodec(n)
		if !ok {
			continue
		}
		packets := []protocol.Packet{items, &protocol.BlockChange{State: cherry},
			&protocol.MultiBlockChange{Changes: []protocol.BlockChange{{State: cherry}}},
			&protocol.WorldEvent{Event: 2001, Data: int32(cherry)}}
		for _, c := range chunks {
			packets = append(packets, c)
		}
		for _, pk := range packets {
			if _, err := codec.Encode(protocol.StatePlay, pk); err != nil {
				t.Fatalf("%d: %T: %v", n, pk, err)
			}
		}
	}
}
