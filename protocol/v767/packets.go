package v767

import (
	"math"
	"slices"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
)

const play = p.StatePlay

// on writes a play packet with one name and body.
func on[T any](d *v110.Dialect, name string, f func(c *v110.Codec, w *p.Writer, v *T)) {
	v110.On(d, play, func(c *v110.Codec, v *T) ([][]byte, error) {
		w := c.Packet(name)
		f(c, w, v)
		return v110.One(w)
	})
}

func pos64(w *p.Writer, v p.Vec3) { w.F64(v.X); w.F64(v.Y); w.F64(v.Z) }

func (g *release) login(d *v110.Dialect) {
	// Strict error handling left Login Success in 1.21.2.
	if g.version >= release1212 {
		success := v110.EncoderOf[p.LoginSuccess](d, p.StateLogin)
		v110.On(d, p.StateLogin, func(c *v110.Codec, v *p.LoginSuccess) ([][]byte, error) {
			out, err := success(c, v)
			if err == nil {
				out[0] = out[0][:len(out[0])-1]
			}
			return out, err
		})
	}
	// The registries have no data: the client takes it from its own packs. It
	// reads the packets in order, so its answer is not waited for.
	start := v110.EncoderOf[p.ConfigStart](d, p.StateConfig)
	v110.On(d, p.StateConfig, func(c *v110.Codec, v *p.ConfigStart) ([][]byte, error) {
		out, err := start(c, v)
		if err != nil {
			return nil, err
		}
		w := c.PacketIn(p.StateConfig, "select_known_packs")
		w.VarInt(int32(len(g.r.Packs)))
		for _, v := range g.r.Packs {
			w.String("minecraft")
			w.String("core")
			w.String(v)
		}
		return append([][]byte{w.B}, out...), nil
	})
}

func (g *release) packets(d *v110.Dialect) {
	g.spawns(d)
	g.teams(d)
	on(d, "tracked_waypoint", g.waypoint)
	if g.version < release1216 {
		v110.On(d, play, func(*v110.Codec, *p.Waypoint) ([][]byte, error) {
			return nil, p.ErrUnsupported(play, &p.Waypoint{})
		})
	}
	if g.version < release1212 {
		return
	}

	on(d, "position", func(_ *v110.Codec, w *p.Writer, v *p.PlayerPosition) {
		w.VarInt(v.TeleportID)
		pos64(w, v.Loc.Vec3)
		pos64(w, p.Vec3{}) // momentum
		w.F32(v.Loc.Yaw)
		w.F32(v.Loc.Pitch)
		w.I32(0) // all absolute
	})
	// Teleport Entity became relative: this is the absolute one.
	v110.On(d, play, func(c *v110.Codec, v *p.EntityTeleport) ([][]byte, error) {
		w := c.Packet("sync_entity_position")
		w.VarInt(v.EntityID)
		pos64(w, v.Loc.Vec3)
		pos64(w, p.Vec3{})
		w.F32(v.Loc.Yaw)
		w.F32(v.Loc.Pitch)
		w.Bool(v.OnGround)
		return v110.One(w)
	})

	// The cursor got a packet of its own.
	slot := v110.EncoderOf[p.SetSlot](d, play)
	v110.On(d, play, func(c *v110.Codec, v *p.SetSlot) ([][]byte, error) {
		if v.WindowID != -1 {
			return slot(c, v)
		}
		w := c.Packet("set_cursor_item")
		d.WriteSlot(c, w, v.Item)
		return v110.One(w)
	})
	// Cooldowns are of a group, by default the item's name.
	v110.On(d, play, func(c *v110.Codec, v *p.SetCooldown) ([][]byte, error) {
		wire, _ := c.Item(v.Item)
		if wire <= 0 || int(wire) >= len(g.r.Names["item"]) {
			return nil, nil
		}
		w := c.Packet("set_cooldown")
		w.String("minecraft:" + g.r.Names["item"][wire])
		w.VarInt(v.Ticks)
		return v110.One(w)
	})
	on(d, "update_time", func(_ *v110.Codec, w *p.Writer, v *p.TimeUpdate) {
		w.I64(v.Age)
		w.I64(max(v.Time, -v.Time))
		w.Bool(v.Time >= 0) // the sun moves
	})
	g.explosion(d)

	if g.version >= release1214 {
		on(d, "held_item_slot", func(_ *v110.Codec, w *p.Writer, v *p.HeldItemChange) { w.VarInt(int32(v.Slot)) })
	}
	if g.version < release1219 {
		return
	}
	on(d, "entity_velocity", func(_ *v110.Codec, w *p.Writer, v *p.EntityVelocity) {
		w.VarInt(v.EntityID)
		lpVec3(w, v.Velocity)
	})
	on(d, "spawn_position", func(_ *v110.Codec, w *p.Writer, v *p.SpawnPosition) {
		w.String("minecraft:overworld")
		w.Position(v.Pos)
		w.F32(v.Angle)
		w.F32(0) // pitch
	})
	g.playerMeta(d)
}

// lpVec3 is the 1.21.9 velocity: three 15 bit fractions of a shared scale.
func lpVec3(w *p.Writer, v p.Vec3) {
	m := max(math.Abs(v.X), math.Abs(v.Y), math.Abs(v.Z))
	if !(m >= 1.0/32766) || math.IsInf(m, 0) {
		w.Byte(0)
		return
	}
	scale := int64(math.Ceil(m))
	more := scale > 3
	bits := scale
	if more {
		bits = scale&3 | 4
	}
	for i, f := range [3]float64{v.X, v.Y, v.Z} {
		bits |= int64(math.Round((f/float64(scale)*0.5+0.5)*32766)) << (3 + 15*i)
	}
	w.Byte(byte(bits))
	w.Byte(byte(bits >> 8))
	w.I32(int32(bits >> 16))
	if more {
		w.VarInt(int32(scale >> 2))
	}
}

// spawns writes Spawn Entity, whose velocity 1.21.9 moved and packed.
func (g *release) spawns(d *v110.Dialect) {
	if g.version < release1219 {
		return
	}
	spawn := func(c *v110.Codec, id int32, uuid p.UUID, kind int32, at p.Location, head float32, data int32, vel p.Vec3) ([][]byte, error) {
		w := c.Packet("spawn_entity")
		w.VarInt(id)
		w.UUID(uuid)
		w.VarInt(kind)
		pos64(w, at.Vec3)
		lpVec3(w, vel)
		w.Angle(at.Pitch)
		w.Angle(at.Yaw)
		w.Angle(head)
		w.VarInt(data)
		return v110.One(w)
	}
	v110.On(d, play, func(c *v110.Codec, v *p.SpawnEntity) ([][]byte, error) {
		t, ok := c.EntityType(v.Type)
		if !ok {
			return nil, nil
		}
		data := v.Data
		if data > 0 && v.Type == mcdata.EntityID("falling_block") {
			data = c.State(uint16(data))
		}
		return spawn(c, v.EntityID, v.UUID, t, v.Loc, v.Loc.Yaw, data, v.Velocity)
	})
	v110.On(d, play, func(c *v110.Codec, v *p.SpawnLiving) ([][]byte, error) {
		t, ok := c.EntityType(v.Type)
		if !ok {
			return nil, nil
		}
		return spawn(c, v.EntityID, v.UUID, t, v.Loc, v.HeadYaw, 0, v.Velocity)
	})
	player := mcdata.EntityID("player")
	v110.On(d, play, func(c *v110.Codec, v *p.SpawnPlayer) ([][]byte, error) {
		t, _ := c.EntityType(player)
		return spawn(c, v.EntityID, v.UUID, t, v.Loc, v.Loc.Yaw, 0, p.Vec3{})
	})
}

// playerMeta moves the player fields 1.21.9 reordered: main hand, skin parts
// and absorption from 15 on.
func (g *release) playerMeta(d *v110.Dialect) {
	d.Meta.MainHand, d.Meta.SkinParts, d.Meta.Absorption = 15, 16, 17
	if g.version < release12111 {
		return
	}
	// 1.21.11 gave the main hand a serializer of its own.
	// 26.1 added variant serializers before it.
	humanoidArm := byte(38)
	if g.version >= release261 {
		humanoidArm = 42
	}
	d.Meta.MainHand = -1
	extra := d.MetaExtra
	d.MetaExtra = func(c *v110.Codec, w *p.Writer, kind p.EntityKind, m *p.Metadata) {
		if kind == p.KindPlayer {
			w.Byte(15)
			w.Byte(humanoidArm)
			if m.LeftHanded {
				w.VarInt(0)
			} else {
				w.VarInt(1)
			}
		}
		if extra != nil {
			extra(c, w, kind, m)
		}
	}
}

// teams: 1.21.5 sends the name tag and collision rules as numbers.
func (g *release) teams(d *v110.Dialect) {
	if g.version < release1215 {
		return
	}
	on(d, "teams", func(c *v110.Codec, w *p.Writer, v *p.Teams) {
		component := func(t p.Text) { w.NetworkNBT(g.text(t)) }
		w.String(v.Name)
		w.I8(v.Mode)
		if v.Mode == 0 || v.Mode == 2 {
			component(v.DisplayName)
			var f byte
			if v.FriendlyFire {
				f |= 1
			}
			if v.SeeInvisible {
				f |= 2
			}
			w.Byte(f)
			w.VarInt(int32(max(0, slices.Index([]string{"always", "never", "hideForOtherTeams", "hideForOwnTeam"}, v.NameTag))))
			w.VarInt(int32(max(0, slices.Index([]string{"always", "never", "pushOtherTeams", "pushOwnTeam"}, v.Collision))))
			color := int32(21) // reset
			if v.Color != "" {
				if code := p.ColorCode(v.Color); code >= 'a' {
					color = int32(code-'a') + 10
				} else {
					color = int32(code - '0')
				}
			}
			w.VarInt(color)
			component(v.Prefix)
			component(v.Suffix)
		}
		if v.Mode == 0 || v.Mode == 3 || v.Mode == 4 {
			w.VarInt(int32(len(v.Members)))
			for _, m := range v.Members {
				w.String(m)
			}
		}
	})
}

func (g *release) waypoint(_ *v110.Codec, w *p.Writer, v *p.Waypoint) {
	w.VarInt(int32(v.Action))
	w.Bool(true) // identified by UUID, not by name
	w.UUID(v.UUID)
	w.String("minecraft:default") // style
	w.Bool(false)                 // no color
	switch {
	case v.Action == p.WaypointUntrack:
		w.VarInt(0)
	case v.Far:
		w.VarInt(3)
		w.F32(v.Azimuth)
	default:
		w.VarInt(1)
		w.VarInt(v.Pos.X)
		w.VarInt(v.Pos.Y)
		w.VarInt(v.Pos.Z)
	}
}

// explosion: from 1.21.2 the client no longer removes the blocks, which follow
// as block changes.
func (g *release) explosion(d *v110.Dialect) {
	particle, _ := g.id("particle_type", "explosion_emitter")
	change := v110.EncoderOf[p.BlockChange](d, play)
	v110.On(d, play, func(c *v110.Codec, v *p.Explosion) ([][]byte, error) {
		w := c.Packet("explosion")
		pos64(w, v.Pos)
		if g.version >= release1219 {
			w.F32(v.Radius)
			w.I32(int32(len(v.Blocks)))
		}
		w.Bool(v.PlayerMotion != p.Vec3{})
		if m := v.PlayerMotion; m != (p.Vec3{}) {
			if g.version < release1214 {
				w.F32(float32(m.X))
				w.F32(float32(m.Y))
				w.F32(float32(m.Z))
			} else {
				pos64(w, m)
			}
		}
		w.VarInt(particle)
		w.VarInt(0) // inline sound
		w.String("minecraft:entity.generic.explode")
		w.Bool(false) // no fixed range
		if g.version >= release1219 {
			w.VarInt(0) // block particles
		}
		out := [][]byte{w.B}
		origin := v.Pos.Block()
		for _, b := range v.Blocks {
			more, err := change(c, &p.BlockChange{Pos: origin.Add(int32(b[0]), int32(b[1]), int32(b[2]))})
			if err != nil {
				return nil, err
			}
			out = append(out, more...)
		}
		return out, nil
	})
}
