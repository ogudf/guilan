package mcdata

import (
	"maps"
	"slices"
	"strconv"
	"strings"
)

// Entity types added after 1.17. Append only: the position is the ID, which
// follows EntityIceBall. fallback is the type shown by versions that lack it
// ("" = not shown); health is 0 for entities that are not mobs.
var extEntities = []struct {
	name, fallback string
	w, h           float64
	health         float32
}{
	{"allay", "vex", 0.35, 0.6, 20},
	{"armadillo", "pig", 0.7, 0.65, 12},
	{"bogged", "skeleton", 0.6, 1.99, 16},
	{"breeze", "blaze", 0.6, 1.77, 30},
	{"camel", "llama", 1.7, 2.375, 32},
	{"camel_husk", "llama", 1.7, 2.375, 32},
	{"copper_golem", "snow_golem", 0.49, 0.98, 12},
	{"creaking", "enderman", 0.9, 2.7, 1},
	{"frog", "rabbit", 0.5, 0.5, 10},
	{"happy_ghast", "ghast", 4, 4, 20},
	{"mannequin", "armor_stand", 0.6, 1.8, 20},
	{"nautilus", "squid", 0.875, 0.95, 15},
	{"parched", "skeleton", 0.6, 1.99, 16},
	{"sniffer", "cow", 1.9, 1.75, 14},
	{"sulfur_cube", "slime", 0.98, 0.98, 8},
	{"tadpole", "cod", 0.4, 0.3, 6},
	{"warden", "iron_golem", 0.9, 2.9, 500},
	{"zombie_nautilus", "squid", 0.875, 0.95, 15},

	{"block_display", "", 0, 0, 0},
	{"item_display", "", 0, 0, 0},
	{"text_display", "", 0, 0, 0},
	{"interaction", "", 1, 1, 0},
	{"ominous_item_spawner", "", 0.25, 0.25, 0},
	{"cushion", "", 0.5, 0.5, 0},
	{"frostbite", "", 0.25, 0.25, 0},
	{"splash_potion", "potion", 0.25, 0.25, 0},
	{"lingering_potion", "potion", 0.25, 0.25, 0},
	{"chest_boat", "boat", 1.375, 0.5625, 0},
	{"acacia_boat", "boat", 1.375, 0.5625, 0},
	{"acacia_chest_boat", "chest_boat", 1.375, 0.5625, 0},
	{"bamboo_raft", "boat", 1.375, 0.5625, 0},
	{"bamboo_chest_raft", "chest_boat", 1.375, 0.5625, 0},
	{"birch_boat", "boat", 1.375, 0.5625, 0},
	{"birch_chest_boat", "chest_boat", 1.375, 0.5625, 0},
	{"cherry_boat", "boat", 1.375, 0.5625, 0},
	{"cherry_chest_boat", "chest_boat", 1.375, 0.5625, 0},
	{"dark_oak_boat", "boat", 1.375, 0.5625, 0},
	{"dark_oak_chest_boat", "chest_boat", 1.375, 0.5625, 0},
	{"jungle_boat", "boat", 1.375, 0.5625, 0},
	{"jungle_chest_boat", "chest_boat", 1.375, 0.5625, 0},
	{"mangrove_boat", "boat", 1.375, 0.5625, 0},
	{"mangrove_chest_boat", "chest_boat", 1.375, 0.5625, 0},
	{"oak_boat", "boat", 1.375, 0.5625, 0},
	{"oak_chest_boat", "chest_boat", 1.375, 0.5625, 0},
	{"pale_oak_boat", "boat", 1.375, 0.5625, 0},
	{"pale_oak_chest_boat", "chest_boat", 1.375, 0.5625, 0},
	{"poplar_boat", "boat", 1.375, 0.5625, 0},
	{"poplar_chest_boat", "chest_boat", 1.375, 0.5625, 0},
}

// Stand-ins for the 1.17 (and first extended) types older versions lack.
var oldFallback = map[string]string{
	"wind_charge": "snowball", "breeze_wind_charge": "snowball", "ice_ball": "snowball", "frostbite": "snowball",
	"chest_minecart": "minecart", "command_block_minecart": "minecart", "furnace_minecart": "minecart",
	"hopper_minecart": "minecart", "spawner_minecart": "minecart", "tnt_minecart": "minecart",
	"axolotl": "cod", "glow_squid": "squid", "goat": "sheep", "glow_item_frame": "item_frame",
	"hoglin": "pig", "zoglin": "pig", "strider": "pig", "piglin": "zombified_piglin", "piglin_brute": "piglin",
	"bee": "bat", "cat": "ocelot", "fox": "wolf", "panda": "polar_bear", "pillager": "vindicator",
	"ravager": "cow", "trader_llama": "llama", "wandering_trader": "villager",
}

// Health of the 1.17 mobs, as "name health" pairs.
const mobHealth = "armor_stand 20 axolotl 14 bat 6 bee 10 blaze 20 cat 10 cave_spider 12 chicken 4 cod 3 cow 10 creeper 20 " +
	"dolphin 10 donkey 26 drowned 20 elder_guardian 80 ender_dragon 200 enderman 40 endermite 8 evoker 24 fox 10 ghast 10 " +
	"giant 100 glow_squid 10 goat 10 guardian 30 hoglin 40 horse 26 husk 20 illusioner 32 iron_golem 100 llama 26 " +
	"magma_cube 16 mooshroom 10 mule 26 ocelot 10 panda 20 parrot 6 phantom 20 pig 10 piglin 16 piglin_brute 50 pillager 24 " +
	"polar_bear 30 pufferfish 3 rabbit 3 ravager 100 salmon 3 sheep 8 shulker 30 silverfish 8 skeleton 20 " +
	"skeleton_horse 15 slime 16 snow_golem 4 spider 16 squid 10 stray 20 strider 20 trader_llama 26 tropical_fish 3 " +
	"turtle 30 vex 14 villager 20 vindicator 24 wandering_trader 20 witch 26 wither 300 wither_skeleton 20 wolf 8 " +
	"zoglin 40 zombie 20 zombie_horse 15 zombie_villager 20 zombified_piglin 20"

var (
	health1_17   = map[string]float32{}
	entityByName map[string]int32
)

// loadEntities registers the newer entity types; init calls it.
func loadEntities() {
	for i, e := range extEntities {
		registries["entity_type"][e.name] = EntityIceBall + 1 + int32(i)
		entities[e.name] = [2]float64{e.w, e.h}
		if e.health > 0 {
			health1_17[e.name] = e.health
		}
		if e.fallback != "" {
			oldFallback[e.name] = e.fallback
		}
	}
	f := strings.Fields(mobHealth)
	for i := 0; i+1 < len(f); i += 2 {
		v, err := strconv.ParseFloat(f[i+1], 32)
		if err != nil {
			panic(err)
		}
		health1_17[f[i]] = float32(v)
	}
}

// LookupEntity is EntityID for external input.
func LookupEntity(name string) (int32, bool) {
	v, ok := registries["entity_type"][trim(name)]
	return v, ok
}

// EntityNames lists every known entity type, sorted.
func EntityNames() []string { return slices.Sorted(maps.Keys(registries["entity_type"])) }

// EntityHealth is the maximum health of a mob (armor stands included); ok is
// false for objects such as arrows and boats.
func EntityHealth(id int32) (health float32, ok bool) {
	health, ok = health1_17[EntityName(id)]
	return health, ok
}

// EntityFallback is the type to show to a version that lacks id.
func EntityFallback(id int32) (int32, bool) {
	n, ok := oldFallback[EntityName(id)]
	if !ok {
		return 0, false
	}
	return LookupEntity(n)
}

// ResolveEntity finds the wire ID of a type, trying its stand-ins until the
// version's table has one. table reports the wire ID of a type.
func ResolveEntity(id int32, table func(int32) (int32, bool)) (int32, bool) {
	for range 4 {
		if wire, ok := table(id); ok {
			return wire, true
		}
		var more bool
		if id, more = EntityFallback(id); !more {
			break
		}
	}
	return 0, false
}
