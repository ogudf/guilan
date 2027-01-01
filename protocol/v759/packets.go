package v759

import (
	"maps"
	"strings"
	"time"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
)

const play = p.StatePlay

// named writes a play packet with one name and body.
func named[T any](d *v110.Dialect, name string, f func(c *v110.Codec, w *p.Writer, v *T)) {
	v110.On(d, play, func(c *v110.Codec, v *T) ([][]byte, error) {
		w := c.Packet(name)
		f(c, w, v)
		return v110.One(w)
	})
}

func pos64(w *p.Writer, v p.Vec3) { w.F64(v.X); w.F64(v.Y); w.F64(v.Z) }
func vec32(w *p.Writer, v p.Vec3) { w.F32(float32(v.X)); w.F32(float32(v.Y)); w.F32(float32(v.Z)) }

func velocity(w *p.Writer, v p.Vec3) {
	for _, c := range [3]float64{v.X, v.Y, v.Z} {
		w.I16(int16(max(-3.9, min(3.9, c)) * 8000))
	}
}

func optText(c *v110.Codec, w *p.Writer, t *p.Text) {
	w.Bool(t != nil)
	if t != nil {
		w.String(c.Dialect().Text(*t))
	}
}

func full(name string) string {
	if strings.Contains(name, ":") {
		return name
	}
	return "minecraft:" + name
}

func trim(name string) string { return strings.TrimPrefix(name, "minecraft:") }

func properties(w *p.Writer, l []p.Property) {
	w.VarInt(int32(len(l)))
	for _, pr := range l {
		w.String(pr.Name)
		w.String(pr.Value)
		w.Bool(pr.Signature != "")
		if pr.Signature != "" {
			w.String(pr.Signature)
		}
	}
}

// slots writes a goat horn's instrument as its tag and reads it back.
func slots(d *v110.Dialect) {
	write, read := d.WriteSlot, d.ReadSlot
	d.WriteSlot = func(c *v110.Codec, w *p.Writer, s p.ItemStack) {
		if s.Instrument != "" {
			extra := p.Compound{"instrument": full(s.Instrument)}
			maps.Copy(extra, s.Extra)
			s.Extra = extra // s is a copy, its old map stays as it was
		}
		write(c, w, s)
	}
	d.ReadSlot = func(c *v110.Codec, r *p.Reader) p.ItemStack {
		// The parent drops the tag: look ahead at it.
		peek := &p.Reader{B: r.B}
		s := read(c, r)
		if s.Empty() {
			return s
		}
		peek.Bool()
		peek.VarInt()
		peek.I8()
		if name, _ := peek.NBT()["instrument"].(string); name != "" && len(name) <= 64 {
			s.Instrument = trim(name)
		}
		return s
	}
}

func login(d *v110.Dialect) {
	const s = p.StateLogin
	v110.On(d, s, func(c *v110.Codec, v *p.LoginSuccess) ([][]byte, error) {
		w := c.PacketIn(s, "success")
		w.UUID(v.UUID)
		w.String(v.Name)
		properties(w, v.Properties)
		return v110.One(w)
	})
	d.Read(s, "login_start", func(c *v110.Codec, r *p.Reader) p.Packet {
		l := &p.LoginStart{Name: r.String(16)}
		if c.Protocol() <= release1192 && r.Bool() { // chat key: expiry, key, signature
			r.I64()
			r.ByteArray(512)
			r.ByteArray(4096)
		}
		if c.Protocol() >= release1192 && r.Bool() {
			l.UUID = r.UUID()
		}
		return l
	})
	d.Read(s, "encryption_begin", func(c *v110.Codec, r *p.Reader) p.Packet {
		e := &p.EncryptionResponse{SharedSecret: r.ByteArray(256)}
		if c.Protocol() >= release1193 || r.Bool() {
			e.VerifyToken = r.ByteArray(256)
		} else {
			// Clients with a chat key sign the token instead; VerifyToken
			// stays nil and Mojang's hasJoined authenticates.
			r.I64()
			r.ByteArray(512)
		}
		return e
	})
}

func packets(d *v110.Dialect, t *tables, version int32) {
	v110.On(d, play, func(c *v110.Codec, v *p.JoinGame) ([][]byte, error) {
		return join(c, t, version, v), nil
	})
	named(d, "respawn", func(c *v110.Codec, w *p.Writer, v *p.Respawn) {
		w.String("minecraft:overworld") // dimension type
		w.String(v.World)
		w.I64(0) // hashed seed
		w.Byte(byte(v.GameMode))
		w.Byte(byte(v.Previous))
		w.Bool(false) // debug world
		w.Bool(v.Flat)
		switch {
		case !v.KeepMeta:
			w.Byte(0)
		case version >= release1193:
			w.Byte(3) // attributes and metadata
		default:
			w.Byte(1)
		}
		w.Bool(false) // death location
	})

	dig := v110.EncoderOf[p.BlockChange](d, play)
	v110.On(d, play, func(c *v110.Codec, v *p.DigAck) ([][]byte, error) {
		// The acknowledgement is added by acknowledge; a refused dig also
		// needs the real block back.
		if v.Success {
			return nil, nil
		}
		return dig(c, &p.BlockChange{Pos: v.Pos, State: v.State})
	})

	v110.On(d, play, func(c *v110.Codec, v *p.SpawnEntity) ([][]byte, error) {
		data := v.Data
		if data > 0 && v.Type == mcdata.EntityID("falling_block") {
			data = c.State(uint16(data))
		}
		return spawn(c, v.EntityID, v.UUID, v.Type, v.Loc, v.Loc.Yaw, data, v.Velocity)
	})
	v110.On(d, play, func(c *v110.Codec, v *p.SpawnLiving) ([][]byte, error) {
		return spawn(c, v.EntityID, v.UUID, v.Type, v.Loc, v.HeadYaw, 0, v.Velocity)
	})

	effect := func(id int8) int32 {
		if v, ok := t.Effects[int32(id)]; ok {
			return v
		}
		return int32(id)
	}
	// The guilan's newer effects do not exist here.
	known := func(id int8) bool {
		_, ok := t.Effects[int32(id)]
		return ok || id < mcdata.ExtEffectBase
	}
	v110.On(d, play, func(c *v110.Codec, v *p.EntityEffect) ([][]byte, error) {
		if !known(v.Effect) {
			return nil, nil
		}
		w := c.Packet("entity_effect")
		w.VarInt(v.EntityID)
		w.VarInt(effect(v.Effect))
		w.I8(v.Amplifier)
		w.VarInt(v.Ticks)
		w.I8(v.Flags)
		w.Bool(false) // factor data
		return v110.One(w)
	})
	v110.On(d, play, func(c *v110.Codec, v *p.RemoveEntityEffect) ([][]byte, error) {
		if !known(v.Effect) {
			return nil, nil
		}
		w := c.Packet("remove_entity_effect")
		w.VarInt(v.EntityID)
		w.VarInt(effect(v.Effect))
		return v110.One(w)
	})

	named(d, "system_chat", func(c *v110.Codec, w *p.Writer, v *p.Chat) {
		w.String(d.Text(v.Message))
		if version == release119 {
			w.VarInt(1) // chat type minecraft:system
		} else {
			w.Bool(false) // not the action bar
		}
	})
	named(d, "player_chat", func(c *v110.Codec, w *p.Writer, v *p.PlayerChat) { playerChat(c, w, version, v) })

	v110.On(d, play, func(c *v110.Codec, v *p.PlayerInfo) ([][]byte, error) {
		return playerInfo(c, version, v), nil
	})
	named(d, "position", func(_ *v110.Codec, w *p.Writer, v *p.PlayerPosition) {
		pos64(w, v.Loc.Vec3)
		w.F32(v.Loc.Yaw)
		w.F32(v.Loc.Pitch)
		w.Byte(0) // absolute
		w.VarInt(v.TeleportID)
		if version < release1194 {
			w.Bool(false) // dismount
		}
	})
	v110.On(d, play, func(c *v110.Codec, v *p.Sound) ([][]byte, error) { return sound(c, t, version, v) })
	v110.On(d, play, func(c *v110.Codec, v *p.Particles) ([][]byte, error) { return particles(c, t, v) })
	named(d, "declare_commands", func(_ *v110.Codec, w *p.Writer, v *p.DeclareCommands) { commands(w, v.Commands) })

	if version >= release1193 {
		named(d, "explosion", func(_ *v110.Codec, w *p.Writer, v *p.Explosion) {
			pos64(w, v.Pos)
			w.F32(v.Radius)
			w.VarInt(int32(len(v.Blocks)))
			for _, b := range v.Blocks {
				w.I8(b[0])
				w.I8(b[1])
				w.I8(b[2])
			}
			vec32(w, v.PlayerMotion)
		})
	}
	if version < release1194 {
		return
	}
	named(d, "damage_event", func(_ *v110.Codec, w *p.Writer, v *p.EntityHurt) {
		w.VarInt(v.EntityID)
		w.VarInt(t.Generic)
		source := int32(0) // entity ID + 1, 0 for none
		if v.SourceID != 0 {
			source = v.SourceID + 1
		}
		w.VarInt(source)
		w.VarInt(source)
		w.Bool(false) // position
	})
	// 1.19.4 has the old and the new smithing menu: the ones after the first,
	// which is the guilan's 20, moved up.
	open := v110.EncoderOf[p.OpenWindow](d, play)
	v110.On(d, play, func(c *v110.Codec, v *p.OpenWindow) ([][]byte, error) {
		if v.Type <= 20 || t.OneSmithingMenu {
			return open(c, v)
		}
		n := *v
		n.Type++
		return open(c, &n)
	})
	// Text displays exist from here on; older releases show armor stands.
	extra := d.MetaExtra
	d.MetaExtra = func(c *v110.Codec, w *p.Writer, kind p.EntityKind, m *p.Metadata) {
		if extra != nil {
			extra(c, w, kind, m)
		}
		if kind != p.KindTextDisplay {
			return
		}
		const billboard, text, width = 14, 22, 23
		const component, center, noWrap = 5, 3, 1 << 20
		var shown p.Text
		if m.CustomName != nil {
			shown = *m.CustomName
		}
		w.Byte(billboard)
		w.Byte(d.MetaTypes.Byte)
		w.Byte(center)
		w.Byte(text)
		w.Byte(component)
		w.String(d.Text(shown))
		w.Byte(width)
		w.Byte(d.MetaTypes.VarInt)
		w.VarInt(noWrap)
	}
}

func join(c *v110.Codec, t *tables, version int32, v *p.JoinGame) [][]byte {
	w := c.Packet("login")
	w.I32(v.EntityID)
	w.Bool(false) // hardcore
	w.Byte(byte(v.GameMode))
	w.I8(-1) // no previous game mode
	w.VarInt(int32(len(v.Worlds)))
	for _, n := range v.Worlds {
		w.String(n)
	}
	w.Bytes(t.Codec)
	w.String("minecraft:overworld") // dimension type
	w.String(v.World)
	w.I64(0) // hashed seed
	w.VarInt(v.MaxPlayers)
	w.VarInt(v.ViewDistance)
	w.VarInt(v.ViewDistance) // simulation distance
	w.Bool(false)            // reduced debug info
	w.Bool(true)             // respawn screen
	w.Bool(false)            // debug world
	w.Bool(v.Flat)
	w.Bool(false) // death location

	var out [][]byte
	if version >= release1193 {
		f := c.Packet("feature_flags")
		f.VarInt(1)
		f.String("minecraft:vanilla")
		out = append(out, f.B)
	}
	// Server Data declares that secure chat is not enforced.
	s := c.Packet("server_data")
	if version >= release1194 {
		s.String(`{"text":""}`) // motd
	} else {
		s.Bool(false) // motd
	}
	s.Bool(false) // icon
	if version <= release1192 {
		s.Bool(false) // previews chat
	}
	if version >= release1192 {
		s.Bool(false) // enforces secure chat
	}
	return append(out, w.B, s.B)
}

// playerChat writes a chat line without a signature. Chat type 0 is
// minecraft:chat.
func playerChat(c *v110.Codec, w *p.Writer, version int32, v *p.PlayerChat) {
	now := time.Now().UnixMilli()
	name := c.Dialect().Text(v.Name)
	switch version {
	case release119:
		w.String(c.Dialect().Text(p.T(v.Message)))
		w.Bool(false) // unsigned content
		w.VarInt(0)   // chat type
		w.UUID(v.Sender)
		w.String(name)
		w.Bool(false) // team
		w.I64(now)
		w.I64(0)    // salt
		w.VarInt(0) // signature
		return
	case release1192:
		w.Bool(false) // previous signature
		w.UUID(v.Sender)
		w.VarInt(0) // signature
		w.String(v.Message)
		w.Bool(false) // formatted message
	default:
		w.UUID(v.Sender)
		w.VarInt(0)   // index
		w.Bool(false) // signature
		w.String(v.Message)
	}
	w.I64(now)
	w.I64(0)      // salt
	w.VarInt(0)   // previous messages
	w.Bool(false) // unsigned content
	w.VarInt(0)   // filter
	w.VarInt(0)   // chat type
	w.String(name)
	w.Bool(false) // target
}

func spawn(c *v110.Codec, id int32, uuid p.UUID, kind int32, at p.Location, head float32, data int32, vel p.Vec3) ([][]byte, error) {
	t, ok := c.EntityType(kind)
	if !ok {
		return nil, nil
	}
	w := c.Packet("spawn_entity")
	w.VarInt(id)
	w.UUID(uuid)
	w.VarInt(t)
	pos64(w, at.Vec3)
	w.Angle(at.Pitch)
	w.Angle(at.Yaw)
	w.Angle(head)
	w.VarInt(data)
	velocity(w, vel)
	return v110.One(w)
}

// playerInfo writes the player list: actions until 1.19.2, a set of fields and
// a packet of its own for removals after.
func playerInfo(c *v110.Codec, version int32, v *p.PlayerInfo) [][]byte {
	if version <= release1192 {
		w := c.Packet("player_info")
		w.VarInt(int32(v.Action))
		w.VarInt(int32(len(v.Entries)))
		for _, e := range v.Entries {
			w.UUID(e.UUID)
			switch v.Action {
			case p.InfoAdd:
				w.String(e.Name)
				properties(w, e.Properties)
				w.VarInt(int32(e.GameMode))
				w.VarInt(e.Ping)
				optText(c, w, e.DisplayName)
				w.Bool(false) // chat key
			case p.InfoGameMode:
				w.VarInt(int32(e.GameMode))
			case p.InfoLatency:
				w.VarInt(e.Ping)
			case p.InfoDisplayName:
				optText(c, w, e.DisplayName)
			}
		}
		return [][]byte{w.B}
	}
	if v.Action == p.InfoRemove {
		w := c.Packet("player_remove")
		w.VarInt(int32(len(v.Entries)))
		for _, e := range v.Entries {
			w.UUID(e.UUID)
		}
		return [][]byte{w.B}
	}
	const add, gameMode, listed, latency, display = 0x01, 0x04, 0x08, 0x10, 0x20
	var actions byte
	switch v.Action {
	case p.InfoAdd:
		actions = add | gameMode | listed | latency | display
	case p.InfoGameMode:
		actions = gameMode
	case p.InfoLatency:
		actions = latency
	case p.InfoDisplayName:
		actions = display
	}
	w := c.Packet("player_info")
	w.Byte(actions)
	w.VarInt(int32(len(v.Entries)))
	for _, e := range v.Entries {
		w.UUID(e.UUID)
		if actions&add != 0 {
			w.String(e.Name)
			properties(w, e.Properties)
		}
		if actions&gameMode != 0 {
			w.VarInt(int32(e.GameMode))
		}
		if actions&listed != 0 {
			w.Bool(true)
		}
		if actions&latency != 0 {
			w.VarInt(e.Ping)
		}
		if actions&display != 0 {
			optText(c, w, e.DisplayName)
		}
	}
	return [][]byte{w.B}
}

// sound writes a sound by name; only entity sounds before 1.19.3 need the
// registry ID.
func sound(c *v110.Codec, t *tables, version int32, v *p.Sound) ([][]byte, error) {
	name := mcdata.Show(mcdata.SoundContent, c.Protocol(), trim(v.Name))
	if name == "" {
		return nil, nil
	}
	name = c.Dialect().SoundName(name)
	holder := func(w *p.Writer) { // inline sound event
		w.VarInt(0)
		w.String(full(name))
		w.Bool(false) // no fixed range
	}
	id, known := t.Sounds[trim(name)]
	var w *p.Writer
	switch {
	case v.EntityID != 0 && (version >= release1193 || known):
		w = c.Packet("entity_sound_effect")
		if version >= release1193 {
			holder(w)
		} else {
			w.VarInt(id)
		}
		w.VarInt(v.Category)
		w.VarInt(v.EntityID)
	default:
		if version >= release1193 {
			w = c.Packet("sound_effect")
			holder(w)
		} else {
			w = c.Packet("named_sound_effect")
			w.String(full(name))
		}
		w.VarInt(v.Category)
		w.I32(int32(v.Pos.X * 8))
		w.I32(int32(v.Pos.Y * 8))
		w.I32(int32(v.Pos.Z * 8))
	}
	w.F32(v.Volume)
	w.F32(v.Pitch)
	w.I64(0) // seed
	return v110.One(w)
}

func particles(c *v110.Codec, t *tables, v *p.Particles) ([][]byte, error) {
	name, block := trim(v.Name), v.Block
	if name == "barrier" || name == "light" { // one particle since 1.18
		name, block = "block_marker", mcdata.State(name)
	}
	name = mcdata.Show(mcdata.ParticleContent, c.Protocol(), name)
	id, ok := t.Particles[name]
	if !ok || name == "vibration" {
		return nil, nil
	}
	w := c.Packet("world_particles")
	w.VarInt(id)
	w.Bool(v.Long)
	pos64(w, v.Pos)
	vec32(w, v.Offset)
	w.F32(v.Speed)
	w.I32(v.Count)
	scale := v.Scale
	if scale == 0 {
		scale = 1
	}
	rgb := func(c [3]float32) { w.F32(c[0]); w.F32(c[1]); w.F32(c[2]) }
	switch name {
	case "block", "block_marker", "falling_dust":
		w.VarInt(c.State(block))
	case "dust":
		rgb(v.Color)
		w.F32(scale)
	case "dust_color_transition":
		rgb(v.Color)
		w.F32(scale)
		rgb(v.ToColor)
	case "item":
		c.Dialect().WriteSlot(c, w, v.Item)
	case "sculk_charge":
		w.F32(0) // roll
	case "shriek":
		w.VarInt(0) // delay
	}
	return v110.One(w)
}

// commands declares literals with one free argument each, suggested by the
// server.
func commands(w *p.Writer, names []string) {
	w.VarInt(int32(1 + 2*len(names)))
	w.Byte(0) // root
	w.VarInt(int32(len(names)))
	for i := range names {
		w.VarInt(int32(1 + 2*i))
	}
	for i, n := range names {
		w.Byte(0x01 | 0x04) // literal, executable
		w.VarInt(1)
		w.VarInt(int32(2 + 2*i))
		w.String(n)
		w.Byte(0x02 | 0x04 | 0x10) // argument, executable, custom suggestions
		w.VarInt(0)
		w.String("args")
		w.VarInt(5) // brigadier:string
		w.VarInt(2) // greedy
		w.String("minecraft:ask_server")
	}
	w.VarInt(0) // root index
}
