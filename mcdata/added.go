package mcdata

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/json"
	"strings"
)

//go:generate go run ./gen $REPORTS

// The items the tables of the codecs lack, made by ./gen from the data
// generator of every release. Block items of newer blocks are in newer.json.gz.
//
//go:embed items.json.gz
var addedRaw []byte

// The file format, shared with the generator.
type (
	Added struct {
		Items []AddedItem // in ID order, append only
		IDs   map[int32]map[string]int32
	}
	AddedItem struct {
		Name  string
		Since int32 // protocol that introduced it
		Max   int   // stack size
	}
)

var (
	added     Added
	addedByID = map[int32]string{}
)

// loadAdded appends the items and declares what older versions are shown; init
// calls it after loadNewer.
func loadAdded() {
	z, err := gzip.NewReader(bytes.NewReader(addedRaw))
	if err != nil {
		return // being generated
	}
	if err := json.NewDecoder(z).Decode(&added); err != nil {
		panic(err)
	}
	base := ExtBase + int32(len(extItems)+len(newer.Items))
	for i, it := range added.Items {
		// A later list of blocks may have taken the name.
		if _, taken := registries["item"][it.Name]; taken {
			continue
		}
		id := base + int32(i)
		registries["item"][it.Name], addedByID[id] = id, it.Name
		stacks[it.Name] = it.Max
		Introduce(it.Since, Step{Items: map[string]string{it.Name: lookalike(it.Name)}})
	}
}

// renamed maps the former names of content to the ones it has now.
var renamed = map[string]string{
	"grass": "short_grass", "grass_path": "dirt_path", "chain": "iron_chain", "scute": "turtle_scute",
	"sign": "oak_sign", "wall_sign": "oak_wall_sign", "zombie_pigman_spawn_egg": "zombified_piglin_spawn_egg",
	"rose_red": "red_dye", "cactus_green": "green_dye", "dandelion_yellow": "yellow_dye",
}

// Current is the name content has in the newest release: name itself unless it
// was renamed. A "minecraft:" prefix is dropped.
func Current(name string) string {
	name = trim(name)
	if n, ok := renamed[name]; ok {
		return n
	}
	if s, ok := strings.CutPrefix(name, "pottery_shard_"); ok {
		return s + "_pottery_sherd"
	}
	return name
}

// rename gives the generated data the current names.
func rename() {
	for i := range blocks {
		if n := Current(blocks[i].Name); n != blocks[i].Name {
			delete(blockByID, blocks[i].Name)
			blocks[i].Name, blockByID[n] = n, i
		}
	}
	for old, n := range renamed {
		if id, ok := registries["item"][old]; ok {
			delete(registries["item"], old)
			registries["item"][n] = id
		}
		if s, ok := stacks[old]; ok {
			stacks[n] = s
		}
	}
}

// likeSuffix is the stand-in of a family of items, by the end of the name.
var likeSuffix = []struct{ suffix, as string }{
	{"_harness", "saddle"}, {"_smithing_template", "paper"}, {"_banner_pattern", "paper"},
	{"_pottery_sherd", "brick"}, {"_map", "map"}, {"_bundle", "bundle"},
}

// like is the stand-in of single items: something older that looks or works
// alike.
var like = map[string]string{
	"recovery_compass": "compass", "disc_fragment_5": "flint", "brush": "stick", "resin_brick": "brick",
	"armadillo_scute": "turtle_scute", "breeze_rod": "blaze_rod", "ominous_bottle": "glass_bottle",
	"trial_key": "tripwire_hook", "ominous_trial_key": "tripwire_hook", "pitcher_pod": "wheat_seeds",
	"torchflower_seeds": "wheat_seeds", "copper_nugget": "iron_nugget", "blue_egg": "egg", "brown_egg": "egg",
	"tadpole_bucket": "cod_bucket", "sulfur_cube_bucket": "cod_bucket",
	"oak_chest_boat": "oak_boat", "mangrove_boat": "oak_boat", "bamboo_raft": "oak_boat",
	"cherry_boat": "birch_boat", "pale_oak_boat": "birch_boat", "poplar_boat": "birch_boat",
	"copper_horse_armor": "leather_horse_armor", "netherite_horse_armor": "diamond_horse_armor",
	"copper_nautilus_armor": "leather_horse_armor", "iron_nautilus_armor": "iron_horse_armor",
	"golden_nautilus_armor": "golden_horse_armor", "diamond_nautilus_armor": "diamond_horse_armor",
	"netherite_nautilus_armor": "diamond_horse_armor",
}

// eggs are the mobs whose egg stands for the egg of a newer one.
var eggs = map[string]string{
	"allay": "vex", "armadillo": "rabbit", "bogged": "skeleton", "breeze": "blaze", "camel": "llama",
	"camel_husk": "husk", "copper_golem": "villager", "creaking": "enderman", "ender_dragon": "enderman",
	"frog": "slime", "frostbite": "stray", "happy_ghast": "ghast", "iron_golem": "villager",
	"nautilus": "squid", "parched": "skeleton", "sniffer": "turtle", "snow_golem": "villager",
	"sulfur_cube": "slime", "tadpole": "cod", "warden": "wither_skeleton", "wither": "wither_skeleton",
	"zombie_nautilus": "drowned",
}

// lookalike is what a version without name is shown; "" for nothing.
func lookalike(name string) string {
	if as, ok := like[name]; ok {
		return as
	}
	if mob, ok := strings.CutSuffix(name, "_spawn_egg"); ok && eggs[mob] != "" {
		return eggs[mob] + "_spawn_egg"
	}
	switch {
	case strings.HasPrefix(name, "music_disc_"):
		return "music_disc_cat"
	case strings.HasSuffix(name, "_chest_boat"), strings.HasSuffix(name, "_chest_raft"):
		return "oak_chest_boat"
	case strings.HasSuffix(name, "_cushion"):
		return strings.TrimSuffix(name, "_cushion") + "_carpet"
	}
	for _, f := range likeSuffix {
		if strings.HasSuffix(name, f.suffix) {
			return f.as
		}
	}
	return ""
}

// formerly are the names a release before until knows content by.
var formerly = []struct {
	until     int32
	name, old string
}{
	{765, "short_grass", "grass"},  // 1.20.3
	{766, "turtle_scute", "scute"}, // 1.20.5
	{773, "iron_chain", "chain"},   // 1.21.9
}

// Former is the name a client of protocol knows name by, without "minecraft:".
// It is Current the other way round, for names written as text.
func Former(protocol int32, name string) string {
	name = Current(name)
	for _, f := range formerly {
		if f.name == name && protocol < f.until {
			return f.old
		}
	}
	return name
}
