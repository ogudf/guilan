package v754

import (
	"strings"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
)

// dimension is NBT since 1.16.2, the name of the dimension type before.
func dimension(c *v110.Codec, w *p.Writer) {
	if c.Protocol() >= nbtDimension {
		w.Bytes(tables(c.Protocol()).Dimension)
		return
	}
	w.String("minecraft:overworld")
}

func join(c *v110.Codec, v *p.JoinGame) ([][]byte, error) {
	w := c.Packet("login")
	w.I32(v.EntityID)
	if c.Protocol() >= nbtDimension {
		w.Bool(false) // hardcore
	}
	w.Byte(byte(v.GameMode))
	w.I8(-1) // no previous game mode
	w.VarInt(int32(len(v.Worlds)))
	for _, n := range v.Worlds {
		w.String(n)
	}
	w.Bytes(tables(c.Protocol()).Codec)
	dimension(c, w)
	w.String(v.World)
	w.I64(0) // hashed seed
	if c.Protocol() >= nbtDimension {
		w.VarInt(v.MaxPlayers)
	} else {
		w.Byte(byte(max(0, min(v.MaxPlayers, 255))))
	}
	w.VarInt(v.ViewDistance)
	w.Bool(false) // reduced debug info
	w.Bool(true)  // respawn screen
	w.Bool(false) // debug world
	w.Bool(v.Flat)
	return v110.One(w)
}

// respawn drops the old world because its name differs: no round trip through
// another dimension.
func respawn(c *v110.Codec, v *p.Respawn) ([][]byte, error) {
	w := c.Packet("respawn")
	dimension(c, w)
	w.String(v.World)
	w.I64(0) // hashed seed
	w.Byte(byte(v.GameMode))
	w.Byte(byte(v.Previous))
	w.Bool(false) // debug world
	w.Bool(v.Flat)
	w.Bool(v.KeepMeta)
	return v110.One(w)
}

// packets sets the packets whose layout changed or that are new.
func packets(d *v110.Dialect) {
	const s = p.StatePlay
	v110.On(d, p.StateLogin, func(c *v110.Codec, v *p.LoginSuccess) ([][]byte, error) {
		w := c.PacketIn(p.StateLogin, "success")
		w.UUID(v.UUID)
		w.String(v.Name)
		return v110.One(w)
	})
	v110.On(d, s, join)
	v110.On(d, s, respawn)
	v110.On(d, s, func(c *v110.Codec, v *p.Chat) ([][]byte, error) {
		w := c.Packet("chat")
		w.String(d.Text(v.Message))
		w.I8(v.Position)
		w.UUID(v.Sender)
		return v110.One(w)
	})
	// All the slots in one packet, the top bit telling that another follows.
	v110.On(d, s, func(c *v110.Codec, v *p.EntityEquipment) ([][]byte, error) {
		items := make([]p.EquipmentItem, 0, len(v.Items))
		for _, e := range v.Items {
			if e.Slot < p.EquipBody {
				items = append(items, e)
			}
		}
		if len(items) == 0 {
			return nil, nil
		}
		w := c.Packet("entity_equipment")
		w.VarInt(v.EntityID)
		for i, e := range items {
			slot := byte(e.Slot)
			if i < len(items)-1 {
				slot |= 0x80
			}
			w.Byte(slot)
			d.WriteSlot(c, w, e.Item)
		}
		return v110.One(w)
	})
	// Attributes go by their own names.
	v110.On(d, s, func(c *v110.Codec, v *p.EntityAttributes) ([][]byte, error) {
		w := c.Packet("entity_update_attributes")
		w.VarInt(v.EntityID)
		w.I32(int32(len(v.Attributes)))
		for _, a := range v.Attributes {
			w.String("minecraft:" + strings.TrimPrefix(a.Key, "minecraft:"))
			w.F64(a.Value)
			w.VarInt(int32(len(a.Modifiers)))
			for _, m := range a.Modifiers {
				w.UUID(m.UUID)
				w.F64(m.Amount)
				w.I8(m.Operation)
			}
		}
		return v110.One(w)
	})
	// The smithing table came before the smoker: the numbers are the guilan's.
	v110.On(d, s, func(c *v110.Codec, v *p.OpenWindow) ([][]byte, error) {
		w := c.Packet("open_window")
		w.VarInt(int32(v.WindowID))
		w.VarInt(int32(v.Type))
		w.String(d.Text(v.Title))
		return v110.One(w)
	})
	// Lightning is an entity like any other.
	spawn := v110.EncoderOf[p.SpawnEntity](d, s)
	v110.On(d, s, func(c *v110.Codec, v *p.SpawnEntity) ([][]byte, error) {
		if v.Type != mcdata.EntityID("lightning_bolt") {
			return spawn(c, v)
		}
		id, ok := c.EntityType(v.Type)
		if !ok {
			return nil, nil
		}
		w := c.Packet("spawn_entity")
		w.VarInt(v.EntityID)
		w.UUID(v.UUID)
		w.VarInt(id)
		w.F64(v.Loc.X)
		w.F64(v.Loc.Y)
		w.F64(v.Loc.Z)
		w.Angle(v.Loc.Pitch)
		w.Angle(v.Loc.Yaw)
		w.I32(0)                 // data
		w.Bytes(make([]byte, 6)) // velocity
		return v110.One(w)
	})
	v110.On(d, s, chunk)
	blocks := v110.EncoderOf[p.MultiBlockChange](d, s)
	v110.On(d, s, func(c *v110.Codec, v *p.MultiBlockChange) ([][]byte, error) {
		if c.Protocol() < nbtDimension || len(v.Changes) == 0 {
			return blocks(c, v)
		}
		w := c.Packet("multi_block_change")
		at := v.Changes[0].Pos
		w.I64(int64(at.X>>4&0x3fffff)<<42 | int64(at.Z>>4&0x3fffff)<<20 | int64(at.Y>>4&0xfffff))
		w.Bool(false) // trust edges: do not skip light
		w.VarInt(int32(len(v.Changes)))
		for _, b := range v.Changes {
			local := int64(b.Pos.X&15)<<8 | int64(b.Pos.Z&15)<<4 | int64(b.Pos.Y&15)
			w.VarLong(int64(c.State(b.State))<<12 | local)
		}
		return v110.One(w)
	})
	use := d.Decoder(s, "use_entity")
	d.Read(s, "use_entity", func(c *v110.Codec, r *p.Reader) p.Packet {
		pk := use(c, r)
		if u, ok := pk.(*p.UseEntity); ok {
			u.Sneaking = r.Bool()
		}
		return pk
	})
}
