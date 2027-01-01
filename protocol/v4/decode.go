package v4

import (
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
	"github.com/ogudf/guilan/protocol/v47"
)

// block reads a block as an int, a byte and an int.
func block(r *p.Reader) p.BlockPos {
	return p.BlockPos{X: r.I32(), Y: int32(r.Byte()), Z: r.I32()}
}

// position reads x, the feet, the eyes and z.
func position(r *p.Reader) p.Vec3 {
	x, y := v110.F64(r), v110.F64(r)
	v110.F64(r) // eyes
	return p.Vec3{X: x, Y: y, Z: v110.F64(r)}
}

func decoding(d *v110.Dialect) {
	const s = p.StatePlay
	d.Read(s, "keep_alive", func(_ *v110.Codec, r *p.Reader) p.Packet {
		return &p.KeepAliveResponse{ID: int64(r.I32())}
	})
	d.Read(s, "position", func(_ *v110.Codec, r *p.Reader) p.Packet {
		m := &p.PlayerMove{HasPos: true, Pos: position(r)}
		m.OnGround = r.Bool()
		return m
	})
	d.Read(s, "position_look", func(c *v110.Codec, r *p.Reader) p.Packet {
		m := &p.PlayerMove{HasPos: true, HasRot: true, Pos: position(r)}
		m.Yaw, m.Pitch, m.OnGround = v110.F32(r), v110.F32(r), r.Bool()
		if confirm, ok := v47.Teleports(c).Answer(m.Pos); ok && r.Err == nil {
			return confirm
		}
		return m
	})
	d.Read(s, "settings", func(_ *v110.Codec, r *p.Reader) p.Packet {
		v := &p.ClientSettings{Locale: r.String(16), ViewDistance: r.I8(), ChatMode: int32(r.I8()),
			ChatColors: r.Bool(), SkinParts: 0x7f, MainHand: 1}
		r.Byte() // difficulty
		r.Bool() // cape
		return v
	})
	d.Read(s, "client_command", func(_ *v110.Codec, r *p.Reader) p.Packet {
		return &p.ClientCommand{Action: int32(r.I8())}
	})
	d.Read(s, "use_entity", func(_ *v110.Codec, r *p.Reader) p.Packet {
		u := &p.UseEntity{Target: r.I32(), Action: p.UseAction(r.I8())}
		switch u.Action {
		case p.UseInteract, p.UseAttack:
		case p.UseInteractAt:
			u.Point = p.Vec3{X: float64(v110.F32(r)), Y: float64(v110.F32(r)), Z: float64(v110.F32(r))}
		default:
			r.Err = p.ErrBad
		}
		return u
	})
	d.Read(s, "arm_animation", func(_ *v110.Codec, r *p.Reader) p.Packet {
		r.I32() // own entity id
		r.I8()
		return &p.ArmSwing{}
	})
	d.Read(s, "entity_action", func(_ *v110.Codec, r *p.Reader) p.Packet {
		r.I32()                        // own entity id
		action := p.ActionKind(r.I8()) // counted from 1
		a := &p.EntityAction{Action: action - 1, Data: r.I32()}
		if a.Action == 6 {
			a.Action = p.OpenHorseInventory
		}
		return a
	})
	d.Read(s, "block_dig", func(_ *v110.Codec, r *p.Reader) p.Packet {
		return &p.PlayerDig{Status: p.DigStatus(r.I8()), Pos: block(r), Face: p.Face(r.I8())}
	})
	d.Read(s, "block_place", func(c *v110.Codec, r *p.Reader) p.Packet {
		pos := block(r)
		face := r.I8()
		c.Dialect().ReadSlot(c, r)
		return v47.Place(pos, face, c.Dialect().ReadCursor(r))
	})
	d.Read(s, "custom_payload", func(_ *v110.Codec, r *p.Reader) p.Packet {
		channel := r.String(64)
		n := r.I16()
		if n < 0 {
			r.Err = p.ErrBad
			return nil
		}
		data := append([]byte(nil), r.Bytes(int(n))...)
		if channel == "MC|Brand" { // the later releases put its length first
			var w p.Writer
			w.String(string(data))
			channel, data = "minecraft:brand", w.B
		}
		return &p.PluginMessage{Channel: channel, Data: data}
	})
}
