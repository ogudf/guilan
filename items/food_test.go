package items

import "testing"

func TestFood(t *testing.T) {
	f, ok := FoodOf("golden_apple")
	if !ok || !f.Always || f.Ticks != 32 || len(f.Effects) != 2 {
		t.Fatalf("%+v", f)
	}
	if _, ok := FoodOf("stone"); ok {
		t.Error("stone is not food")
	}
	if s, _ := FoodOf("mushroom_stew"); s.Remainder != "bowl" || !Soup("mushroom_stew") || !Soup("beetroot_soup") || Soup("bread") {
		t.Error("soups")
	}
	eaten := ConsumeEffects(stack("golden_apple", 1))
	eaten[0].Level = 99
	if foods["golden_apple"].Effects[0].Level == 99 {
		t.Error("the table was handed out")
	}
	if ConsumeEffects(stack("stone", 1)) != nil {
		t.Error("stone has effects")
	}
	for name := range foods {
		stack(name, 1) // panics on an unknown item
	}
}
