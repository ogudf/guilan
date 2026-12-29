// Package items describes the vanilla behavior of a closed catalog of items as
// tables and pure functions. It holds no game state: the game calls it and
// applies the results, and bounds explosions, fire, teleports and projectiles
// to the area it allows. guides/COBERTURA.md is generated from these tables.
package items

import (
	"slices"
	"strings"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

// Kind is the family of a catalog item.
type Kind uint8

// Kinds.
const (
	Block Kind = iota
	Weapon
	Tool
	Armor
	Food
	Potion
	Ammo
	Throwable
	Utility
	Misc // items with no behavior modeled here
)

var kindNames = []string{"bloco", "arma", "ferramenta", "armadura", "comida", "poção", "munição", "arremesso", "utilitário", "diversos"}

func (k Kind) String() string { return kindNames[k] }

// Class is a set of tactical capabilities, for example for a bot.
type Class uint8

// Capabilities.
const (
	ClassMelee Class = 1 << iota
	ClassRanged
	ClassHeal
	ClassBlock
	ClassMobility
	ClassControl
	ClassDefense
)

// Has reports whether all capabilities of q are present.
func (c Class) Has(q Class) bool { return c&q == q }

func (c Class) String() string {
	var out []string
	for i, n := range []string{"corpo a corpo", "distância", "cura", "bloco", "mobilidade", "controle", "defesa"} {
		if c&(1<<i) != 0 {
			out = append(out, n)
		}
	}
	return strings.Join(out, ", ")
}

// Coverage is how much of the vanilla behavior this package models.
type Coverage uint8

// Coverage levels.
const (
	CoverPartial Coverage = iota + 1
	CoverComplete
)

func (c Coverage) String() string { return [...]string{"sem comportamento", "parcial", "completo"}[c] }

// Info describes one catalog item.
type Info struct {
	ID       int32
	Name     string
	Kind     Kind
	Class    Class
	MaxStack int
	Min      int32 // protocol that introduced it
	Coverage Coverage
	Note     string // what is missing, when partial
}

var (
	catalog []Info
	byID    = map[int32]int{}
	byName  = map[string]int{}
)

var colors = strings.Fields("white orange magenta light_blue yellow lime pink gray light_gray cyan purple blue brown green red black")

var materials = []string{"wooden", "golden", "stone", "copper", "iron", "diamond", "netherite"}

// catalogNames is the catalog, in editor order.
func catalogNames() map[Kind][]string {
	m := map[Kind][]string{}
	for _, c := range colors {
		m[Block] = append(m[Block], c+"_wool", c+"_terracotta", c+"_stained_glass", c+"_bed")
	}
	for _, w := range strings.Fields("oak spruce birch jungle acacia dark_oak crimson warped") {
		m[Block] = append(m[Block], w+"_planks")
	}
	m[Block] = append(m[Block], strings.Fields(`obsidian cobblestone sandstone red_sandstone end_stone terracotta glass ladder
		cobweb ice packed_ice blue_ice slime_block tnt respawn_anchor glowstone`)...)
	for _, mat := range materials {
		m[Weapon] = append(m[Weapon], mat+"_sword", mat+"_spear")
		for _, t := range []string{"axe", "pickaxe", "shovel", "hoe"} {
			m[Tool] = append(m[Tool], mat+"_"+t)
		}
	}
	m[Weapon] = append(m[Weapon], "bow", "crossbow", "trident", "mace")
	m[Tool] = append(m[Tool], "shears", "fishing_rod", "flint_and_steel")
	for _, mat := range []string{"leather", "golden", "chainmail", "copper", "iron", "diamond", "netherite"} {
		for _, p := range []string{"helmet", "chestplate", "leggings", "boots"} {
			m[Armor] = append(m[Armor], mat+"_"+p)
		}
	}
	m[Armor] = append(m[Armor], "turtle_helmet", "elytra", "wolf_armor")
	for n := range foods {
		m[Food] = append(m[Food], n)
	}
	slices.Sort(m[Food])
	m[Food] = append(m[Food], "milk_bucket")
	m[Potion] = []string{"potion", "splash_potion", "lingering_potion"}
	m[Ammo] = []string{"arrow", "spectral_arrow", "tipped_arrow", "firework_rocket"}
	m[Throwable] = []string{"snowball", "egg", "ender_pearl", "wind_charge", "ice_ball", "fire_charge"}
	m[Utility] = []string{"shield", "end_crystal", "totem_of_undying", "bucket", "water_bucket", "lava_bucket", "powder_snow_bucket"}
	m[Misc] = strings.Fields("blaze_rod goat_horn echo_shard feather glistering_melon_slice phantom_membrane nether_star bone lightning_rod icicle")
	return m
}

var partial = map[string]string{
	"ice_ball":        "dano, empurrão e congelamento são valores do projeto, não conferidos com a 26.4",
	"fishing_rod":     "puxa entidades; sem saque de pesca",
	"suspicious_stew": "o efeito guardado no item não é representado",
}

func init() {
	names := catalogNames()
	for k := range Kind(len(kindNames)) {
		for _, n := range names[k] {
			id := mcdata.ItemID(n)
			i := Info{ID: id, Name: n, Kind: k, MaxStack: mcdata.MaxStack(id), Min: nameMin(n), Class: classOf(n, k), Coverage: CoverComplete, Note: partial[n]}
			switch {
			case strings.HasSuffix(n, "_spear"):
				i.Note = "valores provisórios"
			case k == Misc:
				i.Note = "sem comportamento modelado"
			}
			if i.Note != "" {
				i.Coverage = CoverPartial
			}
			byID[id], byName[n] = len(catalog), len(catalog)
			catalog = append(catalog, i)
		}
	}
}

// Editor lists the whole catalog.
func Editor() []Info { return slices.Clone(catalog) }

// Get returns a catalog item by ID.
func Get(id int32) (Info, bool) {
	i, ok := byID[id]
	if !ok {
		return Info{}, false
	}
	return catalog[i], true
}

// ByName returns a catalog item by vanilla name.
func ByName(name string) (Info, bool) {
	i, ok := byName[strings.TrimPrefix(name, "minecraft:")]
	if !ok {
		return Info{}, false
	}
	return catalog[i], true
}

// Allowed reports whether the item is in the catalog.
func Allowed(id int32) bool {
	_, ok := byID[id]
	return ok
}

// Name is the vanilla name of a stack, "" if empty.
func Name(it protocol.ItemStack) string {
	if it.Empty() {
		return ""
	}
	return mcdata.ItemName(it.ID)
}

// ClassOf is the capability set of a stack, considering its potion.
func ClassOf(it protocol.ItemStack) Class {
	i, ok := Get(it.ID)
	if !ok || it.Empty() {
		return 0
	}
	c := i.Class
	for _, e := range PotionEffects(it) {
		switch e.Name {
		case "instant_health", "regeneration":
			c |= ClassHeal
		case "speed", "jump_boost", "slow_falling":
			c |= ClassMobility
		case "resistance", "fire_resistance", "invisibility":
			c |= ClassDefense
		case "slowness", "weakness", "poison", "instant_damage", "wind_charged", "weaving", "oozing", "infested":
			c |= ClassControl
			if i.Name != "potion" {
				c |= ClassRanged
			}
		}
	}
	return c
}

func hasSuffix(n string, s ...string) bool {
	return slices.ContainsFunc(s, func(x string) bool { return strings.HasSuffix(n, x) })
}

func classOf(n string, k Kind) Class {
	var c Class
	switch {
	case k == Weapon && n != "bow" && n != "crossbow", k == Tool && hasSuffix(n, "_axe", "_pickaxe", "_shovel"):
		c |= ClassMelee
	case k == Armor:
		c |= ClassDefense
	case k == Block:
		c |= ClassBlock
	case k == Food && n != "milk_bucket":
		c |= ClassHeal
	}
	add := func(x Class, list string) {
		if slices.Contains(strings.Fields(list), n) {
			c |= x
		}
	}
	add(ClassRanged, "bow crossbow trident arrow spectral_arrow tipped_arrow firework_rocket snowball egg ice_ball end_crystal blaze_rod nether_star lightning_rod icicle")
	add(ClassMobility, "ender_pearl wind_charge elytra firework_rocket chorus_fruit water_bucket ladder slime_block feather")
	add(ClassControl, "fishing_rod flint_and_steel fire_charge cobweb lava_bucket water_bucket powder_snow_bucket snowball ice_ball echo_shard icicle tnt end_crystal respawn_anchor")
	add(ClassDefense, "shield totem_of_undying milk_bucket obsidian cobweb phantom_membrane bone")
	add(ClassHeal, "glistering_melon_slice")
	add(ClassMobility|ClassControl, "goat_horn")
	return c
}
