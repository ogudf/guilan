package mcdata

import (
	"testing"
)

// Each step down goes through every version between the origin and the client.
func TestChain(t *testing.T) {
	Introduce(10, Step{Blocks: map[string]string{"test_b": "stone"}})
	Introduce(20, Step{Blocks: map[string]string{"test_c": "test_b"}, Items: map[string]string{"test_d": ""}})
	for protocol, want := range map[int32]string{25: "test_c", 20: "test_c", 15: "test_b", 5: "stone"} {
		if got := Show(BlockContent, protocol, "test_c"); got != want {
			t.Errorf("block for %d: %s", protocol, got)
		}
		if got := Show(ItemContent, protocol, "test_c"); got != want {
			t.Errorf("item for %d: %s", protocol, got)
		}
	}
	if Show(ItemContent, 5, "test_d") != "" || Origin(ItemContent, "test_c") != 20 || Origin(BlockContent, "stone") != 0 {
		t.Error("drop or origin")
	}
}
