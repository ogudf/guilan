package server

import (
	"math"
	"strconv"
	"strings"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

// facing turns a block placed by hand the way the vanilla game does, from the
// clicked face and where the player looks: torches, signs, banners, heads and
// coral fans become their wall version on the side of a block, or get their
// rotation on the ground. Other blocks without the property are returned as
// they are.
func facing(state uint16, face protocol.Face, yaw, pitch float32) uint16 {
	side := map[protocol.Face]string{protocol.FaceNorth: "north", protocol.FaceSouth: "south",
		protocol.FaceWest: "west", protocol.FaceEast: "east"}[face]
	if side != "" {
		if wall, ok := mcdata.LookupState(wallName(mcdata.BlockName(state))); ok {
			state = wall
		}
	}
	if mcdata.Property(state, "rotation") != "" {
		// Signs and banners face the player; heads count from the other side.
		turn := float64(yaw) + 180
		if n := mcdata.BlockName(state); strings.HasSuffix(n, "_head") || strings.HasSuffix(n, "_skull") {
			turn = float64(yaw)
		}
		return mcdata.With(state, "rotation", strconv.Itoa(int(math.Floor(turn*16/360+0.5))&15))
	}
	if mcdata.Property(state, "facing") == "" {
		return state
	}
	quarter := int(math.Floor(float64(yaw)/90+0.5)) & 3
	ahead := [4]string{"south", "west", "north", "east"}[quarter]
	back := [4]string{"north", "east", "south", "west"}[quarter]
	// lookAt and toPlayer also point up and down.
	lookAt, toPlayer := ahead, back
	if pitch > 45 {
		lookAt, toPlayer = "down", "up"
	} else if pitch < -45 {
		lookAt, toPlayer = "up", "down"
	}
	name := mcdata.BlockName(state)
	set := func(v string) uint16 { return mcdata.With(state, "facing", v) }
	switch {
	case name == "hopper": // points into the clicked block, never up
		into := map[string]string{"north": "south", "south": "north", "west": "east", "east": "west"}[side]
		if into == "" {
			into = "down"
		}
		return set(into)
	case strings.HasSuffix(name, "_wall_hanging_sign"):
		// It hangs from a bar stuck in the wall, so it reads sideways.
		switch {
		case side == "":
			return set(back)
		case (side == "north" || side == "south") != (back == "north" || back == "south"):
			return set(back)
		}
		return set(map[string]string{"north": "east", "east": "south", "south": "west", "west": "north"}[side])
	case side != "" && (strings.Contains(name, "wall_") && !strings.HasSuffix(name, "_wall")):
		return set(side)
	case name == "end_rod" || strings.HasSuffix(name, "lightning_rod") || strings.HasSuffix(name, "shulker_box") ||
		strings.HasSuffix(name, "amethyst_bud") || name == "amethyst_cluster":
		out := side
		if face == protocol.FaceTop {
			out = "up"
		} else if face == protocol.FaceBottom {
			out = "down"
		}
		return set(out)
	case name == "observer":
		return set(lookAt)
	case name == "piston" || name == "sticky_piston" || name == "dispenser" || name == "dropper" ||
		name == "barrel" || strings.HasSuffix(name, "command_block"):
		return set(toPlayer)
	case name == "ladder" || name == "tripwire_hook" || strings.HasSuffix(name, "_trapdoor"):
		if side != "" {
			return set(side)
		}
		return set(back)
	case mcdata.Property(state, "face") != "": // buttons, levers, grindstone
		where, to := "floor", ahead
		if side != "" {
			where, to = "wall", side
		} else if face == protocol.FaceBottom {
			where = "ceiling"
		}
		return mcdata.With(set(to), "face", where)
	case strings.HasSuffix(name, "anvil"):
		return set([4]string{"west", "north", "east", "south"}[quarter])
	case strings.HasSuffix(name, "_stairs") || strings.HasSuffix(name, "_door") || strings.HasSuffix(name, "_bed") ||
		strings.HasSuffix(name, "_fence_gate") || strings.HasSuffix(name, "campfire"):
		return set(ahead)
	}
	return set(back)
}

// wallName is the block that takes the place of name on the side of another.
func wallName(name string) string {
	for _, end := range []string{"torch", "hanging_sign", "sign", "banner", "head", "skull", "coral_fan"} {
		base, ok := strings.CutSuffix(name, end)
		if !ok {
			continue
		}
		if end == "coral_fan" {
			return base + "coral_wall_fan"
		}
		return base + "wall_" + end
	}
	return ""
}
