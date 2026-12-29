package v763

import (
	"maps"
	"strings"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
)

// slots sets the item format: the NBT one of 1.19.4, without the root name
// from 1.20.2, and components from 1.20.5.
func (g *release) slots(d *v110.Dialect) {
	if g.version >= release1205 {
		d.WriteSlot = func(c *v110.Codec, w *p.Writer, s p.ItemStack) { g.writeComponents(c, w, s, 0) }
		d.ReadSlot = func(c *v110.Codec, r *p.Reader) p.ItemStack {
			s, _ := g.readComponents(c, r, 0)
			return s
		}
		return
	}
	write, read := d.WriteSlot, d.ReadSlot
	d.WriteSlot = func(c *v110.Codec, w *p.Writer, s p.ItemStack) {
		s.Extra = g.outgoing(s)
		var tmp p.Writer
		write(c, &tmp, s)
		if g.version >= release1202 {
			tmp.B = nameless(tmp.B)
		}
		w.Bytes(tmp.B)
	}
	d.ReadSlot = func(c *v110.Codec, r *p.Reader) p.ItemStack {
		if !r.Bool() {
			return p.ItemStack{}
		}
		id, count := r.VarInt(), r.I8()
		var tag p.Compound
		if g.version >= release1202 {
			tag, _ = readNBT(r).(p.Compound)
		} else {
			tag = r.NBT()
		}
		if r.Err != nil {
			return p.ItemStack{}
		}
		// The parent reads the named form and keeps only its fields.
		var named p.Writer
		named.Bool(true)
		named.VarInt(id)
		named.I8(count)
		named.NBT(tag)
		s := read(c, &p.Reader{B: named.B})
		if s.Empty() {
			return s
		}
		for k, v := range keptTags(tag, 0) {
			setExtra(&s, k, v)
		}
		if name, _ := tag["instrument"].(string); name != "" && len(name) <= 64 {
			s.Instrument = trim(name)
		}
		if h, ok := tag["HideFlags"].(int32); ok {
			s.HideFlags = h & 0xff
		}
		return s
	}
}

// outgoing are the raw tags of a stack sent with NBT.
func (g *release) outgoing(s p.ItemStack) p.Compound {
	tags := s.Extra
	set := func(k string, v any) {
		tags = maps.Clone(tags)
		if tags == nil {
			tags = p.Compound{}
		}
		tags[k] = v
	}
	if s.Instrument != "" {
		set("instrument", "minecraft:"+trim(s.Instrument))
	}
	// 1.20.3 renamed an item that shulker contents may name.
	if be, ok := tags["BlockEntityTag"].(p.Compound); ok && g.version >= release1203 {
		if list, ok := be["Items"].([]any); ok {
			out := make([]any, len(list))
			for i, v := range list {
				out[i] = v
				if e, ok := v.(p.Compound); ok && e["id"] == "minecraft:grass" {
					e = maps.Clone(e)
					e["id"] = "minecraft:short_grass"
					out[i] = e
				}
			}
			be = maps.Clone(be)
			be["Items"] = out
			set("BlockEntityTag", be)
		}
	}
	return tags
}

func setExtra(s *p.ItemStack, key string, v any) {
	if s.Extra == nil {
		s.Extra = p.Compound{}
	}
	s.Extra[key] = v
}

// nameless drops the empty root name of the NBT of a slot.
func nameless(b []byte) []byte {
	r := p.Reader{B: b}
	if !r.Bool() {
		return b
	}
	r.VarInt()
	r.I8()
	if at := len(b) - len(r.B); r.Err == nil && len(r.B) >= 3 && b[at] == 10 {
		return append(b[:at+1], b[at+3:]...)
	}
	return b
}

// readNBT reads a nameless (network) root tag: a compound, a string or nothing.
func readNBT(r *p.Reader) any {
	switch r.Byte() {
	case 0:
	case 8:
		return string(r.Bytes(int(r.U16())))
	case 10:
		// Borrow the named root reader by putting an empty name back.
		named := p.Reader{B: append([]byte{10, 0, 0}, r.B...)}
		v := named.NBT()
		if named.Err != nil {
			r.Err = named.Err
			return nil
		}
		r.B = r.B[len(r.B)-len(named.B):]
		return v
	default:
		if r.Err == nil {
			r.Err = p.ErrBad
		}
	}
	return nil
}

// itemName is the guilan item of a "minecraft:" name, 0 if unknown.
func itemName(name string) int32 {
	name = strings.TrimPrefix(name, "minecraft:")
	if name == "short_grass" {
		name = "grass"
	}
	if name == "air" || mcdata.ItemName(v110.LookupItem(name)) != name {
		return 0
	}
	return v110.LookupItem(name)
}
