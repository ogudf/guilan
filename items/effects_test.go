package items

import (
	"slices"
	"testing"

	"github.com/ogudf/guilan/protocol"
)

func TestEffectNumbers(t *testing.T) {
	if !Instant("instant_health") || Instant("speed") || InstantAmount("instant_health", 2) != 8 ||
		InstantAmount("instant_damage", 1) != 6 || InstantAmount("speed", 1) != 0 {
		t.Error("instant effects")
	}
	for _, c := range []struct {
		name          string
		level, tick   int
		health, delta float64
	}{
		{"regeneration", 1, 50, 10, 1}, {"regeneration", 2, 25, 10, 1}, {"regeneration", 1, 49, 10, 0},
		{"poison", 1, 25, 2, -1}, {"poison", 1, 25, 1, 0}, {"wither", 1, 40, 1, -1}, {"speed", 1, 40, 5, 0},
	} {
		if got := PeriodicHealth(c.name, c.level, c.tick, c.health); got != c.delta {
			t.Errorf("%+v: %v", c, got)
		}
	}
	if SpeedFactor(0, 0) != 1 || SpeedFactor(0, 10) != 0 {
		t.Error("speed factor")
	}
}

func TestPotions(t *testing.T) {
	p := func(item, potion string) []Effect {
		it := stack(item, 1)
		it.Extra = protocol.Compound{PotionKey: "minecraft:" + potion}
		return PotionEffects(it)
	}
	for name, c := range map[string]struct{ got, want []Effect }{
		"base":           {p("potion", "swiftness"), []Effect{{"speed", 1, 3600}}},
		"long":           {p("potion", "long_swiftness"), []Effect{{"speed", 1, 9600}}},
		"strong":         {p("splash_potion", "strong_slowness"), []Effect{{"slowness", 4, 400}}},
		"instant":        {p("potion", "strong_healing"), []Effect{{"instant_health", 2, 0}}},
		"turtle":         {p("potion", "strong_turtle_master"), []Effect{{"slowness", 6, 400}, {"resistance", 4, 400}}},
		"lingering":      {p("lingering_potion", "swiftness"), []Effect{{"speed", 1, 900}}},
		"arrow":          {p("tipped_arrow", "swiftness"), []Effect{{"speed", 1, 450}}},
		"no long":        {p("potion", "long_healing"), nil},
		"not a potion":   {p("apple", "swiftness"), nil},
		"unknown potion": {p("potion", "water"), nil},
	} {
		if !slices.Equal(c.got, c.want) {
			t.Errorf("%s: %v, want %v", name, c.got, c.want)
		}
	}
	for _, n := range Potions() {
		if n != "water" && n != "mundane" && n != "thick" && n != "awkward" && potionEffects(n) == nil {
			t.Error("listed without effects:", n)
		}
	}
}

func TestLingeringCloud(t *testing.T) {
	if SplashScale(0) != 1 || SplashScale(2) != .5 || SplashScale(9) != 0 {
		t.Error("splash")
	}
	c := NewCloud()
	applies, ticks := 0, 0
	for {
		apply, alive := c.Tick()
		ticks++
		if apply {
			applies++
		}
		if !alive {
			break
		}
	}
	// Left alone, the radius runs out before the 610 ticks.
	if ticks != 511 || applies == 0 {
		t.Error("lifetime", ticks, applies)
	}
	c = NewCloud()
	for range 6 {
		c.Used()
	}
	if _, alive := c.Tick(); alive {
		t.Error("used up cloud still alive")
	}
}
