package items

import (
	"strings"

	"github.com/ogudf/guilan/protocol"
)

// FoodStats of an edible item.
type FoodStats struct {
	Nutrition  int
	Saturation float64
	Ticks      int // to eat
	Always     bool
	Effects    []Effect
	Chance     float64 // of the effects, 0 = always applied
	Remainder  string  // item left behind
}

var foods = map[string]*FoodStats{}

// foods is filled in a variable initializer so that the catalog, built in
// init, can read it whatever the file order.
var _ = func() bool {
	add := func(n string, nut int, sat float64, e ...Effect) *FoodStats {
		f := &FoodStats{Nutrition: nut, Saturation: sat, Ticks: 32, Effects: e}
		foods[n] = f
		return f
	}
	add("apple", 4, 2.4)
	add("baked_potato", 5, 6)
	add("beef", 3, 1.8)
	add("beetroot", 1, 1.2)
	add("beetroot_soup", 6, 7.2).Remainder = "bowl"
	add("bread", 5, 6)
	add("carrot", 3, 3.6)
	add("chicken", 2, 1.2, Effect{"hunger", 1, 600}).Chance = .3
	add("chorus_fruit", 4, 2.4).Always = true
	add("cod", 2, .4)
	add("cooked_beef", 8, 12.8)
	add("cooked_chicken", 6, 7.2)
	add("cooked_cod", 5, 6)
	add("cooked_mutton", 6, 9.6)
	add("cooked_porkchop", 8, 12.8)
	add("cooked_rabbit", 5, 6)
	add("cooked_salmon", 6, 9.6)
	add("cookie", 2, .4)
	add("dried_kelp", 1, .6).Ticks = 16
	add("enchanted_golden_apple", 4, 9.6, Effect{"regeneration", 2, 20 * tps}, Effect{"absorption", 4, 120 * tps},
		Effect{"resistance", 1, 300 * tps}, Effect{"fire_resistance", 1, 300 * tps}).Always = true
	add("golden_apple", 4, 9.6, Effect{"regeneration", 2, 5 * tps}, Effect{"absorption", 1, 120 * tps}).Always = true
	add("glow_berries", 2, .4)
	add("golden_carrot", 6, 14.4)
	h := add("honey_bottle", 6, 1.2)
	h.Ticks, h.Always, h.Remainder = 40, true, "glass_bottle"
	add("melon_slice", 2, 1.2)
	add("mushroom_stew", 6, 7.2).Remainder = "bowl"
	add("mutton", 2, 1.2)
	add("poisonous_potato", 2, 1.2, Effect{"poison", 1, 5 * tps}).Chance = .6
	add("porkchop", 3, 1.8)
	add("potato", 1, .6)
	add("pufferfish", 1, .2, Effect{"poison", 2, 60 * tps}, Effect{"hunger", 3, 15 * tps}, Effect{"nausea", 1, 15 * tps})
	add("pumpkin_pie", 8, 4.8)
	add("rabbit", 3, 1.8)
	add("rabbit_stew", 10, 12).Remainder = "bowl"
	add("rotten_flesh", 4, .8, Effect{"hunger", 1, 30 * tps}).Chance = .8
	add("salmon", 2, .4)
	add("spider_eye", 2, 3.2, Effect{"poison", 1, 5 * tps})
	s := add("suspicious_stew", 6, 7.2)
	s.Always, s.Remainder = true, "bowl"
	add("sweet_berries", 2, .4)
	add("tropical_fish", 1, .2)
	return true
}()

// FoodOf returns the stats of an edible item.
func FoodOf(name string) (FoodStats, bool) {
	f := foods[name]
	if f == nil {
		return FoodStats{}, false
	}
	return *f, true
}

// SoupHeal is the health a soup gives at once (one heart).
const SoupHeal = 2

// Soup reports a stew, which is taken with a single click.
func Soup(name string) bool { return strings.HasSuffix(name, "_stew") || name == "beetroot_soup" }

// ConsumeEffects are the effects of eating or drinking a stack. Milk and honey
// clear effects instead (Use).
func ConsumeEffects(it protocol.ItemStack) []Effect {
	if f := foods[Name(it)]; f != nil {
		return append([]Effect(nil), f.Effects...)
	}
	if Name(it) == "potion" {
		return PotionEffects(it)
	}
	return nil
}
