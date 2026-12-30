package v404

import (
	"encoding/json"
	"maps"
	"strings"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
)

// itemTag turns the NBT of before the flattening into the one of 1.13: the
// name is a component, enchantments go by name and the wear is a tag. Lore
// stays plain strings.
func itemTag(old func(*v110.Codec, p.ItemStack) p.Compound) func(*v110.Codec, p.ItemStack) p.Compound {
	return func(c *v110.Codec, s p.ItemStack) p.Compound {
		tag := old(c, s)
		if tag == nil {
			tag = p.Compound{}
		}
		if s.Name != nil {
			n := *s.Name
			n.NoItalic = true
			tag["display"].(p.Compound)["Name"] = c.Dialect().Text(n)
		}
		delete(tag, "ench")
		var list []any
		for _, e := range s.Enchants {
			name := mcdata.Show(mcdata.EnchantContent, c.Protocol(), strings.TrimPrefix(e.ID, "minecraft:"))
			if _, ok := c.Dialect().Enchants[name]; ok {
				list = append(list, p.Compound{"id": "minecraft:" + name, "lvl": e.Level})
			}
		}
		if len(list) == 0 && (s.Glint || len(s.Enchants) > 0) {
			list = []any{p.Compound{}} // only the glint
		}
		if list != nil {
			tag["Enchantments"] = list
		}
		if s.Damage != 0 {
			tag["Damage"] = s.Damage
		}
		if len(tag) == 0 {
			return nil
		}
		return tag
	}
}

// 1.13 and 1.13.1 send the item as a short, negative if empty; from 1.13.2 on
// it is a flag and a VarInt.
const flagSlot = 404

func writeSlot(c *v110.Codec, w *p.Writer, s p.ItemStack, back map[int32]int32) {
	id, _ := c.Item(s.ID)
	if s.Empty() || id == 0 {
		if c.Protocol() < flagSlot {
			w.I16(-1)
		} else {
			w.Bool(false)
		}
		return
	}
	// An item with no form of its own here is named, and marked so it comes
	// back as what it is.
	var mark p.Compound
	if own, ok := back[id]; !ok || own != s.ID {
		s, mark = v110.Disguise(s, id)
	}
	if c.Protocol() < flagSlot {
		w.I16(int16(id))
	} else {
		w.Bool(true)
		w.VarInt(id)
	}
	w.I8(s.Count)
	tag := c.Dialect().ItemTag(c, s)
	if mark != nil {
		if tag == nil {
			tag = p.Compound{}
		}
		maps.Copy(tag, mark)
	}
	w.NBT(v110.FormerContents(c.Protocol(), tag))
}

// maxTag bounds the server side tag a client may send back.
const maxTag = 64

// readSlot decodes a client supplied item, keeping only the fields the server
// might compare.
func readSlot(c *v110.Codec, r *p.Reader, back map[int32]int32) p.ItemStack {
	var id int32
	if c.Protocol() < flagSlot {
		if id = int32(r.I16()); id < 0 {
			return p.ItemStack{}
		}
	} else {
		if !r.Bool() {
			return p.ItemStack{}
		}
		id = r.VarInt()
	}
	s := p.ItemStack{Count: r.I8()}
	tag := r.NBT()
	var ok bool
	if s.ID, ok = back[id]; !ok {
		return p.ItemStack{}
	}
	if v, ok := tag[p.TagKey].(string); ok && len(v) <= maxTag {
		s.Tag = v
	}
	damage, _ := tag["Damage"].(int32)
	s.Damage = damage
	if v, ok := tag["Unbreakable"].(int8); ok {
		s.Unbreakable = v != 0
	}
	s.Extra = p.ClientTags(tag)
	for _, key := range []string{"Enchantments", "StoredEnchantments"} {
		list, _ := tag[key].([]any)
		for _, x := range list[:min(len(list), 32)] {
			e, _ := x.(p.Compound)
			name, _ := e["id"].(string)
			lvl, _ := e["lvl"].(int16)
			name = strings.TrimPrefix(name, "minecraft:")
			if _, known := c.Dialect().Enchants[name]; known {
				s.Enchants = append(s.Enchants, p.Enchant{ID: name, Level: lvl})
			}
		}
	}
	if d, ok := tag["display"].(p.Compound); ok {
		if v, ok := d["color"].(int32); ok {
			s.Color = &v
		}
		if n, ok := d["Name"].(string); ok && len(n) < 2048 {
			var t p.Text
			if json.Unmarshal([]byte(n), &t) == nil {
				t = t.Inert()
				s.Name = &t
			}
		}
	}
	return v110.Unhide(v110.Unmask(s, tag, id, func(real int32) int32 {
		if mcdata.MaxStack(real) == 1 {
			return damage
		}
		return 0
	}), tag)
}
