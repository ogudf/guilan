package protocol

// The item tags of ItemStack.Extra, in the format of 1.17 - 1.20.4, that a
// client may send back (creative inventory). What it sends is hostile: only
// known keys of the expected types survive, in bounded numbers and sizes.

import (
	"encoding/json"
	"maps"
)

const (
	maxBoxItems  = 27
	maxPatterns  = 16
	maxLore      = 32
	maxEnchants  = 32
	maxTagString = 2048
	maxShortName = 64
	maxBlockData = 1 << 16 // encoded bytes of a BlockEntityTag
)

// ClientTags is what to keep in ItemStack.Extra of the NBT of an item read from
// a client, nil if nothing. Keys that are fields of ItemStack are not included.
func ClientTags(tag Compound) Compound {
	out := Compound{}
	extraTags(out, tag)
	if be := blockData(tag["BlockEntityTag"], true); be != nil {
		out["BlockEntityTag"] = be
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// keep copies the value of key if it is a T that ok accepts.
func keep[T any](out, in Compound, key string, ok func(T) bool) {
	if v, is := in[key].(T); is && (ok == nil || ok(v)) {
		out[key] = v
	}
}

func short(s string) bool { return len(s) <= maxShortName }

// extraTags are the tags of any item that are kept as they are.
func extraTags(out, tag Compound) {
	keep(out, tag, "Potion", short)
	keep[int32](out, tag, "CustomModelData", nil)
	if owner := skullOwner(tag["SkullOwner"]); owner != nil {
		out["SkullOwner"] = owner
	}
	keep[int32](out, tag, "CustomPotionColor", nil)
	keep[int32](out, tag, "map", nil)
	keep[int8](out, tag, "map_scale", nil)
	keep[int32](out, tag, "map_scale_direction", nil)
	keep[int8](out, tag, "map_locked", nil)
	if t, ok := tag["Trim"].(Compound); ok {
		trim := Compound{}
		keep(trim, t, "material", short)
		keep(trim, t, "pattern", short)
		if len(trim) == 2 {
			out["Trim"] = trim
		}
	}
}

// skullOwner filters the owner of a player head: a name, or a compound of
// name, id and signed textures. nil if there is nothing to keep.
func skullOwner(v any) any {
	name := func(s string) bool { return s != "" && len(s) <= 16 }
	if s, ok := v.(string); ok {
		if name(s) {
			return s
		}
		return nil
	}
	in, ok := v.(Compound)
	if !ok {
		return nil
	}
	out := Compound{}
	keep(out, in, "Name", name)
	keep(out, in, "Id", func(id []int32) bool { return len(id) == 4 }) // 1.16+
	keep(out, in, "Id", func(id string) bool { return len(id) <= 36 }) // before
	props, _ := in["Properties"].(Compound)
	var textures []any
	for _, t := range compounds(props["textures"], 1) {
		e := Compound{}
		keep(e, t, "Value", func(s string) bool { return s != "" && len(s) <= 32767 })
		keep(e, t, "Signature", func(s string) bool { return len(s) <= 1024 })
		if e["Value"] != nil {
			textures = append(textures, e)
		}
	}
	if textures != nil {
		out["Properties"] = Compound{"textures": textures}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// compounds lists at most n of the compounds of a list value.
func compounds(v any, n int) (out []Compound) {
	l, _ := v.([]any)
	for _, x := range l[:min(len(l), n)] {
		if c, ok := x.(Compound); ok {
			out = append(out, c)
		}
	}
	return out
}

// blockData filters a BlockEntityTag: the patterns of a banner or shield and,
// with box, the contents of a shulker box, which holds no other box.
func blockData(v any, box bool) Compound {
	in, ok := v.(Compound)
	if !ok {
		return nil
	}
	out := Compound{}
	keep[int32](out, in, "Base", nil)
	var patterns []any
	for _, p := range compounds(in["Patterns"], maxPatterns) {
		e := Compound{}
		keep(e, p, "Pattern", short)
		keep(e, p, "Color", func(c int32) bool { return c >= 0 && c < 16 })
		if len(e) == 2 {
			patterns = append(patterns, e)
		}
	}
	if patterns != nil {
		out["Patterns"] = patterns
	}
	if box {
		var items []any
		for _, it := range compounds(in["Items"], maxBoxItems) {
			if e := boxItem(it, true); e != nil {
				keep(e, it, "Slot", func(s int8) bool { return s >= 0 && s < maxBoxItems })
				items = append(items, e)
			}
		}
		if items != nil {
			out["Items"] = items
		}
	}
	if len(out) == 0 {
		return nil
	}
	w := &Writer{}
	w.NBT(out)
	if len(w.B) > maxBlockData {
		return nil
	}
	return out
}

// boxItem filters one item inside a box or, with charged false, the projectile
// loaded in one.
func boxItem(in Compound, charged bool) Compound {
	id, _ := in["id"].(string)
	count, _ := in["Count"].(int8)
	if id == "" || !short(id) || count <= 0 {
		return nil
	}
	e := Compound{"id": id, "Count": count}
	t, _ := in["tag"].(Compound)
	tag := Compound{}
	extraTags(tag, t)
	if be := blockData(t["BlockEntityTag"], false); be != nil {
		tag["BlockEntityTag"] = be
	}
	keep[int32](tag, t, "Damage", nil)
	keep[int8](tag, t, "Unbreakable", nil)
	keep[int32](tag, t, "HideFlags", nil)
	keep(tag, t, TagKey, short)
	keep(tag, t, "guilanInstrument", short)
	keep[int8](tag, t, "guilanGlint", nil)
	if d, ok := t["display"].(Compound); ok {
		display := Compound{}
		keep[int32](display, d, "color", nil)
		if s, ok := d["Name"].(string); ok && len(s) <= maxTagString {
			display["Name"] = inertJSON(s)
		}
		var lore []any
		l, _ := d["Lore"].([]any)
		for _, v := range l[:min(len(l), maxLore)] {
			if s, ok := v.(string); ok && len(s) <= maxTagString {
				lore = append(lore, inertJSON(s))
			}
		}
		if lore != nil {
			display["Lore"] = lore
		}
		if len(display) > 0 {
			tag["display"] = display
		}
	}
	var enchants []any
	for _, en := range compounds(t["Enchantments"], maxEnchants) {
		x := Compound{}
		keep(x, en, "id", short)
		keep[int16](x, en, "lvl", nil)
		if len(x) == 2 {
			enchants = append(enchants, x)
		}
	}
	if enchants != nil {
		tag["Enchantments"] = enchants
	}
	if charged {
		for _, p := range compounds(t["ChargedProjectiles"], 1) {
			if c := boxItem(p, false); c != nil {
				tag["ChargedProjectiles"], tag["Charged"] = []any{c}, int8(1)
			}
		}
	}
	if len(tag) > 0 {
		e["tag"] = tag
	}
	return e
}

// inertJSON removes what acts from a component written as JSON; anything else
// is returned as it is.
func inertJSON(s string) string {
	var v any
	if json.Unmarshal([]byte(s), &v) != nil {
		return s
	}
	acted := false
	var walk func(any)
	walk = func(v any) {
		switch x := v.(type) {
		case []any:
			for _, e := range x {
				walk(e)
			}
		case map[string]any:
			for _, k := range []string{"clickEvent", "hoverEvent", "insertion"} {
				if _, ok := x[k]; ok {
					delete(x, k)
					acted = true
				}
			}
			for _, e := range x {
				walk(e)
			}
		}
	}
	walk(v)
	if !acted {
		return s
	}
	b, _ := json.Marshal(v)
	return string(b)
}

// LegacyBannerColors is tags with the dye numbers of banner patterns turned
// around (15 is black since 1.13, white before), for banners and shields and
// for those inside a box. Applying it twice gives the original. tags is not
// modified.
func LegacyBannerColors(tags Compound) Compound {
	be, ok := tags["BlockEntityTag"].(Compound)
	if !ok {
		return tags
	}
	invert := func(c Compound, key string) Compound {
		if v, ok := c[key].(int32); ok && v >= 0 && v < 16 {
			c = maps.Clone(c)
			c[key] = 15 - v
		}
		return c
	}
	be = maps.Clone(invert(be, "Base"))
	each := func(key string, f func(Compound) Compound) {
		if l, ok := be[key].([]any); ok {
			out := make([]any, len(l))
			for i, x := range l {
				if c, is := x.(Compound); is {
					x = f(c)
				}
				out[i] = x
			}
			be[key] = out
		}
	}
	each("Patterns", func(c Compound) Compound { return invert(c, "Color") })
	each("Items", func(c Compound) Compound {
		if tag, ok := c["tag"].(Compound); ok {
			c = maps.Clone(c)
			c["tag"] = LegacyBannerColors(tag)
		}
		return c
	})
	out := maps.Clone(tags)
	out["BlockEntityTag"] = be
	return out
}
