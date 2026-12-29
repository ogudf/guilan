package items

import (
	"slices"
	"strings"

	"github.com/ogudf/guilan/protocol"
)

const tps = 20

// Effect is a potion effect application.
type Effect struct {
	Name  string
	Level int // 1 = I
	Ticks int // 0 for instant effects
}

// Instant reports an effect that acts once.
func Instant(name string) bool { return name == "instant_health" || name == "instant_damage" }

// InstantAmount is the health healed (or, for instant_damage, dealt).
func InstantAmount(name string, level int) float64 {
	switch name {
	case "instant_health":
		return float64(int(4) << (level - 1))
	case "instant_damage":
		return float64(int(6) << (level - 1))
	}
	return 0
}

// PeriodicHealth is the health change of an effect on this tick of its life.
// Poison never takes the last health point.
func PeriodicHealth(name string, level, tick int, health float64) float64 {
	period := map[string]int{"regeneration": 50, "poison": 25, "wither": 40}[name]
	if period == 0 || tick%max(1, period>>(level-1)) != 0 {
		return 0
	}
	switch {
	case name == "regeneration":
		return 1
	case name == "poison" && health <= 1:
		return 0
	}
	return -1
}

// SpeedFactor is the movement speed multiplier of speed and slowness levels.
func SpeedFactor(speed, slowness int) float64 {
	return max(0, (1+.2*float64(speed))*(1-.15*float64(slowness)))
}

type potion struct {
	effect             string
	base, long, strong int // seconds; 0 if the variant does not exist
}

var potions = map[string]potion{
	"night_vision": {"night_vision", 180, 480, 0}, "invisibility": {"invisibility", 180, 480, 0},
	"leaping": {"jump_boost", 180, 480, 90}, "fire_resistance": {"fire_resistance", 180, 480, 0},
	"swiftness": {"speed", 180, 480, 90}, "slowness": {"slowness", 90, 240, 20},
	"water_breathing": {"water_breathing", 180, 480, 0}, "healing": {"instant_health", 0, 0, 1},
	"harming": {"instant_damage", 0, 0, 1}, "poison": {"poison", 45, 90, 21},
	"regeneration": {"regeneration", 45, 90, 22}, "strength": {"strength", 180, 480, 90},
	"weakness": {"weakness", 90, 240, 0}, "luck": {"luck", 300, 0, 0},
	"slow_falling": {"slow_falling", 90, 240, 0}, "turtle_master": {"slowness", 20, 40, 20},
	// 1.21+
	"wind_charged": {"wind_charged", 180, 0, 0}, "weaving": {"weaving", 180, 0, 0},
	"oozing": {"oozing", 180, 0, 0}, "infested": {"infested", 180, 0, 0},
}

// Potions lists the valid potion names, with long_ and strong_ variants.
func Potions() []string {
	out := []string{"water", "mundane", "thick", "awkward"}
	for n, p := range potions {
		out = append(out, n)
		if p.long > 0 {
			out = append(out, "long_"+n)
		}
		if p.strong > 0 {
			out = append(out, "strong_"+n)
		}
	}
	slices.Sort(out)
	return out
}

func potionEffects(name string) []Effect {
	base, long := strings.CutPrefix(name, "long_")
	base, strong := strings.CutPrefix(base, "strong_")
	p, ok := potions[base]
	if !ok || long && p.long == 0 || strong && p.strong == 0 {
		return nil
	}
	e := Effect{p.effect, 1, p.base * tps}
	if long {
		e.Ticks = p.long * tps
	}
	if strong {
		e.Level, e.Ticks = 2, p.strong*tps
		if Instant(e.Name) {
			e.Ticks = 0
		}
	}
	switch base {
	case "slowness":
		if strong {
			e.Level = 4
		}
	case "turtle_master":
		e.Level = 4
		res := Effect{"resistance", 3, e.Ticks}
		if strong {
			e.Level, res.Level = 6, 4
		}
		return []Effect{e, res}
	}
	return []Effect{e}
}

// PotionKey is the ItemStack.Extra tag naming the potion ("minecraft:healing").
const PotionKey = "Potion"

// PotionName of a stack without the namespace, "" if none.
func PotionName(it protocol.ItemStack) string {
	s, _ := it.Extra[PotionKey].(string)
	return strings.TrimPrefix(s, "minecraft:")
}

func holdsPotion(item string) bool {
	return item == "potion" || item == "splash_potion" || item == "lingering_potion" || item == "tipped_arrow"
}

// PotionEffects are the effects of a potion or tipped arrow, with the
// durations of that item (lingering 1/4, arrow 1/8).
func PotionEffects(it protocol.ItemStack) []Effect {
	n := Name(it)
	if !holdsPotion(n) {
		return nil
	}
	out := potionEffects(PotionName(it))
	for i := range out {
		switch n {
		case "lingering_potion":
			out[i].Ticks /= 4
		case "tipped_arrow":
			out[i].Ticks /= 8
		}
	}
	return out
}

// SplashScale is the strength of a splash potion at dist blocks from impact:
// multiply instant amounts and durations by it.
func SplashScale(dist float64) float64 {
	if dist >= 4 {
		return 0
	}
	return 1 - dist/4
}

// Cloud is the area left by a lingering potion.
type Cloud struct {
	Radius float64
	Age    int
}

// NewCloud is a fresh cloud.
func NewCloud() Cloud { return Cloud{Radius: 3} }

// Tick ages the cloud and reports whether it still exists. After 10 ticks it
// applies to whoever is inside every 5 ticks (apply), at most once a second
// each, and each application shrinks it: call Used.
func (c *Cloud) Tick() (apply, alive bool) {
	c.Age++
	if c.Age > 10 {
		c.Radius -= 3.0 / 600
	}
	return c.Age > 10 && c.Age%5 == 0, c.Age < 610 && c.Radius >= .5
}

// Used shrinks the cloud after it affects someone.
func (c *Cloud) Used() { c.Radius -= .5 }
