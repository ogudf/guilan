package server

import (
	"testing"

	"github.com/ogudf/guilan/protocol"
	_ "github.com/ogudf/guilan/protocol/all"
)

// Every version with text displays must encode the hologram one.
func TestHologramTextDisplayEncodes(t *testing.T) {
	text := protocol.T("oi")
	n := 0
	for _, v := range protocol.Versions() {
		if v < textDisplayProtocol {
			continue
		}
		c, _ := protocol.NewCodec(v)
		for _, pk := range []protocol.Packet{
			&protocol.SpawnEntity{EntityID: 9, Type: textDisplayType},
			&protocol.EntityMetadata{EntityID: 9, Kind: protocol.KindTextDisplay, Meta: protocol.Metadata{CustomName: &text}},
		} {
			out, err := c.Encode(protocol.StatePlay, pk)
			if err != nil || len(out) == 0 {
				t.Fatalf("%d: %T: %d packets, %v", v, pk, len(out), err)
			}
		}
		n++
	}
	if n == 0 {
		t.Fatal("no versions")
	}
}
