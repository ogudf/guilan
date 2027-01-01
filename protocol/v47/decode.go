package v47

import (
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
)

func decoding(d *v110.Dialect) {
	const s = p.StatePlay
	move := d.Decoder(s, "position_look")
	d.Read(s, "position_look", func(c *v110.Codec, r *p.Reader) p.Packet {
		pk := move(c, r)
		if m, ok := pk.(*p.PlayerMove); ok && r.Err == nil {
			if confirm, ok := Teleports(c).Answer(m.Pos); ok {
				return confirm
			}
		}
		return pk
	})
	d.Read(s, "settings", func(_ *v110.Codec, r *p.Reader) p.Packet {
		return &p.ClientSettings{Locale: r.String(16), ViewDistance: r.I8(), ChatMode: int32(r.I8()),
			ChatColors: r.Bool(), SkinParts: r.Byte(), MainHand: 1}
	})
	d.Read(s, "use_entity", func(_ *v110.Codec, r *p.Reader) p.Packet {
		u := &p.UseEntity{Target: r.VarInt(), Action: p.UseAction(r.VarInt())}
		switch u.Action {
		case p.UseInteract, p.UseAttack:
		case p.UseInteractAt:
			u.Point = p.Vec3{X: float64(v110.F32(r)), Y: float64(v110.F32(r)), Z: float64(v110.F32(r))}
		default:
			r.Err = p.ErrBad
		}
		return u
	})
	d.Read(s, "arm_animation", func(*v110.Codec, *p.Reader) p.Packet { return &p.ArmSwing{} })
	d.Read(s, "entity_action", func(_ *v110.Codec, r *p.Reader) p.Packet {
		r.VarInt() // own entity id
		a := &p.EntityAction{Action: p.ActionKind(r.VarInt()), Data: r.VarInt()}
		if a.Action == 6 { // there is no "stop jumping"
			a.Action = p.OpenHorseInventory
		}
		return a
	})
	d.Read(s, "window_click", func(c *v110.Codec, r *p.Reader) p.Packet {
		k := &p.ClickWindow{WindowID: r.Byte(), Slot: r.I16(), Button: r.I8()}
		r.I16() // action number
		k.Mode = int32(r.I8())
		c.Dialect().ReadSlot(c, r)
		return k
	})
	d.Read(s, "block_place", func(c *v110.Codec, r *p.Reader) p.Packet {
		pos := c.Dialect().ReadPosition(r)
		face := r.I8()
		c.Dialect().ReadSlot(c, r) // the server knows what is in the hand
		cursor := c.Dialect().ReadCursor(r)
		return Place(pos, face, cursor)
	})
}

// Place is what a Block Place of these releases means: without a face it is
// the use of the held item.
func Place(pos p.BlockPos, face int8, cursor p.Vec3) p.Packet {
	if face == -1 {
		return &p.UseItem{}
	}
	return &p.PlayerPlace{Pos: pos, Face: p.Face(face), Cursor: cursor}
}
