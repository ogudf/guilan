package v47

import (
	"strings"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
)

// Metadata value types: a header byte holds the type above the index. There is
// no VarInt and no boolean.
const (
	metaByte   = 0
	metaShort  = 1
	metaInt    = 2
	metaFloat  = 3
	metaString = 4
	metaSlot   = 5
	metaEnd    = 0x7f
)

// MetaIndexes is the index of each metadata field, negative if the release has
// none.
type MetaIndexes struct {
	Flags, Name, NameVisible, Silent int
	Health, EffectColor, Arrows      int // living
	Absorption, SkinParts            int // player
	StandFlags, Item, Critical       int
	Mob                              int // index of Variant.Offset 0
	PlayerName                       int // 0 unless players show a custom name
}

var layout = MetaIndexes{Flags: 0, Name: 2, NameVisible: 3, Silent: 4,
	Health: 6, EffectColor: 7, Arrows: 9, Absorption: 17, SkinParts: 10,
	StandFlags: 10, Item: 10, Critical: 16, Mob: 10}

func meta(w *p.Writer, index, kind int) bool {
	if index < 0 {
		return false
	}
	w.Byte(byte(kind<<5 | index))
	return true
}

// variantIndexes are where the mobs that are metadata of another keep it: the
// offsets of 1.9 do not match the indexes of these releases.
var variantIndexes = map[string]int{"skeleton": 13, "zombie": 13, "horse": 19, "guardian": 16}

func writeVariant(w *p.Writer, v v110.Variant, _ *MetaIndexes) {
	switch v.As {
	case "guardian": // the elder bit of an int of flags
		meta(w, variantIndexes[v.As], metaInt)
		w.I32(v.Value)
	case "horse", "skeleton", "zombie":
		// Of a zombie the byte says villager.
		meta(w, variantIndexes[v.As], metaByte)
		w.Byte(byte(v.Value))
	}
}

// WriteMeta writes the metadata list of an entity, end mark included.
func WriteMeta(c *v110.Codec, w *p.Writer, kind p.EntityKind, m *p.Metadata, l *MetaIndexes) {
	byteV := func(i int, v byte) {
		if meta(w, i, metaByte) {
			w.Byte(v)
		}
	}
	intV := func(i int, v int32) {
		if meta(w, i, metaInt) {
			w.I32(v)
		}
	}
	floatV := func(i int, v float32) {
		if meta(w, i, metaFloat) {
			w.F32(v)
		}
	}
	// Bit 4 is "using the item": swimming, glowing and elytra came later.
	flags := m.Flags &^ (p.FlagSwimming | p.FlagGlowing | p.FlagElytra)
	living := kind == p.KindPlayer || kind == p.KindLiving
	if living && m.HandState&p.HandActive != 0 {
		flags |= 0x10
	}
	byteV(l.Flags, flags)

	// The name shares its index with fields of other classes: only mobs and
	// armor stands have it.
	if kind == p.KindLiving || kind == p.KindArmorStand || kind == p.KindPlayer && l.PlayerName != 0 {
		name := ""
		if m.CustomName != nil {
			name = m.CustomName.Legacy()
		}
		if meta(w, l.Name, metaString) {
			w.String(name)
		}
		var visible byte
		if m.NameVisible {
			visible = 1
		}
		byteV(l.NameVisible, visible)
	}
	var silent byte
	if m.Silent {
		silent = 1
	}
	byteV(l.Silent, silent)

	if living {
		floatV(l.Health, m.Health)
		intV(l.EffectColor, m.EffectColor)
		byteV(l.Arrows, byte(m.Arrows))
	}
	switch kind {
	case p.KindPlayer:
		floatV(l.Absorption, m.Absorption)
		byteV(l.SkinParts, m.SkinParts)
	case p.KindArmorStand:
		byteV(l.StandFlags, m.StandFlags)
	case p.KindItem, p.KindThrown:
		// Of the thrown entities only potions carry their item.
		known := kind == p.KindItem || strings.HasSuffix(mcdata.ItemName(m.Item.ID), "_potion")
		if !m.Item.Empty() && known && meta(w, l.Item, metaSlot) {
			c.Dialect().WriteSlot(c, w, m.Item)
		}
	case p.KindArrow:
		var f byte
		if m.Critical {
			f = 1
		}
		byteV(l.Critical, f)
	}
	w.Byte(metaEnd)
}
