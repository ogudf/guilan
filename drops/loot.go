package drops

import (
	"strings"

	"github.com/ogudf/guilan/items"
	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

// becomes lists blocks that drop something other than themselves ("" nothing).
var becomes = map[string]string{
	"stone": "cobblestone", "deepslate": "cobbled_deepslate", "grass_block": "dirt", "podzol": "dirt", "mycelium": "dirt",
	"farmland": "dirt", "dirt_path": "dirt", "coal_ore": "coal", "iron_ore": "raw_iron", "copper_ore": "raw_copper",
	"gold_ore": "raw_gold", "diamond_ore": "diamond", "emerald_ore": "emerald", "lapis_ore": "lapis_lazuli",
	"redstone_ore": "redstone", "nether_gold_ore": "gold_nugget", "nether_quartz_ore": "quartz", "clay": "clay_ball",
	"glowstone": "glowstone_dust", "redstone_wire": "redstone", "tripwire": "string", "cobweb": "string",
	"wheat": "wheat", "carrots": "carrot", "potatoes": "potato", "beetroots": "beetroot", "cocoa": "cocoa_beans",
	"snow": "snowball", "snow_block": "snow_block", "sweet_berry_bush": "sweet_berries",
	"glass": "", "glass_pane": "", "ice": "", "packed_ice": "", "blue_ice": "", "fire": "", "soul_fire": "",
	"water": "", "lava": "", "spawner": "", "budding_amethyst": "", "bookshelf": "book",
}

// Loot is what breaking a block with the tool yields.
func Loot(state uint16, tool protocol.ItemStack) []protocol.ItemStack {
	if !items.Harvests(state, tool) {
		return nil
	}
	block := mcdata.BlockName(state)
	name, count := block, 1
	silk := items.Level(tool, "silk_touch") > 0
	if to, ok := becomes[strings.TrimPrefix(block, "deepslate_")]; ok && !silk {
		name = to
	} else if to, ok := becomes[block]; ok && !silk {
		name = to
	}
	switch {
	case silk:
	case strings.HasSuffix(block, "_stained_glass"), strings.HasSuffix(block, "_stained_glass_pane"), strings.HasSuffix(block, "_leaves"):
		return nil
	}
	switch name {
	case "book":
		count = 3
	case "clay_ball":
		count = 4
	}
	if strings.HasSuffix(block, "_slab") && mcdata.Property(state, "type") == "double" {
		count = 2
	}
	// The second half of doors and beds gives nothing.
	if mcdata.Property(state, "half") == "upper" && strings.HasSuffix(block, "_door") || mcdata.Property(state, "part") == "head" {
		return nil
	}
	id := mcdata.ItemID(name)
	if id == 0 { // wall torches, wall signs, wall banners...
		id = mcdata.ItemID(strings.Replace(name, "wall_", "", 1))
	}
	if id == 0 {
		return nil
	}
	return []protocol.ItemStack{protocol.Stack(id, count)}
}
