package mcdata

import (
	"testing"
)

// A replacement keeps the block's properties and may force others.
func TestChainProperties(t *testing.T) {
	Introduce(30, Step{Blocks: map[string]string{"barrel": "oak_trapdoor[open=true,half=bottom]"}})
	got := ShowState(29, StateWith("barrel", "facing", "east"))
	if BlockName(got) != "oak_trapdoor" || Property(got, "open") != "true" || Property(got, "facing") != "east" {
		t.Error(Spec(got))
	}
	if Show(BlockContent, 29, "barrel") != "oak_trapdoor" {
		t.Error("name")
	}
	delete(content[BlockContent], "barrel")
}
