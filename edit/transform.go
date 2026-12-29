package edit

import (
	"strings"

	"github.com/ogudf/guilan/mcdata"
)

// A transform maps the four horizontal directions, and optionally flips up and
// down. Mirrors also swap left and right.
type transform struct {
	turns   int  // clockwise quarter turns seen from above
	mirrorX bool // east <-> west
	mirrorZ bool // north <-> south
	flipY   bool
}

var compass = [4]string{"north", "east", "south", "west"}

func (t transform) mirrored() bool { return t.mirrorX != t.mirrorZ }

func (t transform) dir(d string) string {
	for i, c := range compass {
		if c != d {
			continue
		}
		if t.mirrorX && i%2 == 1 || t.mirrorZ && i%2 == 0 {
			i += 2
		}
		return compass[(i+t.turns)%4]
	}
	if t.flipY && (d == "up" || d == "down") {
		return map[string]string{"up": "down", "down": "up"}[d]
	}
	return d
}

// pos transforms an offset.
func (t transform) pos(x, y, z int32) (int32, int32, int32) {
	if t.mirrorX {
		x = -x
	}
	if t.mirrorZ {
		z = -z
	}
	if t.flipY {
		y = -y
	}
	for range t.turns % 4 {
		x, z = -z, x
	}
	return x, y, z
}

// state turns the directional properties of a block state.
func (t transform) state(s uint16) uint16 {
	spec := mcdata.Spec(s)
	_, list, ok := strings.Cut(strings.TrimSuffix(spec, "]"), "[")
	if !ok || t == (transform{}) {
		return s
	}
	out := s
	for _, kv := range strings.Split(list, ",") {
		k, v, _ := strings.Cut(kv, "=")
		switch k {
		case "facing":
			out = mcdata.With(out, k, t.dir(v))
		case "north", "east", "south", "west", "up", "down": // connections
			out = mcdata.With(out, t.dir(k), v)
		case "axis":
			if t.turns%2 == 1 && v != "y" {
				out = mcdata.With(out, k, map[string]string{"x": "z", "z": "x"}[v])
			}
		case "rotation": // signs and banners, 0 = south, clockwise
			n := 0
			for _, c := range v {
				n = n*10 + int(c-'0')
			}
			if t.mirrorX {
				n = 16 - n
			}
			if t.mirrorZ {
				n = 24 - n
			}
			n = (n + 4*t.turns) % 16
			digits := []byte{byte('0' + n%10)}
			if n >= 10 {
				digits = []byte{byte('0' + n/10), byte('0' + n%10)}
			}
			out = mcdata.With(out, k, string(digits))
		case "half", "type":
			if t.flipY && (v == "top" || v == "bottom") {
				out = mcdata.With(out, k, map[string]string{"top": "bottom", "bottom": "top"}[v])
			}
			if t.mirrored() && (v == "left" || v == "right") { // chests
				out = mcdata.With(out, k, other(v))
			}
		case "hinge":
			if t.mirrored() {
				out = mcdata.With(out, k, other(v))
			}
		case "shape":
			if side, found := strings.CutSuffix(v, "_left"); found && t.mirrored() {
				out = mcdata.With(out, k, side+"_right")
			} else if side, found := strings.CutSuffix(v, "_right"); found && t.mirrored() {
				out = mcdata.With(out, k, side+"_left")
			}
			if rail, found := strings.CutPrefix(v, "ascending_"); found {
				out = mcdata.With(out, k, "ascending_"+t.dir(rail))
			} else if a, b, found := strings.Cut(v, "_"); found && isDir(a) && isDir(b) {
				a, b = t.dir(a), t.dir(b)
				// With keeps the state when the value is unknown: try both orders.
				out = mcdata.With(mcdata.With(out, k, a+"_"+b), k, b+"_"+a)
			}
		}
	}
	return out
}

func isDir(s string) bool { return s == "north" || s == "south" || s == "east" || s == "west" }

func other(side string) string {
	if side == "left" {
		return "right"
	}
	return "left"
}
