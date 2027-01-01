package v47

import (
	"math"
	"strings"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
)

// Fixed is a coordinate in the 32nds of a block of these releases.
func Fixed(v float64) int32 { return int32(math.Floor(v * 32)) }

// Vec writes a position in fixed point.
func Vec(w *p.Writer, v p.Vec3) { w.I32(Fixed(v.X)); w.I32(Fixed(v.Y)); w.I32(Fixed(v.Z)) }

// Velocity writes blocks per tick as the three shorts of the wire.
func Velocity(w *p.Writer, v p.Vec3) {
	for _, x := range [3]float64{v.X, v.Y, v.Z} {
		w.I16(int16(max(-3.9, min(x, 3.9)) * 8000))
	}
}

// named sets a play packet written by body into one wire packet.
func named[T any](d *v110.Dialect, name string, body func(c *v110.Codec, w *p.Writer, v *T)) {
	v110.On(d, p.StatePlay, func(c *v110.Codec, v *T) ([][]byte, error) {
		w := c.Packet(name)
		body(c, w, v)
		return v110.One(w)
	})
}

func encoding(d *v110.Dialect) {
	const s = p.StatePlay
	v110.Drop[p.BossBar](d, s)
	v110.Drop[p.SetCooldown](d, s)

	named(d, "position", func(c *v110.Codec, w *p.Writer, v *p.PlayerPosition) {
		Teleports(c).Sent(v.TeleportID, v.Loc.Vec3)
		w.F64(v.Loc.X)
		w.F64(v.Loc.Y)
		w.F64(v.Loc.Z)
		w.F32(v.Loc.Yaw)
		w.F32(v.Loc.Pitch)
		w.Byte(0) // absolute
	})
	v110.On(d, s, encodeChunk)
	v110.On(d, s, func(c *v110.Codec, v *p.UnloadChunk) ([][]byte, error) {
		// A full chunk without sections unloads it.
		w := c.Packet("map_chunk")
		w.I32(v.X)
		w.I32(v.Z)
		w.Bool(true)
		w.U16(0)
		w.VarInt(0)
		return v110.One(w)
	})
	v110.On(d, s, func(c *v110.Codec, v *p.Sound) ([][]byte, error) {
		name := mcdata.Show(mcdata.SoundContent, c.Protocol(), strings.TrimPrefix(v.Name, "minecraft:"))
		if name = c.Dialect().SoundName(name); name == "" {
			return nil, nil
		}
		w := c.Packet("named_sound_effect")
		w.String(name)
		w.I32(int32(v.Pos.X * 8))
		w.I32(int32(v.Pos.Y * 8))
		w.I32(int32(v.Pos.Z * 8))
		w.F32(v.Volume)
		c.Dialect().WritePitch(w, v.Pitch)
		return v110.One(w)
	})
	// 1.8 knows no collision rule.
	named(d, "teams", func(c *v110.Codec, w *p.Writer, v *p.Teams) {
		w.String(v.Name)
		w.I8(v.Mode)
		if v.Mode == 0 || v.Mode == 2 {
			prefix, suffix := v110.Affixes(v.Prefix, v.Suffix)
			w.String(v110.Short(v.DisplayName, 32))
			w.String(prefix)
			w.String(suffix)
			var flags int8
			if v.FriendlyFire {
				flags |= 1
			}
			if v.SeeInvisible {
				flags |= 2
			}
			w.I8(flags)
			tag := v.NameTag
			if tag == "" {
				tag = "always"
			}
			w.String(tag)
			color, ok := v110.ColorNumber(v.Color)
			if !ok {
				color = -1
			}
			w.I8(color)
		}
		if v.Mode == 0 || v.Mode == 3 || v.Mode == 4 {
			w.VarInt(int32(len(v.Members)))
			for _, m := range v.Members {
				w.String(m)
			}
		}
	})
	entities(d)
	windows(d)
}

// riders are the passengers of each vehicle, to take them off later.
type riders map[int32][]int32

type ridersKey struct{}

// Riders returns the Attach Entity changes a SetPassengers asks for, as pairs
// of rider and vehicle, -1 to get off. Only one rider per vehicle is shown.
func Riders(c *v110.Codec, v *p.SetPassengers) (changes [][2]int32) {
	m := c.Local(ridersKey{}, func() any { return riders{} }).(riders)
	var now []int32
	if len(v.Passengers) > 0 {
		now = []int32{v.Passengers[0]}
	}
	for _, old := range m[v.EntityID] {
		if len(now) == 0 || now[0] != old {
			changes = append(changes, [2]int32{old, -1})
		}
	}
	for _, id := range now {
		changes = append(changes, [2]int32{id, v.EntityID})
	}
	if delete(m, v.EntityID); now != nil {
		m[v.EntityID] = now
	}
	return changes
}

// encodeSpawn writes Spawn Object; only one with data carries a velocity.
func encodeSpawn(c *v110.Codec, v *p.SpawnEntity) ([][]byte, error) {
	d := c.Dialect()
	if v.Type == mcdata.EntityID("lightning_bolt") {
		w := c.Packet("spawn_entity_weather")
		w.VarInt(v.EntityID)
		w.I8(1)
		Vec(w, v.Loc.Vec3)
		return v110.One(w)
	}
	id, ok := mcdata.ResolveEntity(v.Type, func(t int32) (int32, bool) {
		id, ok := d.Objects[mcdata.Show(mcdata.EntityContent, c.Protocol(), mcdata.EntityName(t))]
		return id, ok
	})
	if !ok {
		return nil, nil
	}
	data := v.Data
	if data == 0 {
		data = v110.MinecartData(mcdata.EntityName(v.Type))
	}
	if v.Type == mcdata.EntityID("falling_block") {
		if int(data) >= mcdata.States() {
			return nil, nil
		}
		data = d.BlockData(c.State(uint16(data)))
	}
	w := c.Packet("spawn_entity")
	w.VarInt(v.EntityID)
	w.I8(int8(id))
	Vec(w, v.Loc.Vec3)
	w.Angle(v.Loc.Pitch)
	w.Angle(v.Loc.Yaw)
	w.I32(data)
	if data != 0 {
		Velocity(w, v.Velocity)
	}
	return v110.One(w)
}

// SpawnMob writes Spawn Mob up to the metadata, and the metadata; nil if the
// release has nothing for the mob.
func SpawnMob(c *v110.Codec, v *p.SpawnLiving, layout *MetaIndexes) *p.Writer {
	d := c.Dialect()
	kind := v.Type
	variant, isVariant := d.Variants[mcdata.EntityName(kind)]
	if isVariant {
		kind = mcdata.EntityID(variant.As)
	}
	id, ok := c.EntityType(kind)
	if !ok {
		return nil
	}
	w := c.Packet("spawn_entity_living")
	w.VarInt(v.EntityID)
	w.Byte(byte(id))
	Vec(w, v.Loc.Vec3)
	w.Angle(v.Loc.Yaw)
	w.Angle(v.Loc.Pitch)
	w.Angle(v.HeadYaw)
	Velocity(w, v.Velocity)
	// An empty list is not safe with these clients: flags go always.
	meta(w, layout.Flags, metaByte)
	w.Byte(0)
	if isVariant {
		writeVariant(w, variant, layout)
	}
	w.Byte(metaEnd)
	return w
}

func entities(d *v110.Dialect) {
	const s = p.StatePlay
	v110.On(d, s, encodeSpawn)
	v110.On(d, s, func(c *v110.Codec, v *p.SpawnLiving) ([][]byte, error) {
		if w := SpawnMob(c, v, &layout); w != nil {
			return v110.One(w)
		}
		return nil, nil
	})
	named(d, "named_entity_spawn", func(c *v110.Codec, w *p.Writer, v *p.SpawnPlayer) {
		w.VarInt(v.EntityID)
		w.UUID(v.UUID)
		Vec(w, v.Loc.Vec3)
		w.Angle(v.Loc.Yaw)
		w.Angle(v.Loc.Pitch)
		w.I16(0) // item in hand: equipment follows
		meta(w, layout.Flags, metaByte)
		w.Byte(0)
		w.Byte(metaEnd)
	})
	v110.On(d, s, func(c *v110.Codec, v *p.EntityMove) ([][]byte, error) {
		var move [3]int32
		if v.HasPos {
			from := [3]float64{v.From.X, v.From.Y, v.From.Z}
			for i, to := range [3]float64{v.To.X, v.To.Y, v.To.Z} {
				move[i] = Fixed(to) - Fixed(from[i])
				if move[i] < -128 || move[i] > 127 { // too far for a byte
					return c.Encode(s, &p.EntityTeleport{EntityID: v.EntityID, OnGround: v.OnGround,
						Loc: p.Location{Vec3: v.To, Yaw: v.Yaw, Pitch: v.Pitch}})
				}
			}
		}
		rot := v.HasRot || !v.HasPos
		name := "entity_look"
		switch {
		case v.HasPos && v.HasRot:
			name = "entity_move_look"
		case v.HasPos:
			name = "rel_entity_move"
		}
		w := c.Packet(name)
		w.VarInt(v.EntityID)
		if v.HasPos {
			for _, m := range move {
				w.I8(int8(m))
			}
		}
		if rot {
			w.Angle(v.Yaw)
			w.Angle(v.Pitch)
		}
		w.Bool(v.OnGround)
		return v110.One(w)
	})
	named(d, "entity_teleport", func(c *v110.Codec, w *p.Writer, v *p.EntityTeleport) {
		w.VarInt(v.EntityID)
		Vec(w, v.Loc.Vec3)
		w.Angle(v.Loc.Yaw)
		w.Angle(v.Loc.Pitch)
		w.Bool(v.OnGround)
	})
	v110.On(d, s, func(c *v110.Codec, v *p.EntityStatus) ([][]byte, error) {
		if v.Status >= p.StatusShieldBlock { // shields and totems
			return nil, nil
		}
		w := c.Packet("entity_status")
		w.I32(v.EntityID)
		w.I8(v.Status)
		return v110.One(w)
	})
	named(d, "animation", func(c *v110.Codec, w *p.Writer, v *p.Animation) {
		kind := v.Kind
		if kind == 3 { // the other hand
			kind = 0
		}
		w.VarInt(v.EntityID)
		w.Byte(kind)
	})
	named(d, "entity_metadata", func(c *v110.Codec, w *p.Writer, v *p.EntityMetadata) {
		w.VarInt(v.EntityID)
		WriteMeta(c, w, v.Kind, &v.Meta, &layout)
	})
	v110.On(d, s, func(c *v110.Codec, v *p.EntityEffect) ([][]byte, error) {
		effect, ok := c.Effect(v.Effect)
		if !ok {
			return nil, nil
		}
		w := c.Packet("entity_effect")
		w.VarInt(v.EntityID)
		w.I8(effect)
		w.I8(v.Amplifier)
		w.VarInt(v.Ticks)
		w.Bool(v.Flags&2 == 0) // hide particles
		return v110.One(w)
	})
	named(d, "collect", func(c *v110.Codec, w *p.Writer, v *p.CollectItem) {
		w.VarInt(v.Collected)
		w.VarInt(v.Collector)
	})
	v110.On(d, s, func(c *v110.Codec, v *p.SetPassengers) ([][]byte, error) {
		var out [][]byte
		for _, change := range Riders(c, v) {
			w := c.Packet("attach_entity")
			w.I32(change[0])
			w.I32(change[1])
			w.Bool(false) // not a leash
			out = append(out, w.B)
		}
		return out, nil
	})
	v110.On(d, s, func(c *v110.Codec, v *p.EntityEquipment) ([][]byte, error) {
		var out [][]byte
		for _, e := range v.Items {
			slot, ok := EquipmentSlot(e.Slot)
			if !ok {
				continue
			}
			w := c.Packet("entity_equipment")
			w.VarInt(v.EntityID)
			w.I16(slot)
			c.Dialect().WriteSlot(c, w, e.Item)
			out = append(out, w.B)
		}
		return out, nil
	})
}

// EquipmentSlot is the slot of Entity Equipment of one of the guilan's; false
// for the off hand and the body, which came later.
func EquipmentSlot(slot int) (int16, bool) {
	switch {
	case slot == p.EquipMainHand:
		return 0, true
	case slot >= p.EquipFeet && slot <= p.EquipHead:
		return int16(slot - p.EquipFeet + 1), true
	}
	return 0, false
}
