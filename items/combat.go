package items

import (
	"math"
	"strings"

	"github.com/ogudf/guilan/protocol"
)

// WeaponStats are the attack attributes.
type WeaponStats struct{ Damage, Speed float64 }

var weapons = map[string]WeaponStats{
	"trident": {9, 1.1}, "mace": {6, .6},
	// Spear values are provisional.
	"wooden_spear": {1, 1.54}, "stone_spear": {2, 1.33}, "copper_spear": {3, 1.18}, "iron_spear": {4, 1.05},
	"golden_spear": {1, 1.05}, "diamond_spear": {5, .95}, "netherite_spear": {6, .87},
}

var _ = func() bool {
	// wooden, golden, stone, copper, iron, diamond, netherite.
	for tool, v := range map[string][7]WeaponStats{
		"sword":   {{4, 1.6}, {4, 1.6}, {5, 1.6}, {5, 1.6}, {6, 1.6}, {7, 1.6}, {8, 1.6}},
		"axe":     {{7, .8}, {7, 1}, {9, .8}, {9, .8}, {9, .9}, {9, 1}, {10, 1}},
		"pickaxe": {{2, 1.2}, {2, 1.2}, {3, 1.2}, {3, 1.2}, {4, 1.2}, {5, 1.2}, {6, 1.2}},
		"shovel":  {{2.5, 1}, {2.5, 1}, {3.5, 1}, {3.5, 1}, {4.5, 1}, {5.5, 1}, {6.5, 1}},
		"hoe":     {{1, 1}, {1, 1}, {1, 2}, {1, 2}, {1, 3}, {1, 4}, {1, 4}},
	} {
		for i, m := range materials {
			weapons[m+"_"+tool] = v[i]
		}
	}
	return true
}()

// WeaponOf returns the attributes of an item; other items hit like a fist.
func WeaponOf(name string) WeaponStats {
	if w, ok := weapons[name]; ok {
		return w
	}
	return WeaponStats{1, 4}
}

// ArmorStats of one piece.
type ArmorStats struct{ Points, Toughness, KnockbackResist float64 }

var armorTable = map[string]ArmorStats{"turtle_helmet": {Points: 2}}

var _ = func() bool {
	for m, p := range map[string][4]float64{"leather": {1, 3, 2, 1}, "golden": {2, 5, 3, 1}, "chainmail": {2, 5, 4, 1},
		"copper": {2, 4, 3, 1}, "iron": {2, 6, 5, 2}, "diamond": {3, 8, 6, 3}, "netherite": {3, 8, 6, 3}} {
		for i, part := range []string{"helmet", "chestplate", "leggings", "boots"} {
			s := ArmorStats{Points: p[i]}
			switch m {
			case "diamond":
				s.Toughness = 2
			case "netherite":
				s.Toughness, s.KnockbackResist = 3, .1
			}
			armorTable[m+"_"+part] = s
		}
	}
	return true
}()

// ArmorOf returns the stats of an armor piece.
func ArmorOf(name string) ArmorStats { return armorTable[name] }

// Charge is the attack cooldown progress (0..1) ticks after the last swing.
func Charge(ticks int, speed float64) float64 {
	return max(0, min(1, (float64(ticks)+.5)*speed/20))
}

// MeleeInput describes a swing.
type MeleeInput struct {
	Weapon             protocol.ItemStack
	Charge             float64 // 0..1
	Strength, Weakness int     // effect levels
	FallDistance       float64
	OnGround           bool
	Sprinting          bool
	Speed              float64 // attacker horizontal blocks/tick (spears)
	Target             string  // entity type, "player" if empty
	TargetAquatic      bool    // impaling
}

// MeleeResult is what a swing does, before the target's armor.
type MeleeResult struct {
	Damage    float64
	Critical  bool
	Smash     bool    // mace fall attack: reset the attacker's fall
	WindBurst float64 // mace: launch the attacker up this many blocks
	Sweep     float64 // damage to nearby enemies, 0 if none
	Knockback float64 // extra strength along the attacker's look (base is 0.4)
	FireTicks int
	// BreakShield disables a blocking shield for 100 ticks.
	BreakShield bool
	ArmorBypass float64 // breach: fraction of armor effectiveness removed
	SlowTicks   int     // bane of arthropods: slowness IV
}

var undead = map[string]bool{"zombie": true, "skeleton": true, "husk": true, "stray": true, "drowned": true, "wither_skeleton": true,
	"zombie_villager": true, "zombified_piglin": true, "wither": true, "phantom": true, "skeleton_horse": true, "zombie_horse": true, "zoglin": true}

var arthropods = map[string]bool{"spider": true, "cave_spider": true, "silverfish": true, "endermite": true, "bee": true}

// Melee resolves a swing with the vanilla formulas.
func Melee(in MeleeInput) MeleeResult {
	name := Name(in.Weapon)
	w := WeaponOf(name)
	c := max(0, min(1, in.Charge))
	full := c > .9
	var r MeleeResult
	base := w.Damage
	if strings.HasSuffix(name, "_spear") {
		base = min(14, w.Damage+max(0, in.Speed)*20)
	}
	base = max(0, base+3*float64(in.Strength)-4*float64(in.Weakness)) * (.2 + c*c*.8)
	if name == "mace" && !in.OnGround && in.FallDistance > 1.5 {
		r.Smash = true
		base += SmashBonus(in.FallDistance) + .5*float64(Level(in.Weapon, "density"))*in.FallDistance
		if l := Level(in.Weapon, "wind_burst"); l > 0 {
			r.WindBurst = 1 + 7*float64(l)
		}
	}
	// A critical multiplies the fall bonus too, as in vanilla.
	r.Critical = full && in.FallDistance > 0 && !in.OnGround && !in.Sprinting
	if r.Critical {
		base *= 1.5
	}
	ench := 0.0
	if l := Level(in.Weapon, "sharpness"); l > 0 {
		ench = .5 + .5*float64(l)
	}
	if l := Level(in.Weapon, "smite"); l > 0 && undead[in.Target] {
		ench = 2.5 * float64(l)
	}
	if l := Level(in.Weapon, "bane_of_arthropods"); l > 0 && arthropods[in.Target] {
		ench = 2.5 * float64(l)
		r.SlowTicks = 20 + 10*l
	}
	if l := Level(in.Weapon, "impaling"); l > 0 && in.TargetAquatic {
		ench = 2.5 * float64(l)
	}
	r.Damage = base + ench*c
	r.ArmorBypass = min(1, .15*float64(Level(in.Weapon, "breach")))
	r.Knockback = .5 * float64(Level(in.Weapon, "knockback"))
	if full && in.Sprinting {
		r.Knockback += .5
	}
	r.FireTicks = 80 * Level(in.Weapon, "fire_aspect")
	r.BreakShield = strings.HasSuffix(name, "_axe")
	if full && !r.Critical && !in.Sprinting && in.OnGround && strings.HasSuffix(name, "_sword") {
		l := float64(Level(in.Weapon, "sweeping"))
		r.Sweep = 1 + l/(l+1)*r.Damage
	}
	return r
}

// SmashBonus is the extra mace damage after falling dist blocks.
func SmashBonus(dist float64) float64 {
	if dist <= 1.5 {
		return 0
	}
	return 4*min(dist, 3) + 2*max(0, min(dist-3, 5)) + max(0, dist-8)
}

// DamageSource is what causes damage, for armor and protection.
type DamageSource uint8

// Damage sources.
const (
	DamageMelee DamageSource = iota
	DamageProjectile
	DamageExplosion
	DamageFire        // contact with fire or lava
	DamageBurn        // the burning status; ignores armor points
	DamageFall        // ignores armor points
	DamageMagic       // ignores armor points
	DamageFreeze      // ignores armor points
	DamageContact     // cactus, berry bush
	DamageDrown       // ignores armor points
	DamageSuffocation // ignores armor points
)

// Defend applies armor, the resistance effect and protection enchantments.
// breach is MeleeResult.ArmorBypass.
func Defend(armor []protocol.ItemStack, damage float64, src DamageSource, resistance int, breach float64) float64 {
	var points, tough float64
	epf := 0
	for _, it := range armor {
		s := ArmorOf(Name(it))
		points, tough = points+s.Points, tough+s.Toughness
		epf += Level(it, "protection")
		switch src {
		case DamageFire, DamageBurn:
			epf += 2 * Level(it, "fire_protection")
		case DamageExplosion:
			epf += 2 * Level(it, "blast_protection")
		case DamageProjectile:
			epf += 2 * Level(it, "projectile_protection")
		case DamageFall:
			epf += 3 * Level(it, "feather_falling")
		}
	}
	if src <= DamageFire || src == DamageContact {
		d := min(20, max(points/5, points-damage/(2+tough/4)))
		damage *= 1 - max(0, d/25-breach)
	}
	damage *= max(0, 1-.2*float64(resistance))
	return damage * (1 - float64(min(epf, 20))/25)
}

// KnockbackScale is the fraction of knockback that gets through the armor.
func KnockbackScale(armor []protocol.ItemStack) float64 {
	r := 0.0
	for _, it := range armor {
		r += ArmorOf(Name(it)).KnockbackResist
	}
	return max(0, 1-r)
}

// ThornsDamage is the reflected damage of thorns, given two rolls in [0,1).
func ThornsDamage(armor []protocol.ItemStack, chance, amount float64) float64 {
	best := 0
	for _, it := range armor {
		best = max(best, Level(it, "thorns"))
	}
	if best == 0 || chance >= .15*float64(best) {
		return 0
	}
	return math.Floor(1 + amount*4)
}

var durability = map[string]int{"bow": 384, "crossbow": 465, "trident": 250, "shield": 336, "fishing_rod": 64,
	"flint_and_steel": 64, "shears": 238, "elytra": 432, "mace": 500, "turtle_helmet": 275, "wolf_armor": 64}

func init() {
	for m, d := range map[string]int{"wooden": 59, "golden": 32, "stone": 131, "copper": 190, "iron": 250, "diamond": 1561, "netherite": 2031} {
		for _, t := range []string{"sword", "axe", "pickaxe", "shovel", "hoe", "spear"} {
			durability[m+"_"+t] = d
		}
	}
	for m, k := range map[string]int{"leather": 5, "golden": 7, "chainmail": 15, "copper": 11, "iron": 15, "diamond": 33, "netherite": 37} {
		for part, base := range map[string]int{"helmet": 11, "chestplate": 16, "leggings": 15, "boots": 13} {
			durability[m+"_"+part] = k * base
		}
	}
}

// MaxDurability of an item, 0 if it does not wear.
func MaxDurability(name string) int { return durability[name] }

// Wear adds n uses of damage; roll in [0,1) decides unbreaking. It reports
// whether the item broke. Wolf armor absorbs damage this way (n = damage).
func Wear(it *protocol.ItemStack, n int, roll float64) bool {
	m := MaxDurability(Name(*it))
	if m == 0 || it.Unbreakable || roll >= 1/float64(Level(*it, "unbreaking")+1) {
		return false
	}
	it.Damage += int32(n)
	if int(it.Damage) < m {
		return false
	}
	*it = protocol.ItemStack{}
	return true
}
