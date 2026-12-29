package v763

import (
	"strings"
	"time"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	v110 "github.com/ogudf/guilan/protocol/v110"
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
func vec32(w *p.Writer, v p.Vec3) { w.F32(float32(v.X)); w.F32(float32(v.Y)); w.F32(float32(v.Z)) }

func trim(name string) string { return strings.TrimPrefix(name, "minecraft:") }

// waitChunks tells 1.20.3+ clients to leave the loading screen once the chunk
// they stand in arrives.
const waitChunks = 13

// The releases of With that change what is written here.
const (
	release121  = 767
	release1212 = 768
	release1214 = 769
	release1215 = 770
	release1219 = 773
)

// spawnInfo writes the world description of Login and Respawn since 1.20.2.
func (g *release) spawnInfo(w *p.Writer, world string, mode, previous p.GameMode, flat bool) {
	if g.version >= release1205 {
		w.VarInt(g.t.Overworld)
	} else {
		w.String("minecraft:overworld")
	}
	w.String(world)
	w.I64(0) // hashed seed
	w.Byte(byte(mode))
	w.Byte(byte(previous))
	w.Bool(false) // debug world
	w.Bool(flat)
	w.Bool(false) // death location
	w.VarInt(0)   // portal cooldown
	if g.format >= release1212 {
		w.VarInt(63) // sea level
	}
}

// loaded follows Login and Respawn.
func (g *release) loaded(c *v110.Codec, out [][]byte) [][]byte {
	if g.version < release1203 {
		return out
	}
	w := c.Packet("game_state_change")
	w.Byte(waitChunks)
	w.F32(0)
	return append(out, w.B)
}

func (g *release) join(c *v110.Codec, v *p.JoinGame) ([][]byte, error) {
	w := c.Packet("login")
	w.I32(v.EntityID)
	w.Bool(false) // hardcore
	old := g.version == release120
	if old {
		w.Byte(byte(v.GameMode))
		w.I8(-1) // no previous game mode
	}
	w.VarInt(int32(len(v.Worlds)))
	for _, n := range v.Worlds {
		w.String(n)
	}
	if old {
		w.Bytes(g.t.Codec)
		w.String("minecraft:overworld") // dimension type
		w.String(v.World)
		w.I64(0) // hashed seed
	}
	w.VarInt(v.MaxPlayers)
	w.VarInt(v.ViewDistance)
	w.VarInt(v.ViewDistance) // simulation distance
	w.Bool(false)            // reduced debug info
	w.Bool(true)             // respawn screen
	var out [][]byte
	if old {
		w.Bool(false) // debug world
		w.Bool(v.Flat)
		w.Bool(false) // death location
		w.VarInt(0)   // portal cooldown
		f := c.Packet("feature_flags")
		f.VarInt(1)
		f.String("minecraft:vanilla")
		out = append(out, f.B)
	} else {
		w.Bool(false) // limited crafting
		g.spawnInfo(w, v.World, v.GameMode, -1, v.Flat)
		if g.version >= release1205 {
			w.Bool(false) // enforces secure chat
		}
	}
	// Server Data declares that secure chat is not enforced (in Login from
	// 1.20.5).
	s := c.Packet("server_data")
	g.text(c, s, p.T(""))
	s.Bool(false) // icon
	if g.version < release1205 {
		s.Bool(false)
	}
	return g.loaded(c, append(out, w.B, s.B)), nil
}

func (g *release) respawn(c *v110.Codec, v *p.Respawn) ([][]byte, error) {
	var keep byte
	if v.KeepMeta {
		keep = 3 // attributes and metadata
	}
	w := c.Packet("respawn")
	if g.version == release120 {
		w.String("minecraft:overworld")
		w.String(v.World)
		w.I64(0) // hashed seed
		w.Byte(byte(v.GameMode))
		w.Byte(byte(v.Previous))
		w.Bool(false) // debug world
		w.Bool(v.Flat)
		w.Byte(keep)
		w.Bool(false) // death location
		w.VarInt(0)   // portal cooldown
	} else {
		g.spawnInfo(w, v.World, v.GameMode, v.Previous, v.Flat)
		w.Byte(keep)
	}
	return g.loaded(c, [][]byte{w.B}), nil
}

// namelessTileEntity drops the root name of the NBT of a Block Entity Data
// packet, if there is one after the block change.
func namelessTileEntity(out [][]byte) {
	if len(out) < 2 {
		return
	}
	b := out[1]
	r := p.Reader{B: b}
	r.VarInt()
	r.I64()
	r.VarInt()
	if at := len(b) - len(r.B); r.Err == nil && len(r.B) >= 3 && b[at] == 10 {
		out[1] = append(b[:at+1], b[at+3:]...)
	}
}

func (g *release) packets(d *v110.Dialect) {
	v110.On(d, play, g.join)
	v110.On(d, play, g.respawn)

	on(d, "multi_block_change", func(c *v110.Codec, w *p.Writer, v *p.MultiBlockChange) {
		var o p.BlockPos
		if len(v.Changes) > 0 {
			o = v.Changes[0].Pos
		}
		w.I64(int64(o.X>>4&0x3fffff)<<42 | int64(o.Z>>4&0x3fffff)<<20 | int64(o.Y>>4&0xfffff))
		w.VarInt(int32(len(v.Changes)))
		for _, b := range v.Changes {
			w.VarLong(int64(c.State(b.State))<<12 | int64(b.Pos.X&15)<<8 | int64(b.Pos.Z&15)<<4 | int64(b.Pos.Y&15))
		}
	})
	on(d, "death_combat_event", func(c *v110.Codec, w *p.Writer, v *p.DeathMessage) {
		w.VarInt(v.PlayerID)
		g.text(c, w, v.Message)
	})
	on(d, "open_window", func(c *v110.Codec, w *p.Writer, v *p.OpenWindow) {
		w.VarInt(int32(v.WindowID))
		t := v.Type
		if t >= 0 && int(t) < len(g.t.Menus) {
			t = g.t.Menus[t]
		}
		w.VarInt(t)
		g.text(c, w, v.Title)
	})
	on(d, "damage_event", func(_ *v110.Codec, w *p.Writer, v *p.EntityHurt) {
		w.VarInt(v.EntityID)
		w.VarInt(g.t.Generic)
		source := int32(0) // entity ID + 1, 0 for none
		if v.SourceID != 0 {
			source = v.SourceID + 1
		}
		w.VarInt(source)
		w.VarInt(source)
		w.Bool(false) // position
	})
	g.effects(d)
	v110.On(d, play, g.particles)
	g.metadata(d)

	// 1.20.5 has the body slot, of wolf armor.
	if g.version >= release1205 {
		v110.On(d, play, func(c *v110.Codec, v *p.EntityEquipment) ([][]byte, error) {
			var out [][]byte
			for _, e := range v.Items {
				if e.Slot < 0 || e.Slot > p.EquipBody {
					continue
				}
				w := c.Packet("entity_equipment")
				w.VarInt(v.EntityID)
				w.VarInt(int32(e.Slot))
				c.Dialect().WriteSlot(c, w, e.Item)
				out = append(out, w.B)
			}
			return out, nil
		})
	}

	// Transfer came with 1.20.5.
	if g.version < release1205 {
		v110.Drop[p.Transfer](d, play)
	} else {
		on(d, "transfer", writeTransfer)
	}
	if g.version < release1202 {
		return
	}

	dig := v110.EncoderOf[p.BlockChange](d, play)
	block := func(c *v110.Codec, v *p.BlockChange) ([][]byte, error) {
		out, err := dig(c, v)
		namelessTileEntity(out)
		return out, err
	}
	v110.On(d, play, block)
	v110.On(d, play, func(c *v110.Codec, v *p.DigAck) ([][]byte, error) {
		if v.Success {
			return nil, nil
		}
		return block(c, &p.BlockChange{Pos: v.Pos, State: v.State})
	})
	on(d, "unload_chunk", func(_ *v110.Codec, w *p.Writer, v *p.UnloadChunk) { w.I32(v.Z); w.I32(v.X) })
	on(d, "scoreboard_display_objective", func(_ *v110.Codec, w *p.Writer, v *p.DisplayObjective) {
		w.VarInt(int32(v.Position))
		w.String(v.Name)
	})
	// Players are spawned like any entity.
	player := mcdata.EntityID("player")
	v110.On(d, play, func(c *v110.Codec, v *p.SpawnPlayer) ([][]byte, error) {
		w := c.Packet("spawn_entity")
		w.VarInt(v.EntityID)
		w.UUID(v.UUID)
		w.VarInt(g.t.Entities[player])
		pos64(w, v.Loc.Vec3)
		w.Angle(v.Loc.Pitch)
		w.Angle(v.Loc.Yaw)
		w.Angle(v.Loc.Yaw) // head
		w.VarInt(0)
		w.I16(0)
		w.I16(0)
		w.I16(0)
		return v110.One(w)
	})
}

func writeTransfer(_ *v110.Codec, w *p.Writer, v *p.Transfer) {
	w.String(v.Host)
	w.VarInt(v.Port)
}

// effect is the wire number of an guilan effect, or of what stands for it.
func (g *release) effect(c *v110.Codec, id int8) (int32, bool) {
	if name := mcdata.EffectName(id); name != "" {
		as := mcdata.Show(mcdata.EffectContent, c.Protocol(), name)
		if as == "" {
			return 0, false
		}
		if as != name {
			id = mcdata.EffectID(as)
		}
	}
	v, ok := g.t.Effects[int32(id)]
	return v, ok
}

func (g *release) effects(d *v110.Dialect) {
	v110.On(d, play, func(c *v110.Codec, v *p.EntityEffect) ([][]byte, error) {
		id, ok := g.effect(c, v.Effect)
		if !ok {
			return nil, nil
		}
		w := c.Packet("entity_effect")
		w.VarInt(v.EntityID)
		w.VarInt(id)
		if g.version >= release1205 {
			w.VarInt(int32(uint8(v.Amplifier)))
			w.VarInt(v.Ticks)
			w.Byte(byte(v.Flags))
		} else {
			w.I8(v.Amplifier)
			w.VarInt(v.Ticks)
			w.I8(v.Flags)
			w.Bool(false) // factor data
		}
		return v110.One(w)
	})
	v110.On(d, play, func(c *v110.Codec, v *p.RemoveEntityEffect) ([][]byte, error) {
		id, ok := g.effect(c, v.Effect)
		if !ok {
			return nil, nil
		}
		w := c.Packet("remove_entity_effect")
		w.VarInt(v.EntityID)
		w.VarInt(id)
		return v110.One(w)
	})
	if g.version < release1205 {
		return
	}
	on(d, "entity_update_attributes", func(_ *v110.Codec, w *p.Writer, v *p.EntityAttributes) {
		var body p.Writer
		n := int32(0)
		for _, a := range v.Attributes {
			id, ok := g.t.Attributes[trim(a.Key)]
			if !ok {
				continue
			}
			n++
			body.VarInt(id)
			body.F64(a.Value)
			body.VarInt(int32(len(a.Modifiers)))
			for _, m := range a.Modifiers {
				if g.format >= release121 { // named since 1.21
					body.String("guilan:" + m.UUID.String())
				} else {
					body.UUID(m.UUID)
				}
				body.F64(m.Amount)
				body.I8(m.Operation)
			}
		}
		w.VarInt(v.EntityID)
		w.VarInt(n)
		w.Bytes(body.B)
	})
}

// particleAliases are the names other releases use for a particle, tried when
// the release lacks the guilan's.
var particleAliases = map[string]string{
	"dripping_cherry_leaves": "cherry_leaves", "falling_cherry_leaves": "cherry_leaves",
	"landing_cherry_leaves": "cherry_leaves", "gust_emitter": "gust_emitter_large", "gust_dust": "poof",
	"ambient_entity_effect": "entity_effect", "trial_spawner_detection": "trial_spawner_detected_player",
}

func argb(c [3]float32) int32 {
	b := func(f float32) int32 { return int32(max(0, min(1, f)) * 255) }
	return -1<<24 | b(c[0])<<16 | b(c[1])<<8 | b(c[2])
}

func (g *release) particles(c *v110.Codec, v *p.Particles) ([][]byte, error) {
	name, block := trim(v.Name), v.Block
	if name == "barrier" || name == "light" { // one particle since 1.18
		name, block = "block_marker", mcdata.State(name)
	}
	name = mcdata.Show(mcdata.ParticleContent, c.Protocol(), name)
	if _, ok := g.t.Particles[name]; !ok {
		name = particleAliases[name]
	}
	id, ok := g.t.Particles[name]
	if !ok || name == "vibration" { // the guilan has no path for it
		return nil, nil
	}
	var data p.Writer
	scale := v.Scale
	if scale == 0 {
		scale = 1
	}
	rgb := func(c [3]float32) { data.F32(c[0]); data.F32(c[1]); data.F32(c[2]) }
	switch name {
	case "block", "block_marker", "falling_dust", "dust_pillar", "block_crumble":
		data.VarInt(c.State(block))
	case "dust":
		if g.format >= release1212 {
			data.I32(argb(v.Color))
		} else {
			rgb(v.Color)
		}
		data.F32(scale)
	case "dust_color_transition":
		if g.format >= release1212 {
			data.I32(argb(v.Color))
			data.I32(argb(v.ToColor))
			data.F32(scale)
			break
		}
		rgb(v.Color)
		if g.version >= release1205 {
			rgb(v.ToColor)
			data.F32(scale)
		} else {
			data.F32(scale)
			rgb(v.ToColor)
		}
	case "item":
		if g.format >= release121 && v.Item.Empty() {
			return nil, nil // the client refuses an empty stack
		}
		c.Dialect().WriteSlot(c, &data, v.Item)
	case "sculk_charge":
		data.F32(0) // roll
	case "shriek":
		data.VarInt(0) // delay
	case "entity_effect":
		if g.version >= release1205 {
			data.I32(-1) // opaque white
		}
	case "flash":
		if g.format >= release1219 {
			data.I32(-1)
		}
	case "effect", "instant_effect":
		if g.format >= release1219 {
			data.I32(-1) // color
			data.F32(1)  // power
		}
	case "dragon_breath":
		if g.format >= release1219 {
			data.F32(1)
		}
	case "trail", "tinted_leaves": // need data the game does not give
		return nil, nil
	}
	w := c.Packet("world_particles")
	if g.version < release1205 {
		w.VarInt(id)
	}
	w.Bool(v.Long)
	if g.format >= release1214 {
		w.Bool(false) // always show
	}
	pos64(w, v.Pos)
	vec32(w, v.Offset)
	w.F32(v.Speed)
	w.I32(v.Count)
	if g.version >= release1205 {
		w.VarInt(id)
	}
	w.Bytes(data.B)
	return v110.One(w)
}

// metadata sets what changed in entity metadata: the text display moved in
// 1.20.2, names became NBT in 1.20.3 and the effect color a list of particles
// in 1.20.5.
func (g *release) metadata(d *v110.Dialect) {
	const tByte, tVarInt, tComponent = 0, 1, 5
	tParticles, pose := byte(18), byte(21)
	if g.format >= release1219 { // the compound serializer was removed
		tParticles, pose = 17, 20
	}
	if g.version >= release1203 {
		d.WriteMetaName = func(c *v110.Codec, w *p.Writer, name *p.Text) {
			w.Bool(name != nil)
			if name != nil {
				g.text(c, w, *name)
			}
		}
	}
	if g.version >= release1205 {
		d.MetaTypes.Pose = pose
		d.Meta.EffectColor = -1
	}
	billboard := byte(14)
	if g.version >= release1202 {
		billboard = 15
	}
	extra := d.MetaExtra
	d.MetaExtra = func(c *v110.Codec, w *p.Writer, kind p.EntityKind, m *p.Metadata) {
		switch kind {
		case p.KindTextDisplay:
			const center, noWrap = 3, 1 << 20
			var shown p.Text
			if m.CustomName != nil {
				shown = *m.CustomName
			}
			w.Byte(billboard)
			w.Byte(tByte)
			w.Byte(center)
			w.Byte(billboard + 8) // text
			w.Byte(tComponent)
			g.text(c, w, shown)
			w.Byte(billboard + 9) // line width
			w.Byte(tVarInt)
			w.VarInt(noWrap)
			return
		case p.KindPlayer, p.KindLiving, p.KindArmorStand:
			if g.version >= release1205 {
				w.Byte(10)
				w.Byte(tParticles)
				if m.EffectColor == 0 {
					w.VarInt(0)
				} else {
					w.VarInt(1)
					w.VarInt(g.t.Particles["entity_effect"])
					w.I32(m.EffectColor | -1<<24) // opaque ARGB
				}
			}
		}
		if extra != nil {
			extra(c, w, kind, m)
		}
	}
}

// chatIndex counts the player chat of a connection, which 1.21.5 numbers.
type chatIndex struct{}

// playerChat writes a chat line without a signature.
func (g *release) playerChat(c *v110.Codec, w *p.Writer, v *p.PlayerChat) {
	if g.format >= release1215 {
		n := c.Local(chatIndex{}, func() any { return new(int32) }).(*int32)
		w.VarInt(*n) // only Encode gets here
		*n++
	}
	w.UUID(v.Sender)
	w.VarInt(0)   // index
	w.Bool(false) // signature
	w.String(v.Message)
	w.I64(time.Now().UnixMilli())
	w.I64(0)      // salt
	w.VarInt(0)   // previous messages
	w.Bool(false) // unsigned content
	w.VarInt(0)   // filter
	if g.format >= release121 {
		w.VarInt(g.t.ChatType + 1) // a holder: 0 is an inline type
	} else {
		w.VarInt(g.t.ChatType)
	}
	g.text(c, w, v.Name)
	w.Bool(false) // target
}
