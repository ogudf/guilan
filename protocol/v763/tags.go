package v763

// The raw item tags a creative client sends back. They are hostile input: only
// known keys with sane types and sizes survive.

import (
	"encoding/json"
	"strings"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
)

const (
	maxSlots    = 27 // of a shulker box
	maxPatterns = 16
	maxText     = 2048
)

// patternCodes are the banner patterns of the tags before 1.20.5, from the
// BannerPatterns class of the 1.20.4 server.
var patternCodes = map[string]string{}

func init() {
	f := strings.Fields(`b base bl square_bottom_left br square_bottom_right tl square_top_left tr square_top_right
		bs stripe_bottom ts stripe_top ls stripe_left rs stripe_right cs stripe_center ms stripe_middle
		drs stripe_downright dls stripe_downleft ss small_stripes cr cross sc straight_cross bt triangle_bottom
		tt triangle_top bts triangles_bottom tts triangles_top ld diagonal_left rd diagonal_up_right
		lud diagonal_up_left rud diagonal_right mc circle mr rhombus vh half_vertical hh half_horizontal
		vhr half_vertical_right hhb half_horizontal_bottom bo border cbo curly_border gra gradient
		gru gradient_up bri bricks glb globe cre creeper sku skull flo flower moj mojang pig piglin`)
	for i := 0; i < len(f); i += 2 {
		patternCodes[f[i]] = f[i+1]
	}
}

// keptTags are the raw tags of a stack read from a client, beyond the fields
// of ItemStack and the potion. depth 1 is inside a shulker box.
func keptTags(tag p.Compound, depth int) p.Compound {
	out := p.Compound{}
	if t, ok := tag["Trim"].(p.Compound); ok {
		m, _ := t["material"].(string)
		pattern, _ := t["pattern"].(string)
		if m != "" && pattern != "" && len(m) <= 64 && len(pattern) <= 64 {
			out["Trim"] = p.Compound{"material": m, "pattern": pattern}
		}
	}
	if v, ok := tag["map"].(int32); ok && v >= 0 {
		out["map"] = v
	}
	if v, ok := tag["map_scale"].(int8); ok && v >= 0 && v <= 4 {
		out["map_scale"] = v
	}
	if v, ok := tag["map_scale_direction"].(int32); ok && v >= -4 && v <= 4 {
		out["map_scale_direction"] = v
	}
	if v, ok := tag["map_locked"].(int8); ok {
		out["map_locked"] = v
	}
	if be, ok := tag["BlockEntityTag"].(p.Compound); ok {
		if kept := keptBlockEntity(be, depth); len(kept) > 0 {
			out["BlockEntityTag"] = kept
		}
	}
	return out
}

func keptBlockEntity(be p.Compound, depth int) p.Compound {
	out := p.Compound{}
	if v, ok := be["Base"].(int32); ok && v >= 0 && v < 16 {
		out["Base"] = v
	}
	if list, ok := be["Patterns"].([]any); ok {
		var kept []any
		for _, x := range list[:min(len(list), maxPatterns)] {
			e, _ := x.(p.Compound)
			code, _ := e["Pattern"].(string)
			color, ok := e["Color"].(int32)
			if patternCodes[code] != "" && ok && color >= 0 && color < 16 {
				kept = append(kept, p.Compound{"Pattern": code, "Color": color})
			}
		}
		if kept != nil {
			out["Patterns"] = kept
		}
	}
	if list, ok := be["Items"].([]any); ok && depth == 0 {
		var kept []any
		var used [maxSlots]bool
		for _, x := range list[:min(len(list), maxSlots)] {
			e, _ := x.(p.Compound)
			slot, ok := e["Slot"].(int8)
			if !ok || slot < 0 || slot >= maxSlots || used[slot] {
				continue
			}
			if item := keptItem(e); item != nil {
				used[slot] = true
				item["Slot"] = slot
				kept = append(kept, item)
			}
		}
		if kept != nil {
			out["Items"] = kept
		}
	}
	return out
}

// keptItem is an item inside a shulker box, nil if it is not one the box may
// hold.
func keptItem(e p.Compound) p.Compound {
	name, _ := e["id"].(string)
	id := itemName(name)
	n, _ := e["Count"].(int8)
	if id == 0 || n <= 0 || int(n) > mcdata.MaxStack(id) || strings.HasSuffix(mcdata.ItemName(id), "shulker_box") {
		return nil
	}
	out := p.Compound{"id": "minecraft:" + mcdata.ItemName(id), "Count": n}
	in, _ := e["tag"].(p.Compound)
	tag := keptTags(in, 1)
	if display, ok := in["display"].(p.Compound); ok {
		d := p.Compound{}
		if s, ok := display["Name"].(string); ok {
			if j := inertJSON(s); j != "" {
				d["Name"] = j
			}
		}
		if lore, ok := display["Lore"].([]any); ok {
			var l []any
			for _, x := range lore[:min(len(lore), 64)] {
				s, _ := x.(string)
				if j := inertJSON(s); j != "" {
					l = append(l, j)
				}
			}
			if l != nil {
				d["Lore"] = l
			}
		}
		if v, ok := display["color"].(int32); ok {
			d["color"] = v
		}
		if len(d) > 0 {
			tag["display"] = d
		}
	}
	if list, ok := in["Enchantments"].([]any); ok {
		var l []any
		for _, x := range list[:min(len(list), 32)] {
			c, _ := x.(p.Compound)
			ench, _ := c["id"].(string)
			lvl, ok := c["lvl"].(int16)
			if ench != "" && len(ench) <= 64 && ok {
				l = append(l, p.Compound{"id": ench, "lvl": lvl})
			}
		}
		if l != nil {
			tag["Enchantments"] = l
		}
	}
	if owner, ok := p.ClientTags(p.Compound{"SkullOwner": in["SkullOwner"]})["SkullOwner"]; ok {
		tag["SkullOwner"] = owner
	}
	for _, k := range []string{"Damage", "HideFlags", "CustomPotionColor", "CustomModelData"} {
		if v, ok := in[k].(int32); ok {
			tag[k] = v
		}
	}
	for _, k := range []string{"Unbreakable", "guilanGlint", "Charged"} {
		if v, ok := in[k].(int8); ok {
			tag[k] = v
		}
	}
	for _, k := range []string{p.TagKey, "guilanInstrument", "Potion"} {
		if v, ok := in[k].(string); ok && len(v) <= 64 {
			tag[k] = v
		}
	}
	if list, ok := in["ChargedProjectiles"].([]any); ok && len(list) > 0 {
		c, _ := list[0].(p.Compound)
		if item := keptItem(c); item != nil {
			// A projectile loads nothing itself.
			if t, ok := item["tag"].(p.Compound); ok {
				delete(t, "ChargedProjectiles")
				delete(t, "Charged")
			}
			tag["ChargedProjectiles"] = []any{item}
		}
	}
	if len(tag) > 0 {
		out["tag"] = tag
	}
	return out
}

// inertJSON is a component a client wrote without its events, "" if unusable.
func inertJSON(s string) string {
	if len(s) > maxText {
		return ""
	}
	var t p.Text
	if json.Unmarshal([]byte(s), &t) != nil {
		return ""
	}
	var italic struct {
		Italic *bool `json:"italic"`
	}
	json.Unmarshal([]byte(s), &italic)
	t = t.Inert()
	t.NoItalic = italic.Italic != nil && !*italic.Italic
	return t.JSON()
}

// textFromNBT is the inert component of an NBT one, nil if it is not one.
func textFromNBT(v any, depth int) *p.Text {
	switch x := v.(type) {
	case string:
		if len(x) > maxText {
			return nil
		}
		return &p.Text{Text: x}
	case p.Compound:
		t := p.Text{}
		t.Text, _ = x["text"].(string)
		t.Color, _ = x["color"].(string)
		if len(t.Text) > maxText || len(t.Color) > 32 {
			return nil
		}
		flag := func(k string) bool { b, _ := x[k].(int8); return b != 0 }
		t.Bold, t.Italic, t.Underlined = flag("bold"), flag("italic"), flag("underlined")
		t.Strikethrough, t.Obfuscated = flag("strikethrough"), flag("obfuscated")
		if b, ok := x["italic"].(int8); ok && b == 0 {
			t.NoItalic = true
		}
		extra, _ := x["extra"].([]any)
		for _, e := range extra[:min(len(extra), 64)] {
			if depth < 4 {
				if child := textFromNBT(e, depth+1); child != nil {
					t.Extra = append(t.Extra, *child)
				}
			}
		}
		return &t
	}
	return nil
}
