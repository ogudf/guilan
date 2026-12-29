package v775

import (
	"math"

	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
)

func (g *release) serverbound(d *v110.Dialect) {
	// 26.1 split Use Entity: attacking has its own packet and the rest is
	// always an interaction at a point.
	d.Read(play, "attack", func(_ *v110.Codec, r *p.Reader) p.Packet {
		return &p.UseEntity{Target: r.VarInt(), Action: p.UseAttack}
	})
	d.Read(play, "use_entity", func(_ *v110.Codec, r *p.Reader) p.Packet {
		u := &p.UseEntity{Target: r.VarInt(), Action: p.UseInteract, Hand: p.Hand(r.VarInt())}
		u.Point = readVec3(r)
		u.Sneaking = r.Bool()
		return u
	})
	// Nothing in the game reacts to these.
	d.Read(play, "spectate_entity", nil)
	d.Read(play, "spectator_action", nil)
	if g.version < release263 {
		return
	}
	d.Read(play, "punch", func(*v110.Codec, *p.Reader) p.Packet { return &p.ArmSwing{Hand: p.MainHand} })
	// The client also reports where it ended up; movement follows.
	d.Read(play, "teleport_confirm", func(_ *v110.Codec, r *p.Reader) p.Packet {
		pk := &p.TeleportConfirm{ID: r.VarInt()}
		for _, f := range [5]float64{r.F64(), r.F64(), r.F64(), float64(r.F32()), float64(r.F32())} {
			if (math.IsNaN(f) || math.IsInf(f, 0)) && r.Err == nil {
				r.Err = p.ErrBad
			}
		}
		return pk
	})
	// 26.3 inserted "change destroy direction" as action 1, and 26.4 "cancel
	// use item" (stop without releasing) as 7: the server drops item use
	// itself when the held item changes.
	dig := d.Decoder(play, "block_dig")
	d.Read(play, "block_dig", func(c *v110.Codec, r *p.Reader) p.Packet {
		action := r.VarInt()
		if r.Err != nil {
			return nil
		}
		switch {
		case action == 1, action == 7 && g.version >= release264:
			r.B = nil
			return nil
		case action > 7 && g.version >= release264:
			action -= 2
		case action > 1:
			action--
		}
		w := &p.Writer{}
		w.VarInt(action)
		w.Bytes(r.B)
		body := &p.Reader{B: w.B}
		pk := dig(c, body)
		r.B, r.Err = body.B, body.Err
		return pk
	})
}

// readVec3 reads the packed vector of 1.21.9: three 15 bit fractions of a
// shared integer scale.
func readVec3(r *p.Reader) p.Vec3 {
	first := r.Byte()
	if first == 0 {
		return p.Vec3{}
	}
	bits := uint64(first) | uint64(r.Byte())<<8 | uint64(uint32(r.I32()))<<16
	scale := uint64(first & 3)
	if first&4 != 0 {
		scale |= uint64(uint32(r.VarInt())) << 2
	}
	axis := func(i int) float64 {
		f := min(float64(bits>>(3+15*i)&32767), 32766)
		return (f*2/32766 - 1) * float64(scale)
	}
	return p.Vec3{X: axis(0), Y: axis(1), Z: axis(2)}
}
