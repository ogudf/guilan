package items

import (
	_ "embed"
	"strings"

	"github.com/ogudf/guilan/protocol"
)

// Oldest is the oldest supported protocol (1.7.2): requirements up to it
// exclude nobody.
const Oldest int32 = 4

// since13.txt lists the items without a form of their own before 1.13. Built by
// tools/gen112.
//
//go:embed since13.txt
var since13List string

var since13 = func() map[string]bool {
	m := map[string]bool{}
	for _, n := range strings.Fields(since13List) {
		m[n] = true
	}
	return m
}()

// ancient is reported for content of 1.7 or earlier.
const ancient int32 = 4

// Protocols of the releases that introduced content.
const (
	v1_8    int32 = 47
	v1_9    int32 = 107
	v1_10   int32 = 210
	v1_11   int32 = 315
	v1_12   int32 = 335
	v1_13   int32 = 393
	v1_14   int32 = 477
	v1_15   int32 = 573
	v1_16   int32 = 735
	v1_17   int32 = 755
	v1_19   int32 = 759
	v1_20_5 int32 = 766
	v1_21   int32 = 767
	v1_21_9 int32 = 773
	v1_2111 int32 = 774
	v26_4   int32 = 778
)

// added lists the items newer than 1.7 that no name pattern covers.
var added = map[string]int32{
	"slime_block": v1_8, "barrier": v1_8, "iron_trapdoor": v1_8, "prismarine": v1_8, "prismarine_bricks": v1_8,
	"dark_prismarine": v1_8, "sea_lantern": v1_8, "prismarine_shard": v1_8, "prismarine_crystals": v1_8,
	"armor_stand": v1_8, "mutton": v1_8, "cooked_mutton": v1_8, "rabbit": v1_8, "cooked_rabbit": v1_8,
	"rabbit_foot": v1_8, "rabbit_hide": v1_8, "rabbit_stew": v1_8, "granite": v1_8, "polished_granite": v1_8,
	"diorite": v1_8, "polished_diorite": v1_8, "andesite": v1_8, "polished_andesite": v1_8, "wet_sponge": v1_8,
	"shield": v1_9, "elytra": v1_9, "end_crystal": v1_9, "spectral_arrow": v1_9, "tipped_arrow": v1_9,
	"lingering_potion": v1_9, "splash_potion": v1_9, "chorus_fruit": v1_9, "beetroot": v1_9, "beetroot_soup": v1_9,
	"end_stone_bricks": v1_9,
	"magma_block":      v1_10, "nether_wart_block": v1_10, "red_nether_bricks": v1_10, "bone_block": v1_10,
	"structure_void":   v1_10,
	"totem_of_undying": v1_11, "observer": v1_11, "shulker_shell": v1_11, "iron_nugget": v1_11,
	"trident": v1_13, "turtle_helmet": v1_13, "blue_ice": v1_13, "phantom_membrane": v1_13, "dried_kelp": v1_13,
	"crossbow": v1_14, "suspicious_stew": v1_14, "sweet_berries": v1_14,
	"honey_bottle":   v1_15,
	"respawn_anchor": v1_16,
	"lightning_rod":  v1_17, "powder_snow_bucket": v1_17, "glow_berries": v1_17,
	"goat_horn": v1_19, "echo_shard": v1_19,
	"wolf_armor": v1_20_5,
	"mace":       v1_21, "wind_charge": v1_21,
	"ice_ball": v26_4, "icicle": v26_4,
}

func nameMin(n string) int32 {
	if v, ok := added[n]; ok {
		return v
	}
	switch {
	case strings.HasSuffix(n, "shulker_box"):
		return v1_11
	case strings.HasSuffix(n, "_spear"):
		return v1_2111
	case strings.HasPrefix(n, "copper_"):
		return v1_21_9
	case strings.HasPrefix(n, "netherite_") || strings.HasPrefix(n, "crimson_") || strings.HasPrefix(n, "warped_"):
		return v1_16
	case strings.HasSuffix(n, "_bed") && n != "red_bed":
		return v1_12
	case strings.HasSuffix(n, "_concrete") || strings.HasSuffix(n, "_concrete_powder") ||
		strings.HasSuffix(n, "_glazed_terracotta"):
		return v1_12
	case since13[n]:
		return v1_13
	case strings.HasSuffix(n, "_banner") || strings.Contains(n, "red_sandstone") || newerWood(n):
		return v1_8
	}
	return ancient
}

// newerWood reports the doors, fences and gates of the woods that 1.7 only has
// in oak.
func newerWood(n string) bool {
	for _, wood := range []string{"spruce", "birch", "jungle", "acacia", "dark_oak"} {
		if kind, ok := strings.CutPrefix(n, wood+"_"); ok {
			return kind == "door" || kind == "fence" || kind == "fence_gate"
		}
	}
	return false
}

// EffectMin is the protocol that introduced an effect.
func EffectMin(name string) int32 {
	switch name {
	case "levitation", "glowing", "luck", "unluck":
		return v1_9
	case "slow_falling", "conduit_power", "dolphins_grace":
		return v1_13
	case "bad_omen", "hero_of_the_village":
		return v1_14
	case "darkness":
		return v1_19
	case "wind_charged", "weaving", "oozing", "infested":
		return v1_21
	case "freezing":
		return v26_4
	}
	return ancient
}

// EnchantMin is the protocol that introduced an enchantment.
func EnchantMin(name string) int32 {
	switch strings.TrimPrefix(name, "minecraft:") {
	case "depth_strider":
		return v1_8
	case "frost_walker", "mending":
		return v1_9
	case "binding_curse", "vanishing_curse", "sweeping":
		return v1_11
	case "impaling", "riptide", "loyalty", "channeling":
		return v1_13
	case "multishot", "piercing", "quick_charge":
		return v1_14
	case "soul_speed":
		return v1_16
	case "swift_sneak":
		return v1_19
	case "density", "breach", "wind_burst":
		return v1_21
	case "lunge":
		return v1_2111
	}
	return ancient
}

// MinVersion is the protocol that introduced the newest thing in the stack
// (§28).
func MinVersion(it protocol.ItemStack) int32 {
	if it.Empty() {
		return ancient
	}
	v := nameMin(Name(it))
	for _, e := range it.Enchants {
		v = max(v, EnchantMin(e.ID))
	}
	for _, e := range PotionEffects(it) {
		v = max(v, EffectMin(e.Name))
	}
	if it.Charged != nil {
		v = max(v, MinVersion(*it.Charged))
	}
	return v
}

// LoadoutVersion is the oldest protocol that has all the inventories.
func LoadoutVersion(invs ...[]protocol.ItemStack) int32 {
	v := ancient
	for _, inv := range invs {
		for _, it := range inv {
			v = max(v, MinVersion(it))
		}
	}
	return v
}
