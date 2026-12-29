package items

import (
	"slices"
	"strings"

	"github.com/ogudf/guilan/protocol"
)

// Enchantment rules.
type Enchantment struct {
	Name     string
	MaxLevel int
	// Target: armor, head, legs, feet, wearable, sword, blade (sword and spear),
	// igniter (sword, spear and mace), weapon (sword, axe and spear), spear,
	// digger, breakable, bow, crossbow, trident, mace, fishing_rod.
	Target string
	// Group members are mutually exclusive.
	Group string
}

var enchantments = []Enchantment{
	{"protection", 4, "armor", "protection"}, {"fire_protection", 4, "armor", "protection"}, {"feather_falling", 4, "feet", ""},
	{"blast_protection", 4, "armor", "protection"}, {"projectile_protection", 4, "armor", "protection"}, {"respiration", 3, "head", ""},
	{"aqua_affinity", 1, "head", ""}, {"thorns", 3, "armor", ""}, {"depth_strider", 3, "feet", "boots"}, {"frost_walker", 2, "feet", "boots"},
	{"binding_curse", 1, "wearable", ""}, {"soul_speed", 3, "feet", ""}, {"sharpness", 5, "weapon", "damage"}, {"smite", 5, "weapon", "damage"},
	{"bane_of_arthropods", 5, "weapon", "damage"}, {"knockback", 2, "blade", ""}, {"fire_aspect", 2, "igniter", ""}, {"looting", 3, "sword", ""},
	{"sweeping", 3, "sword", ""}, {"efficiency", 5, "digger", ""}, {"silk_touch", 1, "digger", "drops"}, {"unbreaking", 3, "breakable", ""},
	{"fortune", 3, "digger", "drops"}, {"power", 5, "bow", ""}, {"punch", 2, "bow", ""}, {"flame", 1, "bow", ""}, {"infinity", 1, "bow", "ammo"},
	{"luck_of_the_sea", 3, "fishing_rod", ""}, {"lure", 3, "fishing_rod", ""}, {"loyalty", 3, "trident", ""}, {"impaling", 5, "trident", ""},
	{"riptide", 3, "trident", ""}, {"channeling", 1, "trident", ""}, {"multishot", 1, "crossbow", "bolts"},
	{"quick_charge", 3, "crossbow", ""}, {"piercing", 4, "crossbow", "bolts"}, {"mending", 1, "breakable", "ammo"}, {"vanishing_curse", 1, "breakable", ""},
	{"density", 5, "mace", "damage"}, {"breach", 4, "mace", "damage"}, {"wind_burst", 3, "mace", ""},
	{"swift_sneak", 3, "legs", ""}, {"lunge", 3, "spear", ""},
}

// Enchantments lists the rules.
func Enchantments() []Enchantment { return slices.Clone(enchantments) }

// useless have nothing to act on: no mobs, drowning, storms, experience, soul
// sand, drops or fishing loot, and curses only hurt.
var useless = []string{"binding_curse", "vanishing_curse", "mending", "soul_speed", "respiration", "smite",
	"bane_of_arthropods", "impaling", "channeling", "looting", "fortune", "luck_of_the_sea", "lure"}

// Useful reports whether an enchantment changes anything in a match.
func Useful(e Enchantment) bool { return !slices.Contains(useless, e.Name) }

// FindEnchantment looks a rule up by any of its vanilla names.
func FindEnchantment(name string) (Enchantment, bool) { return enchantment(strings.ToLower(name)) }

// MaxLevelOn is the highest level of an enchantment among the stacks.
func MaxLevelOn(stacks []protocol.ItemStack, name string) int {
	l := 0
	for _, it := range stacks {
		l = max(l, Level(it, name))
	}
	return l
}

func enchantment(name string) (Enchantment, bool) {
	name = strings.TrimPrefix(name, "minecraft:")
	if name == "sweeping_edge" { // renamed in 1.20.5
		name = "sweeping"
	}
	i := slices.IndexFunc(enchantments, func(e Enchantment) bool { return e.Name == name })
	if i < 0 {
		return Enchantment{}, false
	}
	return enchantments[i], true
}

// Level of an enchantment on a stack.
func Level(it protocol.ItemStack, name string) int {
	for _, e := range it.Enchants {
		if strings.TrimPrefix(e.ID, "minecraft:") == name {
			return int(e.Level)
		}
	}
	return 0
}

// CanEnchant reports whether vanilla survival allows e on the item.
func CanEnchant(item string, e Enchantment) bool {
	armor := armorTable[item] != (ArmorStats{})
	switch e.Target {
	case "armor":
		return armor
	case "head":
		return armor && strings.HasSuffix(item, "_helmet")
	case "feet":
		return armor && strings.HasSuffix(item, "_boots")
	case "wearable":
		return armor || item == "elytra"
	case "legs":
		return armor && strings.HasSuffix(item, "_leggings")
	case "sword":
		return strings.HasSuffix(item, "_sword")
	case "blade":
		return hasSuffix(item, "_sword", "_spear")
	case "igniter":
		return item == "mace" || hasSuffix(item, "_sword", "_spear")
	case "spear":
		return strings.HasSuffix(item, "_spear")
	case "weapon":
		return hasSuffix(item, "_sword", "_axe", "_spear")
	case "digger":
		return hasSuffix(item, "_axe", "_pickaxe", "_shovel", "_hoe") || item == "shears" && e.Name != "fortune"
	case "breakable":
		return durability[item] > 0 && item != "wolf_armor"
	}
	return item == e.Target // bow, crossbow, trident, mace, fishing_rod
}

// Compatible reports whether two enchantments may share an item.
func Compatible(a, b Enchantment) bool {
	if a.Name == b.Name {
		return false
	}
	pair := a.Name + " " + b.Name
	if strings.Contains(pair, "riptide") && (strings.Contains(pair, "loyalty") || strings.Contains(pair, "channeling")) {
		return false
	}
	return a.Group == "" || a.Group != b.Group
}
