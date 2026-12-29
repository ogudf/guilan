package all

import (
	"testing"

	"github.com/ogudf/guilan/protocol"
)

// Every version from 1.19 on must encode player chat.
func TestPlayerChatEveryVersion(t *testing.T) {
	for _, v := range protocol.Versions() {
		if v < 759 {
			continue
		}
		c, _ := protocol.NewCodec(v)
		out, err := c.Encode(protocol.StatePlay, &protocol.PlayerChat{Name: protocol.T("a"), Message: "oi"})
		if err != nil || len(out) == 0 {
			t.Fatalf("%d: %d packets, %v", v, len(out), err)
		}
	}
}
