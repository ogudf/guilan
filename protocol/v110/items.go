package v110

import (
	"encoding/json"
	"maps"
	"strings"
	"unicode/utf8"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
)

// enchants are the enchantment numbers up to 1.12.
func enchants() map[string]int16 {
	return map[string]int16{
		"protection": 0, "fire_protection": 1, "feather_falling": 2, "blast_protection": 3, "projectile_protection": 4,
		"respiration": 5, "aqua_affinity": 6, "thorns": 7, "depth_strider": 8, "frost_walker": 9, "binding_curse": 10,
		"sharpness": 16, "smite": 17, "bane_of_arthropods": 18, "knockback": 19, "fire_aspect": 20, "looting": 21,
		"sweeping": 22, "efficiency": 32, "silk_touch": 33, "unbreaking": 34, "fortune": 35, "power": 48, "punch": 49,
		"flame": 50, "infinity": 51, "luck_of_the_sea": 61, "lure": 62, "mending": 70, "vanishing_curse": 71,
	}
}

// jsonText is a component with hover events in the form before 1.16.
func jsonText(t p.Text) string {
	s := t.JSON()
	if !strings.Contains(s, `"contents"`) {
		return s
	}
	var v any
	if json.Unmarshal([]byte(s), &v) != nil {
		return s
	}
	var walk func(any)
	walk = func(v any) {
		switch x := v.(type) {
		case []any:
			for _, e := range x {
				walk(e)
			}
		case map[string]any:
			if h, ok := x["hoverEvent"].(map[string]any); ok {
				h["value"] = h["contents"]
				delete(h, "contents")
			}
			for _, e := range x {
				walk(e)
			}
		}
	}
	walk(v)
	b, _ := json.Marshal(v)
	return string(b)
}

// lastColor is the formatting in force at the end of s.
func lastColor(s string) string {
	codes := ""
	for i, r := range s {
		if r != '§' || i+2 >= len(s) {
			continue
		}
		c := s[i+2 : i+3]
		if strings.Contains("klmno", c) {
			codes += "§" + c
		} else {
			codes = "§" + c
		}
	}
	return codes
}

// cut splits s after at most n characters, never inside a color code.
func cut(s string, n int) (head, tail string) {
	i := 0
	for count := 0; i < len(s); count++ {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == '§' && i+size < len(s) {
			if count+2 > n {
				break
			}
			_, next := utf8.DecodeRuneInString(s[i+size:])
			size += next
			count++
		} else if count+1 > n {
			break
		}
		i += size
	}
	return s[:i], s[i:]
}

// short writes a text with color codes for a field of at most n characters.
// One that does not fit, such as a gradient, keeps only its first color.
func short(t p.Text, n int) string {
	s := t.Legacy()
	if utf8.RuneCountInString(s) > n {
		plain := t.Plain()
		first := ""
		if i := strings.Index(s, "§"); i >= 0 {
			_, size := utf8.DecodeRuneInString(s[i+len("§"):])
			first = s[i : i+len("§")+size]
		}
		s = first + plain
	}
	s, _ = cut(s, n)
	return s
}

// affixes spreads a team prefix over the 16 characters of the prefix and of
// the suffix, which clients show around the entry.
func affixes(prefix, suffix p.Text) (string, string) {
	if suffix.Plain() != "" {
		return short(prefix, 16), short(suffix, 16)
	}
	s := prefix.Legacy()
	head, tail := cut(s, 16)
	if tail == "" {
		return head, ""
	}
	rest := lastColor(head) + tail
	if _, lost := cut(rest, 16); lost != "" { // too many codes: one color
		s = short(prefix, 30)
		head, tail = cut(s, 16)
		rest = lastColor(head) + tail
	}
	rest, _ = cut(rest, 16)
	return head, rest
}

// itemTag builds the NBT of a stack as read before 1.13, nil if it has none.
func itemTag(c *Codec, s p.ItemStack) p.Compound {
	tag := p.Compound{}
	extra := s.Extra
	if c.rel.Protocol < 393 {
		extra = p.LegacyBannerColors(extra)
	}
	for k, v := range extra {
		tag[k] = v
	}
	display := p.Compound{}
	if s.Name != nil {
		display["Name"] = "§r" + s.Name.Legacy()
	}
	if len(s.Lore) > 0 {
		var l []any
		for _, t := range s.Lore {
			l = append(l, "§r"+t.Legacy())
		}
		display["Lore"] = l
	}
	if s.Color != nil {
		display["color"] = *s.Color
	}
	if len(display) > 0 {
		tag["display"] = display
	}
	var l []any
	for _, e := range s.Enchants {
		name := mcdata.Show(mcdata.EnchantContent, c.rel.Protocol, strings.TrimPrefix(e.ID, "minecraft:"))
		if id, ok := c.rel.d.Enchants[name]; ok {
			l = append(l, p.Compound{"id": id, "lvl": e.Level})
		}
	}
	if len(l) > 0 {
		tag["ench"] = l
	} else if s.Glint || len(s.Enchants) > 0 {
		tag["ench"] = []any{}
	}
	if s.Unbreakable {
		tag["Unbreakable"] = int8(1)
	}
	if s.HideFlags != 0 {
		tag["HideFlags"] = s.HideFlags
	}
	if s.Tag != "" {
		tag[p.TagKey] = s.Tag
	}
	hideEnchants(c, s, tag)
	if len(tag) == 0 {
		return nil
	}
	return tag
}

func writeSlot(c *Codec, w *p.Writer, s p.ItemStack) {
	if !s.Empty() && writeEgg(c, w, s) {
		return
	}
	id, damage := c.Item(s.ID)
	if s.Empty() || id == 0 {
		w.I16(-1)
		return
	}
	// An item with no form of its own here is named, and marked so it comes
	// back as what it is.
	var mark p.Compound
	if c.itemOwner(id, damage) != mcdata.ItemName(s.ID) {
		s, mark = Disguise(s, id)
	}
	if s.Damage != 0 {
		damage = int16(s.Damage)
	}
	w.I16(int16(id))
	w.I8(s.Count)
	w.I16(damage)
	tag := c.rel.d.ItemTag(c, s)
	if mark != nil {
		if tag == nil {
			tag = p.Compound{}
		}
		maps.Copy(tag, mark)
	}
	w.NBT(FormerContents(c.rel.Protocol, tag))
}

// maxTag bounds the server side tag a client may send back.
const maxTag = 64

// readSlot decodes a client supplied item, keeping only the fields
// the server might compare.
func readSlot(c *Codec, r *p.Reader) p.ItemStack {
	id := r.I16()
	if id < 0 {
		return p.ItemStack{}
	}
	s := p.ItemStack{Count: r.I8()}
	damage := r.I16()
	t := r.NBT()
	back := c.rel.d.Tables.ItemBack
	// The damage picks the item, or is the wear of a tool.
	if v, ok := eggItem(c, id, t); ok {
		s.ID = v
	} else if v, ok := back[int32(id)<<4|int32(damage)]; ok && damage >= 0 && damage < 16 && !wears(back, id) {
		s.ID = v
	} else if v, ok := back[int32(id)<<4]; ok {
		s.ID, s.Damage = v, int32(damage)
	} else {
		return p.ItemStack{}
	}
	if id == bedItem && damage == 0 && c.rel.Protocol < coloredBeds {
		s.ID = itemIDs()["red_bed"]
	}
	if v, ok := t[p.TagKey].(string); ok && len(v) <= maxTag {
		s.Tag = v
	}
	if v, ok := t["Unbreakable"].(int8); ok {
		s.Unbreakable = v != 0
	}
	if c.rel.Protocol < 393 {
		s.Extra = p.ClientTags(p.LegacyBannerColors(t))
	} else {
		s.Extra = p.ClientTags(t)
	}
	list, _ := t["ench"].([]any)
	for _, x := range list[:min(len(list), 32)] {
		e, _ := x.(p.Compound)
		n, ok := e["id"].(int16)
		lvl, _ := e["lvl"].(int16)
		if name := enchantName(c.rel.d.Enchants, n); ok && name != "" {
			s.Enchants = append(s.Enchants, p.Enchant{ID: name, Level: lvl})
		}
	}
	if d, ok := t["display"].(p.Compound); ok {
		if v, ok := d["color"].(int32); ok {
			s.Color = &v
		}
		if n, ok := d["Name"].(string); ok && len(n) < 2048 {
			name := p.T(strings.TrimPrefix(n, "§r"))
			s.Name = &name
		}
	}
	return Unhide(Unmask(s, t, int32(id), func(real int32) int32 {
		// Of a tool the wire damage is its wear.
		if _, own := c.Item(real); mcdata.MaxStack(real) == 1 && damage != own {
			return int32(damage)
		}
		return 0
	}), t)
}

// wears reports the items whose damage is wear and not a variant: the tools,
// weapons and armor. Beds do not stack either, but their damage is the color.
func wears(back map[int32]int32, id int16) bool {
	v, ok := back[int32(id)<<4]
	return ok && mcdata.MaxStack(v) == 1 && id != bedItem
}

func enchantName(table map[string]int16, id int16) string {
	for name, v := range table {
		if v == id {
			return name
		}
	}
	return ""
}
