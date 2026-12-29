package v498

import (
	"strings"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
)

// writePosition writes x, z, y, the order since 1.14.
func writePosition(w *p.Writer, v p.BlockPos) {
	w.I64(int64(uint64(v.X&0x3ffffff)<<38 | uint64(v.Z&0x3ffffff)<<12 | uint64(v.Y&0xfff)))
}

func readPosition(r *p.Reader) p.BlockPos {
	v := r.I64()
	return p.BlockPos{X: int32(v >> 38), Y: int32(v << 52 >> 52), Z: int32(v << 26 >> 38)}
}

// itemTag makes the lore components, as the name already is.
func itemTag(old func(*v110.Codec, p.ItemStack) p.Compound) func(*v110.Codec, p.ItemStack) p.Compound {
	return func(c *v110.Codec, s p.ItemStack) p.Compound {
		tag := old(c, s)
		if len(s.Lore) == 0 {
			return tag
		}
		lore := make([]any, len(s.Lore))
		for i, t := range s.Lore {
			t.NoItalic = true
			lore[i] = c.Dialect().Text(t)
		}
		tag["display"].(p.Compound)["Lore"] = lore
		return tag
	}
}

// blockEntity adds the bell and the campfire, which 1.14 draws through one.
func blockEntity(old func(*v110.Codec, uint16, p.BlockPos) (p.Compound, byte),
) func(*v110.Codec, uint16, p.BlockPos) (p.Compound, byte) {
	return func(c *v110.Codec, state uint16, pos p.BlockPos) (p.Compound, byte) {
		var kind string
		switch mcdata.BlockName(mcdata.Legacy(mcdata.ShowState(c.Protocol(), state))) {
		case "bell":
			kind = "bell"
		case "campfire", "soul_campfire":
			kind = "campfire"
		default:
			return old(c, state, pos)
		}
		return p.Compound{"id": "minecraft:" + kind, "x": pos.X, "y": pos.Y, "z": pos.Z}, 0
	}
}

// Poses 1.14 does not number as the guilan (1.17) does.
const (
	poseLongJump = 6
	poseDying    = 7
	caves        = 755 // 1.17
)

// metadata makes room for the pose (6) and the bed of a sleeper (12), and gives
// every thrown entity its item.
func metadata(d *v110.Dialect) {
	d.Meta.Insert(6)
	d.Meta.Insert(12)
	const pose, typePose = 6, 18
	extra := d.MetaExtra
	d.MetaExtra = func(c *v110.Codec, w *p.Writer, kind p.EntityKind, m *p.Metadata) {
		if extra != nil {
			extra(c, w, kind, m)
		}
		v := m.Pose
		switch {
		case c.Protocol() >= caves: // 1.17 numbers them as the guilan
		case v == poseLongJump:
			v = 0
		case v == poseDying:
			v = poseLongJump
		}
		w.Byte(pose)
		if t := d.MetaTypes.Pose; t != 0 { // renumbered since 1.19.3
			w.Byte(t)
		} else {
			w.Byte(typePose)
		}
		w.VarInt(v)
		// The older handler only sends the item of potions.
		if kind == p.KindThrown && !m.Item.Empty() && !potion(m.Item.ID) {
			w.Byte(byte(d.Meta.Item))
			w.Byte(d.MetaTypes.Slot)
			d.WriteSlot(c, w, m.Item)
		}
	}
}

func potion(item int32) bool { return strings.HasSuffix(mcdata.ItemName(item), "_potion") }
