package server

import (
	"testing"

	"github.com/ogudf/guilan/protocol"
)

// The player layout of a mannequin must encode for every version.
func TestMannequinEncodes(t *testing.T) {
	e := NewMannequin(protocol.Location{}, "a", nil)
	for _, v := range protocol.Versions() {
		c, _ := protocol.NewCodec(v)
		pk := &protocol.EntityMetadata{EntityID: 9, Kind: e.Kind, Meta: e.meta}
		if _, err := c.Encode(protocol.StatePlay, pk); err != nil {
			t.Fatalf("%d: %v", v, err)
		}
	}
}
