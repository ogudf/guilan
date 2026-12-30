package server

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

func TestFacing(t *testing.T) {
	// Yaw 0 looks south.
	for _, c := range []struct {
		block string
		face  protocol.Face
		pitch float32
		want  string
	}{
		{"carved_pumpkin", protocol.FaceTop, 0, "north"},
		{"oak_stairs", protocol.FaceTop, 0, "south"},
		{"anvil", protocol.FaceTop, 0, "west"},
		{"observer", protocol.FaceTop, 60, "down"},
		{"piston", protocol.FaceTop, 60, "up"},
		{"end_rod", protocol.FaceEast, 0, "east"},
		{"ladder", protocol.FaceWest, 0, "west"},
		{"lever", protocol.FaceTop, 0, "south"},
	} {
		got := mcdata.Property(facing(mcdata.State(c.block), c.face, 0, c.pitch), "facing")
		if got != c.want {
			t.Errorf("%s: facing %q, want %q", c.block, got, c.want)
		}
	}
	for block, want := range map[string]string{"torch": "wall_torch", "soul_torch": "soul_wall_torch",
		"oak_sign": "oak_wall_sign", "oak_hanging_sign": "oak_wall_hanging_sign", "red_banner": "red_wall_banner",
		"skeleton_skull": "skeleton_wall_skull", "player_head": "player_wall_head",
		"tube_coral_fan": "tube_coral_wall_fan"} {
		got := facing(mcdata.State(block), protocol.FaceEast, 0, 0)
		if mcdata.BlockName(got) != want || mcdata.Property(got, "facing") == "" {
			t.Errorf("%s on a wall: %s", block, mcdata.BlockName(got))
		}
	}
	// Looking south, a standing sign faces north.
	if got := mcdata.Property(facing(mcdata.State("oak_sign"), protocol.FaceTop, 0, 0), "rotation"); got != "8" {
		t.Errorf("sign rotation %q", got)
	}
	if s := mcdata.State("stone"); facing(s, protocol.FaceTop, 0, 0) != s {
		t.Error("stone changed")
	}
}
