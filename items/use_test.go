package items

import (
	"testing"
)

func TestShots(t *testing.T) {
	s, ok := ArrowShot(ench(stack("bow", 1), "power", 5), stack("arrow", 1), 20)
	if !ok || s.HitDamage(s.Speed) != 15 {
		t.Fatal(s)
	}
	if UseOf(stack("golden_apple", 1)).Action != UseEat || UseOf(stack("cobblestone", 1)).Action != UsePlace {
		t.Fatal("use")
	}
	for left, want := range map[int]string{60: "3.0s", 2: "0.1s", 1: "0.1s"} {
		if got := FuseLabel(left).Text; got != want {
			t.Fatal(left, got)
		}
	}
}
