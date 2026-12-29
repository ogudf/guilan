package containers

// Armor trims, the loom and the cartography table.

import (
	"maps"
	"slices"
	"strings"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

// Item tags, in the format of 1.17-1.20.4: codecs send Extra as it is.
const (
	trimTag        = "Trim"
	blockEntityTag = "BlockEntityTag"
	scaleTag       = "map_scale" // server side: the guilan keeps no map data
	lockedTag      = "map_locked"
)

// trimProtocol is 1.20, the first that draws trims.
const trimProtocol = 763

// trimMaterials names the material each item gives a trim.
var trimMaterials = map[string]string{"quartz": "quartz", "iron_ingot": "iron", "netherite_ingot": "netherite",
	"redstone": "redstone", "copper_ingot": "copper", "gold_ingot": "gold", "emerald": "emerald", "diamond": "diamond",
	"lapis_lazuli": "lapis", "amethyst_shard": "amethyst"}

// trimPatterns need no smithing template: the guilan has no such items.
var trimPatterns = []string{"sentry", "vex", "wild", "coast", "dune", "wayfinder", "raiser", "shaper", "host",
	"ward", "silence", "tide", "snout", "rib", "eye", "spire", "bolt", "flow"}

func trimmable(name string) bool {
	for _, s := range []string{"_helmet", "_chestplate", "_leggings", "_boots"} {
		if strings.HasSuffix(name, s) {
			return true
		}
	}
	return false
}

// with copies the tags, which stacks share, and sets one.
func with(tags protocol.Compound, key string, value any) protocol.Compound {
	out := maps.Clone(tags)
	if out == nil {
		out = protocol.Compound{}
	}
	out[key] = value
	return out
}

// trimmed is the armor with the trim; empty if that changes nothing.
func trimmed(armor protocol.ItemStack, material, pattern string) protocol.ItemStack {
	m := trimMaterials[material]
	if m == "" || !slices.Contains(trimPatterns, pattern) || !trimmable(mcdata.ItemName(armor.ID)) {
		return protocol.ItemStack{}
	}
	trim := protocol.Compound{"material": "minecraft:" + m, "pattern": "minecraft:" + pattern}
	if old, ok := armor.Extra[trimTag].(protocol.Compound); ok && maps.Equal(old, trim) {
		return protocol.ItemStack{}
	}
	armor.Count, armor.Extra = 1, with(armor.Extra, trimTag, trim)
	return armor
}

// chart is what the cartography table makes of a map.
func chart(m, with2 protocol.ItemStack) protocol.ItemStack {
	if m.Empty() || with2.Empty() || mcdata.ItemName(m.ID) != "filled_map" {
		return protocol.ItemStack{}
	}
	scale, _ := m.Extra[scaleTag].(int8)
	locked := m.Extra[lockedTag] != nil
	out := m
	out.Count = 1
	switch mcdata.ItemName(with2.ID) {
	case "paper":
		if locked || scale >= 4 {
			return protocol.ItemStack{}
		}
		out.Extra = with(m.Extra, scaleTag, scale+1)
	case "map":
		out.Count = 2
	case "glass_pane":
		if locked {
			return protocol.ItemStack{}
		}
		out.Extra = with(m.Extra, lockedTag, int8(1))
	default:
		return protocol.ItemStack{}
	}
	return out
}

// loomPatterns are the banner patterns that need no item, by their codes.
var loomPatterns = strings.Fields("bl br tl tr bs ts ls rs cs ms drs dls ss cr sc bt tt bts tts ld rud lud rd " +
	"vh vhr hh hhb mc mr bo gra gru")

// bannerItems are the pattern items and what each one allows.
var bannerItems = map[string]string{"flower_banner_pattern": "flo", "creeper_banner_pattern": "cre",
	"skull_banner_pattern": "sku", "mojang_banner_pattern": "moj", "globe_banner_pattern": "glb",
	"piglin_banner_pattern": "pig"}

// maxPatterns is how many the loom puts on one banner.
const maxPatterns = 6

func isBanner(name string) bool {
	c, ok := strings.CutSuffix(name, "_banner")
	return ok && slices.Contains(colors, c)
}

// dyeColor is the color number of a dye, -1 if it is not one.
func dyeColor(name string) int {
	c, ok := strings.CutSuffix(name, "_dye")
	if !ok {
		return -1
	}
	return slices.Index(colors, c)
}

func patterns(tags protocol.Compound) []any {
	be, _ := tags[blockEntityTag].(protocol.Compound)
	l, _ := be["Patterns"].([]any)
	return l
}

// withPattern returns the tags of a banner with one more pattern on top.
func withPattern(tags protocol.Compound, pattern string, color int) protocol.Compound {
	be, _ := tags[blockEntityTag].(protocol.Compound)
	l := append(slices.Clone(patterns(tags)), protocol.Compound{"Pattern": pattern, "Color": int32(color)})
	return with(tags, blockEntityTag, with(be, "Patterns", l))
}

// weaves are the patterns the loom offers now.
func (s *station) weaves() []string {
	banner, dye, item := s.items[slotBanner], s.items[slotDye], s.items[slotPattern]
	if banner.Empty() || dye.Empty() || len(patterns(banner.Extra)) >= maxPatterns {
		return nil
	}
	if !item.Empty() {
		if p := bannerItems[mcdata.ItemName(item.ID)]; p != "" {
			return []string{p}
		}
		return nil
	}
	return loomPatterns
}

// previewColor is the dye on the loom.
func (s *station) previewColor() int { return max(0, dyeColor(mcdata.ItemName(s.items[slotDye].ID))) }

// weave is the result of the loom. A pattern item chooses by itself and is kept.
func (s *station) weave() (out protocol.ItemStack, cost [maxSlots]int8) {
	opts := s.weaves()
	choice := s.choice
	if len(opts) == 1 {
		choice = opts[0]
	}
	if !slices.Contains(opts, choice) {
		return
	}
	out = s.items[slotBanner]
	out.Count, out.Extra = 1, withPattern(out.Extra, choice, s.previewColor())
	cost[slotBanner], cost[slotDye] = 1, 1
	return
}
