package v110

import (
	"testing"
)

func TestBoatMeta(t *testing.T) {
	for _, c := range []struct {
		protocol      int32
		wood          string
		index, number int
	}{{110, "spruce", 8, 1}, {340, "dark_oak", 9, 5}, {578, "oak", 10, 0}, {758, "jungle", 11, 3},
		{759, "mangrove", 11, 6}, {763, "cherry", 11, 5}, {767, "bamboo", 11, 8}, {754, "cherry", 10, -1},
		{769, "oak", -1, -1}} {
		if i, n := boatMeta(c.protocol, c.wood); i != c.index || int(n) != c.number {
			t.Errorf("%d %s: %d %d", c.protocol, c.wood, i, n)
		}
	}
}
