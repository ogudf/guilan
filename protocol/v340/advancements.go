package v340

import (
	"slices"
	"strings"

	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
)

// The releases that changed Advancements.
const (
	release1132 = 404 // item of a slot
	release120  = 763 // telemetry flag
	release1202 = 764 // no list of criteria
	release1215 = 770 // background as an asset ID, "show toasts" flag
	release261  = 775 // icon as an item template
	release263  = 777 // position after the advancement, not in its display
)

// advancements writes the packet of every release from 1.12 on. Descendants
// change only the formats of the Dialect.
func advancements(d *v110.Dialect) {
	d.WriteComponent = func(c *v110.Codec, w *p.Writer, t p.Text) { w.String(c.Dialect().Text(t)) }
	v110.On(d, p.StatePlay, func(c *v110.Codec, v *p.Advancements) ([][]byte, error) {
		version := c.Protocol()
		w := c.Packet("advancements")
		w.Bool(v.Reset)
		w.VarInt(int32(len(v.Added)))
		for _, a := range v.Added {
			w.String(a.ID)
			w.Bool(a.Parent != "")
			if a.Parent != "" {
				w.String(a.Parent)
			}
			shown := a.Display
			w.Bool(true) // has a display
			c.Dialect().WriteComponent(c, w, shown.Title)
			c.Dialect().WriteComponent(c, w, shown.Description)
			writeIcon(c, w, shown.Icon)
			w.VarInt(shown.Frame)
			var flags int32
			if shown.Background != "" {
				flags |= 1
			}
			if shown.Toast {
				flags |= 2
			}
			if shown.Hidden {
				flags |= 4
			}
			w.I32(flags)
			if shown.Background != "" {
				w.String(background(version, shown.Background))
			}
			if version < release263 {
				w.F32(shown.X)
				w.F32(shown.Y)
			}
			if version < release1202 {
				var names []string
				for _, group := range a.Requirements {
					for _, name := range group {
						if !slices.Contains(names, name) {
							names = append(names, name)
						}
					}
				}
				writeStrings(w, names)
			}
			w.VarInt(int32(len(a.Requirements)))
			for _, group := range a.Requirements {
				writeStrings(w, group)
			}
			if version >= release120 {
				w.Bool(false) // telemetry
			}
			if version >= release263 {
				w.F32(shown.X)
				w.F32(shown.Y)
			}
		}
		w.VarInt(0) // none removed
		w.VarInt(int32(len(v.Progress)))
		for _, a := range v.Progress {
			w.String(a.ID)
			w.VarInt(int32(len(a.Criteria)))
			for _, k := range a.Criteria {
				w.String(k.Name)
				w.Bool(k.At != 0)
				if k.At != 0 {
					w.I64(k.At)
				}
			}
		}
		if version >= release1215 {
			w.Bool(true) // show toasts
		}
		return v110.One(w)
	})
}

func writeStrings(w *p.Writer, list []string) {
	w.VarInt(int32(len(list)))
	for _, s := range list {
		w.String(s)
	}
}

// writeIcon writes the item: a slot, or from 26.1 a template, which is the
// slot of an item without components with its first two numbers swapped.
func writeIcon(c *v110.Codec, w *p.Writer, it p.ItemStack) {
	if c.Protocol() < release261 {
		c.Dialect().WriteSlot(c, w, it)
		return
	}
	var slot p.Writer
	c.Dialect().WriteSlot(c, &slot, it)
	r := p.Reader{B: slot.B}
	count, id := r.VarInt(), r.VarInt()
	w.VarInt(id)
	w.VarInt(count)
	w.VarInt(0) // no components added
	w.VarInt(0) // none removed
}

// background is the texture: a file path before 1.21.5.
func background(version int32, id string) string {
	if version >= release1215 {
		return id
	}
	return "minecraft:textures/" + strings.TrimPrefix(id, "minecraft:") + ".png"
}
