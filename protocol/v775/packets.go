package v775

import (
	"math"
	"slices"
	"strings"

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

// self is the entity ID of the player of a connection, from JoinGame.
type self struct{}

func selfOf(c *v110.Codec) *int32 {
	return c.Local(self{}, func() any { return new(int32) }).(*int32)
}

func (g *release) packets(d *v110.Dialect) {
	v110.On(d, play, g.join)
	v110.On(d, play, g.respawn)
	// The day time became the state of a world clock. Negative Time freezes it.
	overworld := g.synced("world_clock", "overworld")
	on(d, "update_time", func(_ *v110.Codec, w *p.Writer, v *p.TimeUpdate) {
		w.I64(v.Age)
		w.VarInt(1)
		w.VarInt(overworld)
		t, rate := v.Time, float32(1)
		if t < 0 {
			t, rate = -t, 0
		}
		w.VarLong(t)
		w.F32(0) // partial tick
		w.F32(rate)
	})
	g.particles(d)
	if g.version >= release262 {
		g.teams(d)
	}
	if g.version >= release263 {
		g.moves(d)
		g.animation(d)
	}
	g.explosion(d)
	if g.version >= release264 {
		// Argument parsers were renumbered and the suggestion provider became
		// a registry ID. The tree is that of v763.
		on(d, "declare_commands", commands)
		// Transfer gained a map of properties.
		for _, state := range []p.State{play, p.StateConfig} {
			parent := v110.EncoderOf[p.Transfer](d, state)
			v110.On(d, state, func(c *v110.Codec, v *p.Transfer) ([][]byte, error) {
				out, err := parent(c, v)
				if err == nil {
					out[0] = append(out[0], 0) // none
				}
				return out, err
			})
		}
	}
}

// spawnInfo is the world description of Login and Respawn.
func (g *release) spawnInfo(w *p.Writer, world string, mode, previous p.GameMode, flat bool) {
	w.VarInt(g.r.T.Overworld)
	w.String(world)
	if g.version < release264 {
		w.I64(0) // hashed seed
	}
	w.Byte(byte(mode))
	if g.version >= release263 { // an optional VarInt
		w.VarInt(max(0, int32(int8(previous))+1))
	} else {
		w.Byte(byte(previous))
	}
	if g.version < release264 {
		w.Bool(false) // debug
	}
	w.Bool(flat)
	w.Bool(false) // death location
	w.VarInt(0)   // portal cooldown
	w.VarInt(63)  // sea level
}

// loaded appends the game event that lets the client leave the loading screen.
func loaded(c *v110.Codec, b []byte) ([][]byte, error) {
	const waitChunks = 13
	w := c.Packet("game_state_change")
	w.Byte(waitChunks)
	w.F32(0)
	return [][]byte{b, w.B}, nil
}

func (g *release) join(c *v110.Codec, v *p.JoinGame) ([][]byte, error) {
	*selfOf(c) = v.EntityID
	w := c.Packet("login")
	w.I32(v.EntityID)
	w.Bool(false) // hardcore
	w.VarInt(int32(len(v.Worlds)))
	for _, n := range v.Worlds {
		w.String(n)
	}
	w.VarInt(v.MaxPlayers)
	w.VarInt(v.ViewDistance)
	w.VarInt(v.ViewDistance) // simulation distance
	w.Bool(false)            // reduced debug info
	w.Bool(true)             // respawn screen
	w.Bool(false)            // limited crafting
	g.spawnInfo(w, v.World, v.GameMode, -1, v.Flat)
	if g.version >= release262 {
		w.Bool(false) // online mode
	}
	w.Bool(false) // enforces secure chat
	return loaded(c, w.B)
}

func (g *release) respawn(c *v110.Codec, v *p.Respawn) ([][]byte, error) {
	w := c.Packet("respawn")
	g.spawnInfo(w, v.World, v.GameMode, v.Previous, v.Flat)
	if v.KeepMeta {
		w.Byte(3) // attributes and metadata
	} else {
		w.Byte(0)
	}
	return loaded(c, w.B)
}

// teams: 26.2 moved prefix and suffix up, made the color optional and put the
// flags last.
func (g *release) teams(d *v110.Dialect) {
	visibility := []string{"always", "never", "hideForOtherTeams", "hideForOwnTeam"}
	collision := []string{"always", "never", "pushOtherTeams", "pushOwnTeam"}
	on(d, "teams", func(_ *v110.Codec, w *p.Writer, v *p.Teams) {
		w.String(v.Name)
		w.I8(v.Mode)
		if v.Mode == 0 || v.Mode == 2 {
			for _, t := range []p.Text{v.DisplayName, v.Prefix, v.Suffix} {
				w.NetworkNBT(g.text(t))
			}
			w.VarInt(int32(max(0, slices.Index(visibility, v.NameTag))))
			w.VarInt(int32(max(0, slices.Index(collision, v.Collision))))
			w.Bool(v.Color != "")
			if v.Color != "" {
				if code := p.ColorCode(v.Color); code >= 'a' {
					w.VarInt(int32(code-'a') + 10)
				} else {
					w.VarInt(int32(code - '0'))
				}
			}
			var f byte
			if v.FriendlyFire {
				f |= 1
			}
			if v.SeeInvisible {
				f |= 2
			}
			w.Byte(f)
		}
		if v.Mode == 0 || v.Mode == 3 || v.Mode == 4 {
			w.VarInt(int32(len(v.Members)))
			for _, m := range v.Members {
				w.String(m)
			}
		}
	})
}

// particles adapts the 1.21.11 packet: item particles carry a template (ID
// before count), some particles gained data and 26.3 reordered the fields.
func (g *release) particles(d *v110.Dialect) {
	parent := v110.EncoderOf[p.Particles](d, play)
	v110.On(d, play, func(c *v110.Codec, v *p.Particles) ([][]byte, error) {
		name := strings.TrimPrefix(v.Name, "minecraft:")
		name = mcdata.Show(mcdata.ParticleContent, c.Protocol(), name)
		// 26.4 removed the snowball one: it is that of an item.
		if name == "item_snowball" && g.version >= release264 {
			q := *v
			q.Name, q.Item = "item", p.Stack(mcdata.ItemID("snowball"), 1)
			v, name = &q, "item"
		}
		out, err := parent(c, v)
		if err != nil || len(out) == 0 {
			return out, err
		}
		b, ok := g.particle(name, out[0])
		if !ok {
			return nil, nil
		}
		out[0] = b
		return out, nil
	})
}

// particle rewrites a Level Particles packet of 1.21.11.
func (g *release) particle(name string, b []byte) ([]byte, bool) {
	r := &p.Reader{B: b}
	id := r.VarInt()
	flags := r.Bytes(2)
	pos := r.Bytes(24)
	offset := r.Bytes(12)
	speed := r.Bytes(4)
	count := r.I32()
	kind := r.VarInt()
	data := r.Rest()
	if r.Err != nil {
		return nil, false // not reachable: the packet was just built
	}
	var extra p.Writer
	switch name {
	case "item":
		s := &p.Reader{B: data}
		n, item := s.VarInt(), s.VarInt()
		extra.VarInt(item)
		extra.VarInt(n)
		extra.Bytes(s.Rest())
		data = extra.B
	case "bubble_column_up": // chance of popping
		if g.version >= release264 {
			extra.F32(0)
			data = extra.B
		}
	case "current_down": // radius
		if g.version >= release264 {
			extra.F32(1)
			data = extra.B
		}
	case "geyser", "geyser_plume": // water blocks
		extra.I32(1)
		data = extra.B
	case "geyser_base", "geyser_poof":
		extra.I32(1)
		extra.F32(1)
		data = extra.B
	}
	w := &p.Writer{B: make([]byte, 0, len(b)+16)}
	w.VarInt(id)
	if g.version >= release263 {
		w.VarInt(kind)
		w.Bytes(data)
		w.Bytes(flags)
		w.Bytes(pos)
		w.Bytes(offset)
		for range 3 {
			w.Bytes(speed)
		}
		w.VarInt(count)
		w.VarInt(0) // default randomization
	} else {
		w.Bytes(flags)
		w.Bytes(pos)
		w.Bytes(offset)
		w.Bytes(speed)
		w.I32(count)
		w.VarInt(kind)
		w.Bytes(data)
	}
	return w.B, true
}

// moves: in 26.3 the ground flag precedes deltas and angles, in a relative
// move sharing a VarInt with the number of path steps (0: linear), and
// position sync gained a path type. 26.4 added the head yaw to it.
func (g *release) moves(d *v110.Dialect) {
	ids := g.r.T.Play.Clientbound
	parent := v110.EncoderOf[p.EntityMove](d, play)
	v110.On(d, play, func(c *v110.Codec, v *p.EntityMove) ([][]byte, error) {
		out, err := parent(c, v)
		if err != nil {
			return nil, err
		}
		for i, b := range out {
			r := &p.Reader{B: b}
			id := r.VarInt()
			deltas, angles := 6, 0
			switch id {
			case ids["rel_entity_move"]:
			case ids["entity_move_look"]:
				angles = 2
			case ids["entity_look"]:
				deltas, angles = 0, 2
			default:
				continue // head rotation
			}
			entity := r.VarInt()
			delta := r.Bytes(deltas)
			rot := r.Bytes(angles)
			ground := r.Bool()
			if r.Err != nil {
				continue
			}
			w := &p.Writer{B: make([]byte, 0, len(b))}
			w.VarInt(id)
			w.VarInt(entity)
			if deltas == 0 {
				w.Bool(ground)
			} else if ground {
				w.VarInt(1)
			} else {
				w.VarInt(0)
			}
			w.Bytes(delta)
			w.Bytes(rot)
			out[i] = w.B
		}
		return out, nil
	})
	on(d, "sync_entity_position", func(_ *v110.Codec, w *p.Writer, v *p.EntityTeleport) {
		w.VarInt(v.EntityID)
		w.VarInt(0) // linear path
		pos64(w, v.Loc.Vec3)
		w.F32(v.Loc.Yaw)
		w.F32(v.Loc.Pitch)
		if g.version >= release264 {
			w.F32(v.Loc.Yaw) // head
		}
		w.Bool(v.OnGround)
	})
}

// animation: 26.3 moved arm swings to their own packet and renumbered the rest.
func (g *release) animation(d *v110.Dialect) {
	actions := map[byte]byte{2: 0, 4: 1, 5: 2} // wake up, critical, magic
	v110.On(d, play, func(c *v110.Codec, v *p.Animation) ([][]byte, error) {
		if v.Kind == 0 || v.Kind == 3 {
			w := c.Packet("swing_animation")
			w.VarInt(v.EntityID)
			if v.Kind == 0 {
				w.VarInt(0) // main hand
			} else {
				w.VarInt(1)
			}
			w.VarInt(1) // whack
			w.VarInt(6) // ticks
			return v110.One(w)
		}
		a, ok := actions[v.Kind]
		if !ok {
			return nil, nil
		}
		w := c.Packet("animation")
		w.VarInt(v.EntityID)
		w.Byte(a)
		return v110.One(w)
	})
}

// explosion: 26.3 added "play sound". 26.4 made particle and sound optional and
// moved the knockback to Add Entity Motion.
func (g *release) explosion(d *v110.Dialect) {
	if g.version < release263 {
		return
	}
	if g.version < release264 {
		parent := v110.EncoderOf[p.Explosion](d, play)
		v110.On(d, play, func(c *v110.Codec, v *p.Explosion) ([][]byte, error) {
			out, err := parent(c, v)
			if err == nil {
				out[0] = append(out[0], 1) // play sound
			}
			return out, err
		})
		return
	}
	particle := g.id("particle_type", "explosion_emitter")
	change := v110.EncoderOf[p.BlockChange](d, play)
	v110.On(d, play, func(c *v110.Codec, v *p.Explosion) ([][]byte, error) {
		w := c.Packet("explosion")
		pos64(w, v.Pos)
		w.F32(v.Radius)
		w.I32(int32(len(v.Blocks)))
		w.Bool(true)
		w.VarInt(particle)
		w.Bool(true)
		w.VarInt(0) // inline sound
		w.String("minecraft:entity.generic.explode")
		w.Bool(false) // no fixed range
		w.VarInt(0)   // block particles
		out := [][]byte{w.B}
		if me := *selfOf(c); v.PlayerMotion != (p.Vec3{}) && me != 0 {
			m := c.Packet("add_entity_motion")
			m.VarInt(me)
			lpVec3(m, v.PlayerMotion)
			out = append(out, m.B)
		}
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

// lpVec3 is the packed velocity of 1.21.9.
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

func commands(_ *v110.Codec, w *p.Writer, v *p.DeclareCommands) {
	const literal, argument, executable, suggests = 1, 2, 4, 0x10
	const greedyString, askServer = 20, 0
	n := v.Commands
	w.VarInt(int32(1 + 2*len(n)))
	w.Byte(0) // root
	w.VarInt(int32(len(n)))
	for i := range n {
		w.VarInt(int32(1 + 2*i))
	}
	for i, name := range n {
		w.Byte(literal | executable)
		w.VarInt(1)
		w.VarInt(int32(2 + 2*i))
		w.String(name)
		w.Byte(argument | executable | suggests)
		w.VarInt(0)
		w.String("args")
		w.VarInt(greedyString) // no properties
		w.VarInt(askServer)
	}
	w.VarInt(0) // root index
}
