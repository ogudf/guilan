package v110

import (
	"reflect"
	"slices"
	"strings"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
)

// Metadata value types up to 1.12.
const (
	MetaByte   = 0
	MetaVarInt = 1
	MetaFloat  = 2
	MetaString = 3
	MetaSlot   = 5
	MetaBool   = 6
)

// MetaLayout is the index of each metadata field, negative if the version has
// none. Every field is an index: Insert relies on it.
type MetaLayout struct {
	Flags, Name, NameVisible, Silent, NoGravity int
	HandState, Health, EffectColor, Arrows      int // living
	Mob                                         int // first index of mob classes
	Absorption, SkinParts, MainHand             int // player
	StandFlags                                  int // armor stand
	Item                                        int // dropped and thrown
	Critical, Hooked, Fuse                      int // arrow, fishing hook, TNT
}

// MetaTypes are the numbers of the value types.
type MetaTypes struct {
	Byte, VarInt, Float, Name, Slot, Bool byte
	Pose                                  byte // 0 is the number of 1.14
}

// Insert shifts every index from at on by one, making room for a new field.
func (m *MetaLayout) Insert(at int) {
	v := reflect.ValueOf(m).Elem()
	for i := range v.NumField() {
		if f := v.Field(i); f.Int() >= int64(at) {
			f.SetInt(f.Int() + 1)
		}
	}
}

// Variant is a mob that is a metadata value of another.
type Variant struct {
	As     string // the type it is spawned as
	Offset int    // index, from MetaLayout.Mob
	Type   byte   // MetaByte or MetaVarInt
	Value  int32
}

func (v Variant) write(w *p.Writer, mob int) {
	w.Byte(byte(mob + v.Offset))
	w.Byte(v.Type)
	if v.Type == MetaByte {
		w.Byte(byte(v.Value))
	} else {
		w.VarInt(v.Value)
	}
}

// WriteMeta writes the metadata list of an entity, end mark included.
func (c *Codec) WriteMeta(w *p.Writer, kind p.EntityKind, m *p.Metadata) {
	d := c.rel.d
	l, t := &d.Meta, &d.MetaTypes
	key := func(i int, kind byte) bool {
		if i < 0 {
			return false
		}
		w.Byte(byte(i))
		w.Byte(kind)
		return true
	}
	byteV := func(i int, v byte) {
		if key(i, t.Byte) {
			w.Byte(v)
		}
	}
	varV := func(i int, v int32) {
		if key(i, t.VarInt) {
			w.VarInt(v)
		}
	}
	boolV := func(i int, v bool) {
		if key(i, t.Bool) {
			w.Bool(v)
		}
	}
	floatV := func(i int, v float32) {
		if key(i, t.Float) {
			w.F32(v)
		}
	}

	byteV(l.Flags, m.Flags)
	if key(l.Name, t.Name) {
		d.WriteMetaName(c, w, m.CustomName)
	}
	boolV(l.NameVisible, m.NameVisible)
	boolV(l.Silent, m.Silent)
	boolV(l.NoGravity, m.NoGravity)

	switch kind {
	case p.KindPlayer, p.KindLiving, p.KindArmorStand:
		byteV(l.HandState, m.HandState)
		if kind != p.KindArmorStand {
			floatV(l.Health, m.Health)
		}
		varV(l.EffectColor, m.EffectColor)
		varV(l.Arrows, m.Arrows)
	}
	switch kind {
	case p.KindPlayer:
		floatV(l.Absorption, m.Absorption)
		byteV(l.SkinParts, m.SkinParts)
		hand := byte(1)
		if m.LeftHanded {
			hand = 0
		}
		byteV(l.MainHand, hand)
	case p.KindArmorStand:
		byteV(l.StandFlags, m.StandFlags)
	case p.KindItem, p.KindThrown:
		// Of the thrown entities only potions carry their item.
		known := kind == p.KindItem || strings.HasSuffix(mcdata.ItemName(m.Item.ID), "_potion")
		if !m.Item.Empty() && known && key(l.Item, t.Slot) {
			d.WriteSlot(c, w, m.Item)
		}
	case p.KindArrow:
		var f byte
		if m.Critical {
			f = 1
		}
		byteV(l.Critical, f)
	case p.KindFishingHook:
		id := int32(0)
		if m.Hooked != 0 {
			id = m.Hooked + 1
		}
		varV(l.Hooked, id)
	case p.KindTNT:
		varV(l.Fuse, m.Fuse)
	case p.KindBoat:
		if i, wood := boatMeta(c.rel.Protocol, m.Wood); wood >= 0 {
			varV(i, wood)
		}
	}
	if d.MetaExtra != nil {
		d.MetaExtra(c, w, kind, m)
	}
	w.Byte(0xff)
}

// boatMeta is the index of the wood of a boat and the number of wood in a
// protocol; -1 if the version has no such field or wood (it shows oak).
func boatMeta(protocol int32, wood string) (index int, number int32) {
	woods := []string{"oak", "spruce", "birch", "jungle", "acacia", "dark_oak"}
	switch {
	case protocol >= 768: // 1.21.2: each wood is a type
		return -1, -1
	case protocol >= 762:
		woods = []string{"oak", "spruce", "birch", "jungle", "acacia", "cherry", "dark_oak", "mangrove", "bamboo"}
	case protocol >= 761:
		woods = append(woods, "mangrove", "bamboo")
	case protocol >= 759:
		woods = append(woods, "mangrove")
	}
	// The base entity gained fields in 1.10, 1.14 and 1.17.
	index = 11
	switch {
	case protocol < 210:
		index = 8
	case protocol < 477:
		index = 9
	case protocol < 755:
		index = 10
	}
	return index, int32(slices.Index(woods, wood))
}
