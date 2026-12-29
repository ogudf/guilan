package v767

import (
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
)

// sneakKey is the last reported state of the sneak key of a connection.
type sneakKey struct{}

// serverbound reads what 1.21 changed. Items are read by v763.
func (g *release) serverbound(d *v110.Dialect) {
	// Client Settings gained the particle status in 1.21.2, Use Item the
	// rotation in 1.21.
	longer := map[string]int{"use_item": 8}
	if g.version >= release1212 {
		longer["settings"] = 1
	}
	for name, size := range longer {
		parent := d.Decoder(play, name)
		d.Read(play, name, func(c *v110.Codec, r *p.Reader) p.Packet {
			pk := parent(c, r)
			if r.Err == nil {
				r.Bytes(size)
			}
			return pk
		})
	}
	if g.version < release1212 {
		return
	}
	// The boolean "on ground" became flags: 1 on ground, 2 against a wall.
	for _, name := range []string{"position", "position_look", "look", "flying"} {
		parent := d.Decoder(play, name)
		d.Read(play, name, func(c *v110.Codec, r *p.Reader) p.Packet {
			flags := byte(0)
			if len(r.B) > 0 {
				flags = r.B[len(r.B)-1]
			}
			pk := parent(c, r)
			if m, ok := pk.(*p.PlayerMove); ok {
				m.OnGround = flags&1 != 0
			}
			return pk
		})
	}
	// "Hit the world border" comes before the sequence number.
	place := d.Decoder(play, "block_place")
	d.Read(play, "block_place", func(c *v110.Codec, r *p.Reader) p.Packet {
		at := len(r.B) - 1 // the last byte of the VarInt
		for at > 0 && r.B[at-1]&0x80 != 0 {
			at--
		}
		if at < 1 {
			r.Err = p.ErrBad
			return nil
		}
		b := append(append([]byte(nil), r.B[:at-1]...), r.B[at:]...)
		r.B = nil
		body := &p.Reader{B: b}
		pk := place(c, body)
		r.Err = body.Err
		return pk
	})
	if g.version < release1216 {
		return
	}
	// Sneaking left the entity actions, which were renumbered: it is a bit of
	// the input now.
	actions := []p.ActionKind{p.LeaveBed, p.StartSprinting, p.StopSprinting, p.StartHorseJump,
		p.StopHorseJump, p.OpenHorseInventory, p.StartElytra}
	d.Read(play, "entity_action", func(_ *v110.Codec, r *p.Reader) p.Packet {
		r.VarInt() // own entity
		a, data := r.VarInt(), r.VarInt()
		if a < 0 || int(a) >= len(actions) {
			r.Err = p.ErrBad
			return nil
		}
		return &p.EntityAction{Action: actions[a], Data: data}
	})
	d.Read(play, "player_input", func(c *v110.Codec, r *p.Reader) p.Packet {
		sneak := r.Byte()&0x20 != 0
		last := c.Local(sneakKey{}, func() any { return new(bool) }).(*bool)
		if r.Err != nil || *last == sneak {
			return nil
		}
		*last = sneak // only the reader gets here
		a := &p.EntityAction{Action: p.StopSneaking}
		if sneak {
			a.Action = p.StartSneaking
		}
		return a
	})
}
