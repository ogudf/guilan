package all

import (
	"testing"

	"github.com/ogudf/guilan/protocol"
)

// The server brand shown on F3 must encode for every version.
func TestBrandEveryVersion(t *testing.T) {
	for _, v := range protocol.Versions() {
		c, _ := protocol.NewCodec(v)
		out, err := c.Encode(protocol.StatePlay, &protocol.PluginMessage{Channel: "minecraft:brand", Data: []byte("\x06guilan")})
		if err != nil || len(out) == 0 {
			t.Errorf("%d: %d packets, %v", v, len(out), err)
		}
	}
}
