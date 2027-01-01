package v47

import (
	"maps"
	"slices"
	"strings"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
)

// offhandSlot is the slot of the inventory window that came with 1.9.
const offhandSlot = 45

// spawnEgg is the item of a spawn egg; its damage is the number of the mob.
const spawnEgg = 383

func windows(d *v110.Dialect) {
	const s = p.StatePlay
	set := v110.EncoderOf[p.SetSlot](d, s)
	v110.On(d, s, func(c *v110.Codec, v *p.SetSlot) ([][]byte, error) {
		if v.WindowID == 0 && v.Slot >= offhandSlot {
			return nil, nil
		}
		return set(c, v)
	})
	items := v110.EncoderOf[p.WindowItems](d, s)
	v110.On(d, s, func(c *v110.Codec, v *p.WindowItems) ([][]byte, error) {
		if v.WindowID == 0 && len(v.Items) > offhandSlot {
			cut := *v
			cut.Items = v.Items[:offhandSlot]
			v = &cut
		}
		return items(c, v)
	})

	write, read := d.WriteSlot, d.ReadSlot
	d.WriteSlot = func(c *v110.Codec, w *p.Writer, s p.ItemStack) {
		if s.Empty() || !writeEgg(c, w, s) {
			write(c, w, s)
		}
	}
	d.ReadSlot = func(c *v110.Codec, r *p.Reader) p.ItemStack {
		if len(r.B) >= 2 && int(r.B[0])<<8|int(r.B[1]) == spawnEgg {
			return readEgg(c, r)
		}
		return read(c, r)
	}
}

// eggs are the mobs these releases have a spawn egg for.
var eggs = []string{"creeper", "skeleton", "spider", "zombie", "slime", "ghast", "zombified_piglin", "enderman",
	"cave_spider", "silverfish", "blaze", "magma_cube", "bat", "witch", "endermite", "guardian", "pig", "sheep",
	"cow", "chicken", "squid", "wolf", "mooshroom", "ocelot", "horse", "rabbit", "villager"}

// eggMob reports whether the client has an egg of the mob.
func eggMob(c *v110.Codec, mob string) bool {
	return slices.Contains(eggs, mob) && mcdata.Show(mcdata.EntityContent, c.Protocol(), mob) == mob
}

// writeEgg writes s if it is a spawn egg: its own, or the one of the mob
// standing in for it, named and marked.
func writeEgg(c *v110.Codec, w *p.Writer, s p.ItemStack) bool {
	mob, ok := strings.CutSuffix(mcdata.ItemName(s.ID), "_spawn_egg")
	if !ok {
		return false
	}
	shown := mob
	if !eggMob(c, shown) {
		shown = mcdata.Show(mcdata.EntityContent, c.Protocol(), mob)
		if !eggMob(c, shown) {
			return false
		}
	}
	number, ok := c.EntityType(mcdata.EntityID(shown))
	if !ok {
		return false
	}
	var mark p.Compound
	if shown != mob {
		s, mark = v110.Disguise(s, spawnEgg)
	}
	w.I16(spawnEgg)
	w.I8(s.Count)
	w.I16(int16(number))
	tag := c.Dialect().ItemTag(c, s)
	if mark != nil {
		if tag == nil {
			tag = p.Compound{}
		}
		maps.Copy(tag, mark)
	}
	w.NBT(tag)
	return true
}

func readEgg(c *v110.Codec, r *p.Reader) p.ItemStack {
	r.I16()
	s := p.ItemStack{Count: r.I8()}
	number := int32(r.I16())
	tag := r.NBT()
	for _, mob := range eggs {
		if !eggMob(c, mob) {
			continue
		}
		if n, ok := c.EntityType(mcdata.EntityID(mob)); ok && n == number {
			s.ID = v110.LookupItem(mob + "_spawn_egg")
			break
		}
	}
	if s.ID == 0 {
		return p.ItemStack{}
	}
	return v110.Unhide(v110.Unmask(s, tag, spawnEgg, func(int32) int32 { return 0 }), tag)
}
