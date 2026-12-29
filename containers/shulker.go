package containers

// A shulker box item keeps its contents in the BlockEntityTag of the vanilla
// format up to 1.20.4, so that clients of that age list them in the tooltip.

import (
	"encoding/json"
	"maps"
	"strings"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

func isShulker(name string) bool { return strings.HasSuffix(name, "shulker_box") }

// boxed reports that the container refuses the item: a box holds no box.
func boxed(container string, it protocol.ItemStack) bool {
	return isShulker(container) && !it.Empty() && isShulker(mcdata.ItemName(it.ID))
}

// DropsItself reports a block whose item this package drops when broken, so
// that package drops must not.
func DropsItself(state uint16) bool { return isShulker(mcdata.BlockName(state)) }

// packBox is the item of a shulker box block.
func packBox(b *block) protocol.ItemStack {
	it := b.box
	if it.Empty() {
		it = protocol.Stack(mcdata.ItemID(b.name), 1)
	}
	it.Count = 1
	var list []any
	for i, s := range b.items {
		if !s.Empty() {
			e := encodeItem(s)
			e["Slot"] = int8(i)
			list = append(list, e)
		}
	}
	if list != nil {
		it.Extra = with(it.Extra, blockEntityTag, protocol.Compound{"Items": list})
	}
	return it
}

// unpackBox fills a placed box from its item.
func unpackBox(it protocol.ItemStack, b *block) {
	be, _ := it.Extra[blockEntityTag].(protocol.Compound)
	list, _ := be["Items"].([]any)
	for _, v := range list {
		e, _ := v.(protocol.Compound)
		slot, ok := e["Slot"].(int8)
		if s := decodeItem(e); ok && slot >= 0 && int(slot) < len(b.items) && !boxed(b.name, s) {
			b.items[slot] = s
		}
	}
	it.Count = 1
	it.Extra = maps.Clone(it.Extra)
	delete(it.Extra, blockEntityTag)
	if len(it.Extra) == 0 {
		it.Extra = nil
	}
	b.box = it
}

// Keys of an item tag that are fields of protocol.ItemStack.
var fieldTags = []string{"display", "Enchantments", "Damage", "Unbreakable", "HideFlags", protocol.TagKey,
	"guilanInstrument", "guilanGlint", "ChargedProjectiles", "Charged"}

func encodeItem(s protocol.ItemStack) protocol.Compound {
	tag := maps.Clone(s.Extra)
	if tag == nil {
		tag = protocol.Compound{}
	}
	display := protocol.Compound{}
	if s.Name != nil {
		display["Name"] = s.Name.JSON()
	}
	if len(s.Lore) > 0 {
		l := make([]any, len(s.Lore))
		for i, t := range s.Lore {
			l[i] = t.JSON()
		}
		display["Lore"] = l
	}
	if s.Color != nil {
		display["color"] = *s.Color
	}
	if len(display) > 0 {
		tag["display"] = display
	}
	if len(s.Enchants) > 0 {
		l := make([]any, len(s.Enchants))
		for i, e := range s.Enchants {
			l[i] = protocol.Compound{"id": e.ID, "lvl": e.Level}
		}
		tag["Enchantments"] = l
	}
	if s.Damage != 0 {
		tag["Damage"] = s.Damage
	}
	if s.Unbreakable {
		tag["Unbreakable"] = int8(1)
	}
	if s.HideFlags != 0 {
		tag["HideFlags"] = s.HideFlags
	}
	if s.Tag != "" {
		tag[protocol.TagKey] = s.Tag
	}
	if s.Instrument != "" {
		tag["guilanInstrument"] = s.Instrument
	}
	if s.Glint {
		tag["guilanGlint"] = int8(1)
	}
	if s.Charged != nil {
		tag["ChargedProjectiles"] = []any{encodeItem(*s.Charged)}
		tag["Charged"] = int8(1)
	}
	e := protocol.Compound{"id": "minecraft:" + mcdata.ItemName(s.ID), "Count": s.Count}
	if len(tag) > 0 {
		e["tag"] = tag
	}
	return e
}

func decodeItem(e protocol.Compound) protocol.ItemStack {
	name, _ := e["id"].(string)
	id := itemNamed()[strings.TrimPrefix(name, "minecraft:")]
	n, _ := e["Count"].(int8)
	if id == 0 || n <= 0 {
		return protocol.ItemStack{}
	}
	s := protocol.ItemStack{ID: id, Count: n}
	tag, _ := e["tag"].(protocol.Compound)
	display, _ := tag["display"].(protocol.Compound)
	if j, ok := display["Name"].(string); ok {
		t := decodeText(j)
		s.Name = &t
	}
	lore, _ := display["Lore"].([]any)
	for _, v := range lore {
		j, _ := v.(string)
		s.Lore = append(s.Lore, decodeText(j))
	}
	if c, ok := display["color"].(int32); ok {
		s.Color = &c
	}
	enchants, _ := tag["Enchantments"].([]any)
	for _, v := range enchants {
		c, _ := v.(protocol.Compound)
		id, _ := c["id"].(string)
		if lvl, ok := c["lvl"].(int16); ok && id != "" {
			s.Enchants = append(s.Enchants, protocol.Enchant{ID: id, Level: lvl})
		}
	}
	s.Damage, _ = tag["Damage"].(int32)
	s.Unbreakable = tag["Unbreakable"] != nil
	s.HideFlags, _ = tag["HideFlags"].(int32)
	s.Tag, _ = tag[protocol.TagKey].(string)
	s.Instrument, _ = tag["guilanInstrument"].(string)
	s.Glint = tag["guilanGlint"] != nil
	if l, ok := tag["ChargedProjectiles"].([]any); ok && len(l) > 0 {
		c, _ := l[0].(protocol.Compound)
		if t, _ := c["tag"].(protocol.Compound); t["ChargedProjectiles"] == nil { // no nesting
			if charged := decodeItem(c); !charged.Empty() {
				s.Charged = &charged
			}
		}
	}
	extra := maps.Clone(tag)
	for _, k := range fieldTags {
		delete(extra, k)
	}
	if len(extra) > 0 {
		s.Extra = extra
	}
	return s
}

func decodeText(j string) (t protocol.Text) {
	var italic struct {
		Italic *bool `json:"italic"`
	}
	if json.Unmarshal([]byte(j), &t) != nil || json.Unmarshal([]byte(j), &italic) != nil {
		return protocol.T(j)
	}
	t.NoItalic = italic.Italic != nil && !*italic.Italic
	return t
}
