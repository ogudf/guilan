package v110

import (
	"math"

	p "github.com/ogudf/guilan/protocol"
)

// F32 reads a float and rejects NaN and infinity: nothing downstream expects
// them.
func F32(r *p.Reader) float32 {
	v := r.F32()
	finite(r, float64(v))
	return v
}

// F64 is F32 for doubles.
func F64(r *p.Reader) float64 {
	v := r.F64()
	finite(r, v)
	return v
}

func finite(r *p.Reader, v float64) {
	if (math.IsNaN(v) || math.IsInf(v, 0)) && r.Err == nil {
		r.Err = p.ErrBad
	}
}

func vec32r(r *p.Reader) p.Vec3 {
	return p.Vec3{X: float64(F32(r)), Y: float64(F32(r)), Z: float64(F32(r))}
}

// readPosition reads x, y, z, the order before 1.14.
func readPosition(r *p.Reader) p.BlockPos {
	v := r.I64()
	return p.BlockPos{X: int32(v >> 38), Y: int32(v << 26 >> 52), Z: int32(v << 38 >> 38)}
}

// readCursor reads the point of the face in sixteenths.
func readCursor(r *p.Reader) p.Vec3 {
	part := func() float64 { return float64(min(r.Byte(), 16)) / 16 }
	return p.Vec3{X: part(), Y: part(), Z: part()}
}

func decoding(d *Dialect) {
	const login, s = p.StateLogin, p.StatePlay
	d.Read(login, "login_start", func(_ *Codec, r *p.Reader) p.Packet { return &p.LoginStart{Name: r.String(16)} })
	d.Read(login, "encryption_begin", func(_ *Codec, r *p.Reader) p.Packet {
		return &p.EncryptionResponse{SharedSecret: r.ByteArray(256), VerifyToken: r.ByteArray(256)}
	})

	d.Read(s, "teleport_confirm", func(_ *Codec, r *p.Reader) p.Packet { return &p.TeleportConfirm{ID: r.VarInt()} })
	d.Read(s, "tab_complete", func(c *Codec, r *p.Reader) p.Packet {
		text := r.String(32500)
		c.mu.Lock()
		c.typed = text
		c.mu.Unlock()
		r.Rest() // "assume command" and the block looked at
		return &p.TabCompleteRequest{Text: text}
	})
	d.Read(s, "chat", func(_ *Codec, r *p.Reader) p.Packet { return &p.ChatMessage{Message: r.String(256)} })
	d.Read(s, "client_command", func(_ *Codec, r *p.Reader) p.Packet { return &p.ClientCommand{Action: r.VarInt()} })
	d.Read(s, "settings", func(_ *Codec, r *p.Reader) p.Packet {
		return &p.ClientSettings{Locale: r.String(16), ViewDistance: r.I8(), ChatMode: r.VarInt(),
			ChatColors: r.Bool(), SkinParts: r.Byte(), MainHand: r.VarInt()}
	})
	d.Read(s, "transaction", func(c *Codec, r *p.Reader) p.Packet {
		r.I8() // window
		action := r.I16()
		r.Bool()
		c.mu.Lock()
		defer c.mu.Unlock()
		ping, ok := c.pings[action]
		delete(c.pings, action)
		if !ok {
			return nil
		}
		return &p.Pong{ID: ping}
	})
	// Clicks carry a transaction number and the clicked item, no list of
	// changed slots. The server resends what it keeps.
	d.Read(s, "window_click", func(c *Codec, r *p.Reader) p.Packet {
		k := &p.ClickWindow{WindowID: r.Byte(), Slot: r.I16(), Button: r.I8()}
		r.I16() // action number
		k.Mode = r.VarInt()
		c.rel.d.ReadSlot(c, r)
		return k
	})
	d.Read(s, "close_window", func(_ *Codec, r *p.Reader) p.Packet { return &p.ClosedWindow{WindowID: r.Byte()} })
	d.Read(s, "custom_payload", func(_ *Codec, r *p.Reader) p.Packet {
		channel := r.String(32767)
		if channel == "MC|Brand" {
			channel = "minecraft:brand"
		}
		return &p.PluginMessage{Channel: channel, Data: append([]byte(nil), r.Rest()...)}
	})
	d.Read(s, "use_entity", func(_ *Codec, r *p.Reader) p.Packet {
		u := &p.UseEntity{Target: r.VarInt(), Action: p.UseAction(r.VarInt())}
		switch u.Action {
		case p.UseInteract:
			u.Hand = p.Hand(r.VarInt())
		case p.UseAttack:
		case p.UseInteractAt:
			u.Point = vec32r(r)
			u.Hand = p.Hand(r.VarInt())
		default:
			r.Err = p.ErrBad
		}
		return u
	})
	d.Read(s, "keep_alive", func(c *Codec, r *p.Reader) p.Packet {
		n := r.VarInt()
		c.mu.Lock()
		defer c.mu.Unlock()
		id, ok := c.alive[n]
		delete(c.alive, n)
		if !ok {
			return nil
		}
		return &p.KeepAliveResponse{ID: id}
	})
	d.Read(s, "position", func(_ *Codec, r *p.Reader) p.Packet {
		m := &p.PlayerMove{HasPos: true}
		m.Pos = p.Vec3{X: F64(r), Y: F64(r), Z: F64(r)}
		m.OnGround = r.Bool()
		return m
	})
	d.Read(s, "position_look", func(_ *Codec, r *p.Reader) p.Packet {
		m := &p.PlayerMove{HasPos: true, HasRot: true}
		m.Pos = p.Vec3{X: F64(r), Y: F64(r), Z: F64(r)}
		m.Yaw, m.Pitch, m.OnGround = F32(r), F32(r), r.Bool()
		return m
	})
	d.Read(s, "look", func(_ *Codec, r *p.Reader) p.Packet {
		return &p.PlayerMove{HasRot: true, Yaw: F32(r), Pitch: F32(r), OnGround: r.Bool()}
	})
	d.Read(s, "flying", func(_ *Codec, r *p.Reader) p.Packet { return &p.PlayerMove{OnGround: r.Bool()} })
	d.Read(s, "abilities", func(_ *Codec, r *p.Reader) p.Packet {
		flags := r.Byte()
		r.Rest() // speeds
		return &p.ClientAbilities{Flying: flags&2 != 0}
	})
	d.Read(s, "block_dig", func(c *Codec, r *p.Reader) p.Packet {
		return &p.PlayerDig{Status: p.DigStatus(r.VarInt()), Pos: c.rel.d.ReadPosition(r), Face: p.Face(r.I8())}
	})
	d.Read(s, "entity_action", func(_ *Codec, r *p.Reader) p.Packet {
		r.VarInt() // own entity id
		return &p.EntityAction{Action: p.ActionKind(r.VarInt()), Data: r.VarInt()}
	})
	d.Read(s, "held_item_slot", func(_ *Codec, r *p.Reader) p.Packet { return &p.HeldSlot{Slot: r.I16()} })
	d.Read(s, "set_creative_slot", func(c *Codec, r *p.Reader) p.Packet {
		return &p.CreativeSlot{Slot: r.I16(), Item: c.rel.d.ReadSlot(c, r)}
	})
	d.Read(s, "arm_animation", func(_ *Codec, r *p.Reader) p.Packet { return &p.ArmSwing{Hand: p.Hand(r.VarInt())} })
	d.Read(s, "spectate", func(_ *Codec, r *p.Reader) p.Packet { return &p.SpectateTeleport{Target: r.UUID()} })
	d.Read(s, "block_place", func(c *Codec, r *p.Reader) p.Packet {
		b := &p.PlayerPlace{Pos: c.rel.d.ReadPosition(r), Face: p.Face(r.VarInt()), Hand: p.Hand(r.VarInt())}
		b.Cursor = c.rel.d.ReadCursor(r)
		return b
	})
	d.Read(s, "use_item", func(_ *Codec, r *p.Reader) p.Packet { return &p.UseItem{Hand: p.Hand(r.VarInt())} })
}
