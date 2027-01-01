package all_test

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

// What a version lacks is shown as something else: no visible block, item or
// entity may vanish from the screen.
func TestNothingVanishes(t *testing.T) {
	// Invisible, sent by their own packets, or without content to stand in.
	unseen := map[string]bool{"block light": true, "entity marker": true, "entity interaction": true,
		"entity block_display": true, "entity item_display": true, "entity text_display": true,
		"entity ominous_item_spawner": true, "entity player": true,
		"entity cushion": true} // a seat of 26.3: hidden before it
	gone := map[string][]int32{}
	for _, v := range protocol.Versions() {
		c, _ := protocol.NewCodec(v)
		enc := func(pk protocol.Packet) []byte {
			out, err := c.Encode(protocol.StatePlay, pk)
			if err != nil {
				return nil
			}
			return bytes.Join(out, nil)
		}
		for s := 1; s < mcdata.States(); s++ {
			n := mcdata.BlockName(uint16(s))
			if strings.HasSuffix(n, "air") {
				continue
			}
			b := enc(&protocol.BlockChange{State: uint16(s)})
			r := &protocol.Reader{B: b}
			r.VarInt()
			if v < 47 {
				r.Bytes(4 + 1 + 4) // x, y and z
			} else {
				r.I64()
			}
			if r.VarInt() == 0 {
				k := "block " + n
				if !slices.Contains(gone[k], v) {
					gone[k] = append(gone[k], v)
				}
			}
		}
		empty := enc(&protocol.SetSlot{Slot: 1})
		for id := int32(1); mcdata.ItemName(id) != ""; id++ {
			if mcdata.ItemName(id) != "air" && bytes.Equal(enc(&protocol.SetSlot{Slot: 1, Item: protocol.Stack(id, 1)}), empty) {
				gone["item "+mcdata.ItemName(id)] = append(gone["item "+mcdata.ItemName(id)], v)
			}
		}
		for _, n := range mcdata.EntityNames() {
			id := mcdata.EntityID(n)
			var pk protocol.Packet = &protocol.SpawnEntity{EntityID: 9, Type: id}
			if _, living := mcdata.EntityHealth(id); living {
				pk = &protocol.SpawnLiving{EntityID: 9, Type: id}
			}
			if len(enc(pk)) == 0 {
				gone["entity "+n] = append(gone["entity "+n], v)
			}
		}
	}
	for k, v := range gone {
		if !unseen[k] {
			t.Error(k, "vanishes in", v)
		}
	}
}
