package v763

import (
	"encoding/json"
	"maps"
	"slices"
	"sort"
	"strings"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
)

// consumed are the raw tags that are components of their own since 1.20.5.
// The others travel as custom data.
var consumed = []string{"Potion", "CustomPotionColor", "CustomModelData", "SkullOwner", "Trim", "BlockEntityTag", "map"}

// stack writes the components of an item: count, ID, number of components
// added and removed, then each.
type components struct {
	nbt  func(p.Text) p.Compound
	ids  map[string]int32
	body p.Writer
	n    int32
}

func (l *components) add(name string) bool {
	id, ok := l.ids[name]
	if ok {
		l.body.VarInt(id)
		l.n++
	}
	return ok
}

func (l *components) text(t p.Text) {
	t.NoItalic = true
	l.body.NetworkNBT(l.nbt(t))
}

// writeComponents writes a 1.20.5 item stack. depth is non zero inside another.
func (g *release) writeComponents(c *v110.Codec, w *p.Writer, s p.ItemStack, depth int) {
	var id int32
	if !s.Empty() {
		id, _ = c.Item(s.ID)
	}
	if id == 0 {
		w.VarInt(0)
		return
	}
	// An item with no form of its own here is named, and marked so it comes
	// back as what it is.
	var mark p.Compound
	if own, ok := g.content.ItemBack[id]; !ok || own != s.ID {
		s, mark = v110.Disguise(s, id)
	}
	// 1.21.5 moved the "show in tooltip" flags into a component of their own.
	flags := g.format < release1215
	l := &components{ids: g.t.Components, nbt: g.nbt}

	data := maps.Clone(s.Extra)
	if data == nil {
		data = p.Compound{}
	}
	for _, k := range consumed {
		delete(data, k)
	}
	maps.Copy(data, mark)
	if s.Tag != "" {
		data[p.TagKey] = s.Tag
	}
	v110.HideEnchants(c, s, data)
	if len(data) > 0 && l.add("custom_data") {
		l.body.NetworkNBT(data)
	}
	if s.Damage != 0 && l.add("damage") {
		l.body.VarInt(s.Damage)
	}
	if s.Unbreakable && l.add("unbreakable") && flags {
		l.body.Bool(s.HideFlags&4 == 0)
	}
	if s.Name != nil && l.add("custom_name") {
		l.text(*s.Name)
	}
	if len(s.Lore) > 0 && l.add("lore") {
		l.body.VarInt(int32(len(s.Lore)))
		for _, t := range s.Lore {
			l.text(t)
		}
	}
	g.writeEnchants(c, l, s, flags)
	if flags {
		// Hides potion effects, banner patterns and the like.
		if s.HideFlags&32 != 0 {
			l.add("hide_additional_tooltip")
		}
		// No modifiers, none shown: the server applies the item's own.
		if s.HideFlags&2 != 0 && l.add("attribute_modifiers") {
			l.body.VarInt(0)
			l.body.Bool(false)
		}
	}
	if s.Color != nil && l.add("dyed_color") {
		l.body.I32(*s.Color)
		if flags {
			l.body.Bool(s.HideFlags&64 == 0)
		}
	}
	if v, ok := s.Extra["CustomModelData"].(int32); ok && l.add("custom_model_data") {
		if g.format >= release1214 { // floats, flags, strings and colors
			l.body.VarInt(1)
			l.body.F32(float32(v))
			l.body.Bytes([]byte{0, 0, 0})
		} else {
			l.body.VarInt(v)
		}
	}
	if v, ok := s.Extra["map"].(int32); ok && l.add("map_id") {
		l.body.VarInt(v)
	}
	g.writePotion(l, s)
	if i := slices.Index(g.t.Instruments, trim(s.Instrument)); i >= 0 && l.add("instrument") {
		if !flags && g.format < release261 {
			l.body.Bool(true) // a holder, not a name
		}
		l.body.VarInt(int32(i + 1)) // holder: ID + 1
	}
	if t, ok := s.Extra["Trim"].(p.Compound); ok {
		m, _ := t["material"].(string)
		pattern, _ := t["pattern"].(string)
		mi, pi := slices.Index(g.t.TrimMaterials, trim(m)), slices.Index(g.t.TrimPatterns, trim(pattern))
		if mi >= 0 && pi >= 0 && l.add("trim") {
			l.body.VarInt(int32(mi + 1))
			l.body.VarInt(int32(pi + 1))
			if flags {
				l.body.Bool(true) // tooltip
			}
		}
	}
	if owner, ok := s.Extra["SkullOwner"]; ok {
		writeProfile(l, owner, g.format >= release1219)
	}
	if be, ok := s.Extra["BlockEntityTag"].(p.Compound); ok && depth <= 1 {
		g.writeBlockEntity(c, l, be, depth)
	}
	if s.Charged != nil && depth < 2 && g.known(c, *s.Charged) && l.add("charged_projectiles") {
		l.body.VarInt(1)
		g.writeComponents(c, &l.body, *s.Charged, depth+1)
	}
	if !flags && s.HideFlags != 0 {
		g.writeHidden(l, s.HideFlags)
	}

	// Since 26.1 a stack inside another is a template: the item comes first.
	if g.format >= release261 && depth > 0 {
		w.VarInt(id)
		w.VarInt(int32(s.Count))
	} else {
		w.VarInt(int32(s.Count))
		w.VarInt(id)
	}
	w.VarInt(l.n)
	w.VarInt(0) // removed components
	w.Bytes(l.body.B)
}

// known reports whether s can be written to this client.
func (g *release) known(c *v110.Codec, s p.ItemStack) bool {
	if s.Empty() {
		return false
	}
	id, _ := c.Item(s.ID)
	return id != 0
}

// hiddenBy are the components each HideFlags bit hides since 1.21.5.
var hiddenBy = []struct {
	flag  int32
	names []string
}{
	{1, []string{"enchantments", "stored_enchantments"}},
	{2, []string{"attribute_modifiers"}},
	{4, []string{"unbreakable"}},
	{32, []string{"potion_contents", "banner_patterns", "jukebox_playable", "written_book_content", "fireworks",
		"charged_projectiles", "container"}},
	{64, []string{"dyed_color"}},
}

func (g *release) writeHidden(l *components, flags int32) {
	var hidden []int32
	for _, h := range hiddenBy {
		for _, name := range h.names {
			if id, ok := g.t.Components[name]; ok && flags&h.flag != 0 {
				hidden = append(hidden, id)
			}
		}
	}
	if len(hidden) > 0 && l.add("tooltip_display") {
		if g.format >= release264 {
			l.body.Bool(false) // no split lines
		}
		l.body.Bool(false) // not the whole tooltip
		l.body.VarInt(int32(len(hidden)))
		for _, id := range hidden {
			l.body.VarInt(id)
		}
	}
}

func (g *release) writeEnchants(c *v110.Codec, l *components, s p.ItemStack, flags bool) {
	var list [][2]int32
	for _, e := range s.Enchants {
		name := mcdata.Show(mcdata.EnchantContent, c.Protocol(), trim(e.ID))
		if _, ok := g.t.Enchants[name]; !ok && name == "sweeping" {
			name = "sweeping_edge"
		}
		id, ok := g.t.Enchants[name]
		if ok && !slices.ContainsFunc(list, func(v [2]int32) bool { return v[0] == id }) {
			list = append(list, [2]int32{id, int32(max(0, min(e.Level, 255)))})
		}
	}
	component := "enchantments"
	if mcdata.ItemName(s.ID) == "enchanted_book" {
		component = "stored_enchantments"
	}
	if len(list) > 0 && l.add(component) {
		l.body.VarInt(int32(len(list)))
		for _, e := range list {
			l.body.VarInt(e[0])
			l.body.VarInt(e[1])
		}
		if flags {
			l.body.Bool(s.HideFlags&1 == 0)
		}
	} else if (s.Glint || len(s.Enchants) > 0) && l.add("enchantment_glint_override") {
		l.body.Bool(true)
	}
}

func (g *release) writePotion(l *components, s p.ItemStack) {
	potion, _ := s.Extra["Potion"].(string)
	color, hasColor := s.Extra["CustomPotionColor"].(int32)
	id := slices.Index(g.t.Potions, trim(potion))
	if id < 0 && !hasColor || !l.add("potion_contents") {
		return
	}
	l.body.Bool(id >= 0)
	if id >= 0 {
		l.body.VarInt(int32(id))
	}
	l.body.Bool(hasColor)
	if hasColor {
		l.body.I32(color)
	}
	l.body.VarInt(0) // custom effects
	if g.format >= release1212 {
		l.body.Bool(false) // custom name
	}
}

// writeProfile writes the owner of a player head: a name, or the compound of
// the tags before 1.20.5.
func writeProfile(l *components, owner any, resolvable bool) {
	name, _ := owner.(string)
	var id p.UUID
	var hasID bool
	var props [][3]string
	if o, ok := owner.(p.Compound); ok {
		name, _ = o["Name"].(string)
		switch v := o["Id"].(type) {
		case []int32:
			if len(v) == 4 {
				for i, n := range v {
					id[4*i], id[4*i+1], id[4*i+2], id[4*i+3] = byte(n>>24), byte(n>>16), byte(n>>8), byte(n)
				}
				hasID = true
			}
		case string:
			id, hasID = p.ParseUUID(v)
		}
		all, _ := o["Properties"].(p.Compound)
		keys := slices.Collect(maps.Keys(all))
		sort.Strings(keys)
		for _, key := range keys {
			list, _ := all[key].([]any)
			for _, x := range list {
				e, _ := x.(p.Compound)
				value, _ := e["Value"].(string)
				signature, _ := e["Signature"].(string)
				if value != "" && len(props) < 16 {
					props = append(props, [3]string{key, value, signature})
				}
			}
		}
	}
	if len(name) > 16 {
		name = ""
	}
	if name == "" && !hasID && props == nil || !l.add("profile") {
		return
	}
	w := &l.body
	if resolvable {
		w.VarInt(0) // partial: what follows is all there is
	}
	w.Bool(name != "")
	if name != "" {
		w.String(name)
	}
	w.Bool(hasID)
	if hasID {
		w.UUID(id)
	}
	w.VarInt(int32(len(props)))
	for _, pr := range props {
		w.String(pr[0])
		w.String(pr[1])
		w.Bool(pr[2] != "")
		if pr[2] != "" {
			w.String(pr[2])
		}
	}
	if resolvable {
		w.Bytes([]byte{0, 0, 0, 0}) // no skin patch
	}
}

// writeBlockEntity writes the shulker contents and banner patterns of a
// BlockEntityTag.
func (g *release) writeBlockEntity(c *v110.Codec, l *components, be p.Compound, depth int) {
	if list, ok := be["Items"].([]any); ok && depth == 0 { // no boxes in boxes
		var slots [maxSlots]p.ItemStack
		last := 0
		for _, x := range list {
			e, _ := x.(p.Compound)
			slot, ok := e["Slot"].(int8)
			if !ok || slot < 0 || slot >= maxSlots {
				continue
			}
			if s := stackOfTag(e); !s.Empty() {
				slots[slot], last = s, max(last, int(slot)+1)
			}
		}
		if last > 0 && l.add("container") {
			l.body.VarInt(int32(last))
			for _, s := range slots[:last] {
				// Since 26.1 the slots are optional templates.
				if g.format >= release261 {
					ok := g.known(c, s)
					l.body.Bool(ok)
					if !ok {
						continue
					}
				}
				g.writeComponents(c, &l.body, s, 1)
			}
		}
	}
	if list, ok := be["Patterns"].([]any); ok {
		var out [][2]int32
		for _, x := range list {
			e, _ := x.(p.Compound)
			code, _ := e["Pattern"].(string)
			color, _ := e["Color"].(int32)
			if id := slices.Index(g.t.BannerPatterns, patternCodes[code]); id >= 0 && color >= 0 && color < 16 && len(out) < maxPatterns {
				out = append(out, [2]int32{int32(id + 1), color})
			}
		}
		if out != nil && l.add("banner_patterns") {
			l.body.VarInt(int32(len(out)))
			for _, e := range out {
				l.body.VarInt(e[0])
				l.body.VarInt(e[1])
			}
		}
	}
	if v, ok := be["Base"].(int32); ok && v >= 0 && v < 16 && l.add("base_color") {
		l.body.VarInt(v)
	}
}

// stackOfTag reads an item of the Items list of a BlockEntityTag, the format
// guilan/containers writes.
func stackOfTag(e p.Compound) p.ItemStack {
	name, _ := e["id"].(string)
	id := itemName(name)
	n, _ := e["Count"].(int8)
	if id == 0 || n <= 0 {
		return p.ItemStack{}
	}
	s := p.ItemStack{ID: id, Count: n}
	tag, _ := e["tag"].(p.Compound)
	extra := maps.Clone(tag)
	text := func(j string) *p.Text {
		t := &p.Text{}
		if json.Unmarshal([]byte(j), t) != nil {
			return nil
		}
		return t
	}
	if display, ok := tag["display"].(p.Compound); ok {
		if j, ok := display["Name"].(string); ok {
			s.Name = text(j)
		}
		lore, _ := display["Lore"].([]any)
		for _, v := range lore {
			j, _ := v.(string)
			if t := text(j); t != nil {
				s.Lore = append(s.Lore, *t)
			}
		}
		if v, ok := display["color"].(int32); ok {
			s.Color = &v
		}
	}
	list, _ := tag["Enchantments"].([]any)
	for _, v := range list {
		c, _ := v.(p.Compound)
		ench, _ := c["id"].(string)
		if lvl, ok := c["lvl"].(int16); ok && ench != "" {
			s.Enchants = append(s.Enchants, p.Enchant{ID: ench, Level: lvl})
		}
	}
	s.Damage, _ = tag["Damage"].(int32)
	s.Unbreakable = tag["Unbreakable"] != nil
	s.HideFlags, _ = tag["HideFlags"].(int32)
	s.Tag, _ = tag[p.TagKey].(string)
	s.Instrument, _ = tag["guilanInstrument"].(string)
	s.Glint = tag["guilanGlint"] != nil
	if l, ok := tag["ChargedProjectiles"].([]any); ok && len(l) > 0 {
		c, _ := l[0].(p.Compound)
		if t, _ := c["tag"].(p.Compound); t["ChargedProjectiles"] == nil { // no nesting
			if charged := stackOfTag(c); !charged.Empty() {
				s.Charged = &charged
			}
		}
	}
	for _, k := range []string{"display", "Enchantments", "Damage", "Unbreakable", "HideFlags", p.TagKey,
		"guilanInstrument", "guilanGlint", "ChargedProjectiles", "Charged"} {
		delete(extra, k)
	}
	if len(extra) > 0 {
		s.Extra = extra
	}
	return s
}

// tagOfStack is the reverse of stackOfTag.
func tagOfStack(s p.ItemStack) p.Compound {
	tag := maps.Clone(s.Extra)
	if tag == nil {
		tag = p.Compound{}
	}
	display := p.Compound{}
	if s.Name != nil {
		display["Name"] = s.Name.JSON()
	}
	if len(s.Lore) > 0 {
		var l []any
		for _, t := range s.Lore {
			l = append(l, t.JSON())
		}
		display["Lore"] = l
	}
	if s.Color != nil {
		display["color"] = *s.Color
	}
	if len(display) > 0 {
		tag["display"] = display
	}
	var enchants []any
	for _, e := range s.Enchants {
		enchants = append(enchants, p.Compound{"id": e.ID, "lvl": e.Level})
	}
	if enchants != nil {
		tag["Enchantments"] = enchants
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
		tag[p.TagKey] = s.Tag
	}
	if s.Instrument != "" {
		tag["guilanInstrument"] = s.Instrument
	}
	if s.Glint {
		tag["guilanGlint"] = int8(1)
	}
	if s.Charged != nil {
		tag["ChargedProjectiles"] = []any{tagOfStack(*s.Charged)}
		tag["Charged"] = int8(1)
	}
	e := p.Compound{"id": "minecraft:" + mcdata.ItemName(s.ID), "Count": s.Count}
	if len(tag) > 0 {
		e["tag"] = tag
	}
	return e
}

// nameOf is the name numbered id, "" if none.
func nameOf(ids map[string]int32, id int32) string {
	for name, n := range ids {
		if n == id {
			return name
		}
	}
	return ""
}

func entry(l []string, i int32) string {
	if i < 0 || int(i) >= len(l) {
		return ""
	}
	return l[i]
}

// readComponents reads a client supplied 1.20.5 stack. The server owns the
// inventories, so only known fields are kept. complete is false when a
// component it does not read stopped the parse: nothing after the stack is
// readable.
func (g *release) readComponents(c *v110.Codec, r *p.Reader, depth int) (p.ItemStack, bool) {
	return g.readStack(c, r, depth, false)
}

// readStack is readComponents; prefixed is the creative form of 1.21.5, whose
// components carry their length, so that unknown ones are skipped.
func (g *release) readStack(c *v110.Codec, r *p.Reader, depth int, prefixed bool) (s p.ItemStack, complete bool) {
	var count, wire int32
	if g.format >= release261 && depth > 0 { // a template
		wire = r.VarInt()
		count = r.VarInt()
		if r.Err != nil {
			return s, false
		}
	} else {
		if count = r.VarInt(); count <= 0 || r.Err != nil {
			return s, r.Err == nil
		}
		wire = r.VarInt()
	}
	added, removed := r.Count(64), r.Count(64)
	real, known := g.content.ItemBack[wire]
	s = p.ItemStack{ID: real, Count: int8(min(count, 99))}
	var custom p.Compound
	tags := p.Compound{}
	blockEntity := p.Compound{}
	done := func(complete bool) (p.ItemStack, bool) {
		if !known || s.ID == 0 {
			return p.ItemStack{}, complete
		}
		for k, v := range keptTags(custom, depth) {
			tags[k] = v
		}
		if len(blockEntity) > 0 {
			tags["BlockEntityTag"] = blockEntity
		}
		for k, v := range keptTags(tags, depth) {
			setExtra(&s, k, v)
		}
		if custom != nil {
			if v, ok := custom[p.TagKey].(string); ok && len(v) <= 64 {
				s.Tag = v
			}
			damage := s.Damage
			s = v110.Unmask(s, custom, wire, func(id int32) int32 {
				if mcdata.MaxStack(id) == 1 {
					return damage
				}
				return 0
			})
			s = v110.Unhide(s, custom)
		}
		return s, complete
	}
	flags := g.format < release1215
	// component reads one value; false stops the parse.
	component := func(name string, r *p.Reader) bool {
		switch name {
		case "custom_data":
			custom, _ = readNBT(r).(p.Compound)
		case "damage":
			s.Damage = max(0, r.VarInt())
		case "repair_cost":
			r.VarInt()
		case "custom_model_data":
			if g.format < release1214 {
				setExtra(&s, "CustomModelData", r.VarInt())
				break
			}
			for j, n := 0, r.Count(16); j < n && r.Err == nil; j++ {
				if v := r.F32(); j == 0 && v >= -1<<31 && v < 1<<31 {
					setExtra(&s, "CustomModelData", int32(v))
				}
			}
			for j, n := 0, r.Count(64); j < n && r.Err == nil; j++ {
				r.Bool()
			}
			for j, n := 0, r.Count(64); j < n && r.Err == nil; j++ {
				r.String(256)
			}
			for j, n := 0, r.Count(64); j < n && r.Err == nil; j++ {
				r.I32()
			}
		case "map_id":
			tags["map"] = r.VarInt()
		case "unbreakable":
			s.Unbreakable = true
			if flags && !r.Bool() {
				s.HideFlags |= 4
			}
		case "enchantment_glint_override":
			s.Glint = r.Bool()
		case "custom_name":
			s.Name = textFromNBT(readNBT(r), 0)
		case "lore":
			for j, n := 0, r.Count(64); j < n && r.Err == nil; j++ {
				if t := textFromNBT(readNBT(r), 0); t != nil {
					s.Lore = append(s.Lore, *t)
				}
			}
		case "enchantments", "stored_enchantments":
			for j, n := 0, r.Count(64); j < n && r.Err == nil; j++ {
				id, level := r.VarInt(), r.VarInt()
				ench := nameOf(g.t.Enchants, id)
				if ench == "sweeping_edge" {
					ench = "sweeping"
				}
				if ench != "" {
					s.Enchants = append(s.Enchants, p.Enchant{ID: ench, Level: int16(max(0, min(level, 255)))})
				}
			}
			if flags && !r.Bool() {
				s.HideFlags |= 1
			}
		case "potion_contents":
			if r.Bool() {
				if potion := entry(g.t.Potions, r.VarInt()); potion != "" {
					setExtra(&s, "Potion", "minecraft:"+potion)
				}
			}
			if r.Bool() {
				setExtra(&s, "CustomPotionColor", r.I32())
			}
			// Custom effects have no form in ItemStack: read past them.
			for j, n := 0, r.Count(64); j < n && r.Err == nil; j++ {
				r.VarInt()
				skipEffect(r)
			}
			if g.format >= release1212 && r.Bool() {
				r.String(32767) // custom name
			}
		case "dyed_color":
			v := r.I32()
			s.Color = &v
			if flags && !r.Bool() {
				s.HideFlags |= 64
			}
		case "instrument":
			if !flags && g.format < release261 && !r.Bool() {
				return false // by name
			}
			if s.Instrument = entry(g.t.Instruments, r.VarInt()-1); s.Instrument == "" {
				return false // inline instrument
			}
		case "trim":
			m, pattern := entry(g.t.TrimMaterials, r.VarInt()-1), entry(g.t.TrimPatterns, r.VarInt()-1)
			if m == "" || pattern == "" {
				return false // inline trim
			}
			if flags {
				r.Bool()
			}
			tags["Trim"] = p.Compound{"material": "minecraft:" + m, "pattern": "minecraft:" + pattern}
		case "profile":
			owner := p.Compound{}
			resolvable := g.format >= release1219
			complete := resolvable && r.VarInt() == 1
			if complete {
				id := r.UUID()
				owner["Id"] = id.String()
				owner["Name"] = r.String(16)
			} else {
				if r.Bool() {
					owner["Name"] = r.String(16)
				}
				if r.Bool() {
					id := r.UUID()
					owner["Id"] = id.String()
				}
			}
			props := p.Compound{}
			for j, n := 0, r.Count(16); j < n && r.Err == nil; j++ {
				key := r.String(64)
				e := p.Compound{"Value": r.String(32767)}
				if r.Bool() {
					e["Signature"] = r.String(1024)
				}
				list, _ := props[key].([]any)
				props[key] = append(list, e)
			}
			if len(props) > 0 {
				owner["Properties"] = props
			}
			setExtra(&s, "SkullOwner", owner)
			if resolvable {
				for range 3 { // body, cape and elytra textures
					if r.Bool() {
						r.String(256)
					}
				}
				if r.Bool() {
					r.VarInt() // model
				}
			}
		case "banner_patterns":
			var list []any
			for j, n := 0, r.Count(maxPatterns); j < n && r.Err == nil; j++ {
				pattern := entry(g.t.BannerPatterns, r.VarInt()-1)
				if pattern == "" {
					return false // inline pattern
				}
				color := r.VarInt()
				for code, full := range patternCodes {
					if full == pattern {
						list = append(list, p.Compound{"Pattern": code, "Color": color})
					}
				}
			}
			blockEntity["Patterns"] = list
		case "base_color":
			blockEntity["Base"] = r.VarInt()
		case "container":
			if depth > 0 {
				return false
			}
			var list []any
			for j, n := 0, r.Count(256); j < n && r.Err == nil; j++ {
				var item p.ItemStack
				ok := true
				if g.format < release261 || r.Bool() {
					item, ok = g.readComponents(c, r, 1)
				}
				if !item.Empty() && j < maxSlots && !strings.HasSuffix(mcdata.ItemName(item.ID), "shulker_box") {
					e := tagOfStack(item)
					e["Slot"] = int8(j)
					list = append(list, e)
				}
				if !ok {
					blockEntity["Items"] = list
					return false
				}
			}
			blockEntity["Items"] = list
		case "charged_projectiles":
			if depth > 1 {
				return false
			}
			for j, n := 0, r.Count(8); j < n && r.Err == nil; j++ {
				item, ok := g.readComponents(c, r, depth+1)
				if j == 0 && !item.Empty() {
					s.Charged = &item
				}
				if !ok {
					return false
				}
			}
		case "hide_additional_tooltip":
			s.HideFlags |= 32
		case "hide_tooltip":
		case "attribute_modifiers":
			// Only the empty one, written to hide the tooltip.
			if !flags || r.VarInt() != 0 {
				return false
			}
			if !r.Bool() {
				s.HideFlags |= 2
			}
		case "tooltip_display":
			if g.format >= release264 {
				r.Bool() // split lines
			}
			r.Bool()
			for j, n := 0, r.Count(64); j < n && r.Err == nil; j++ {
				hidden := nameOf(g.t.Components, r.VarInt())
				for _, h := range hiddenBy {
					if slices.Contains(h.names, hidden) {
						s.HideFlags |= h.flag
					}
				}
			}
		default:
			return false
		}
		return true
	}
	for i := 0; i < added && r.Err == nil; i++ {
		name := nameOf(g.t.Components, r.VarInt())
		if prefixed {
			value := p.Reader{B: r.ByteArray(1 << 16)}
			component(name, &value) // an unknown or bad one is skipped
		} else if !component(name, r) {
			return done(false)
		}
	}
	for i := 0; i < removed && r.Err == nil; i++ {
		r.VarInt()
	}
	return done(r.Err == nil)
}

// skipEffect reads the details of a potion effect and of those hidden under it.
func skipEffect(r *p.Reader) {
	for range 16 {
		r.VarInt() // amplifier
		r.VarInt() // duration
		r.Bool()
		r.Bool()
		r.Bool()
		if !r.Bool() || r.Err != nil {
			return
		}
	}
	r.Err = p.ErrBad
}

// readHashed reads an item of a 1.21.5 window click: its components are hashes,
// so only the item and count are known.
func (g *release) readHashed(r *p.Reader) p.ItemStack {
	if !r.Bool() {
		return p.ItemStack{}
	}
	id := g.content.ItemBack[r.VarInt()]
	count := r.VarInt()
	for i, n := 0, r.Count(256); i < n && r.Err == nil; i++ {
		r.VarInt()
		r.I32()
	}
	for i, n := 0, r.Count(256); i < n && r.Err == nil; i++ {
		r.VarInt()
	}
	if id == 0 || count <= 0 {
		return p.ItemStack{}
	}
	return p.ItemStack{ID: id, Count: int8(min(count, 99))}
}
