package v755

import (
	"strings"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
)

// named sets a play packet written by body into one wire packet.
func named[T any](d *v110.Dialect, name string, body func(w *p.Writer, v *T)) {
	v110.On(d, p.StatePlay, func(c *v110.Codec, v *T) ([][]byte, error) {
		w := c.Packet(name)
		body(w, v)
		return v110.One(w)
	})
}

func pos64(w *p.Writer, v p.Vec3) { w.F64(v.X); w.F64(v.Y); w.F64(v.Z) }
func vec32(w *p.Writer, v p.Vec3) { w.F32(float32(v.X)); w.F32(float32(v.Y)); w.F32(float32(v.Z)) }

func join(c *v110.Codec, v *p.JoinGame) ([][]byte, error) {
	w := c.Packet("login")
	w.I32(v.EntityID)
	w.Bool(false) // hardcore
	w.Byte(byte(v.GameMode))
	w.I8(-1) // no previous game mode
	w.VarInt(int32(len(v.Worlds)))
	for _, n := range v.Worlds {
		w.String(n)
	}
	w.Bytes(dimensionCodec)
	w.Bytes(dimension)
	w.String(v.World)
	w.I64(0) // hashed seed
	w.VarInt(v.MaxPlayers)
	w.VarInt(v.ViewDistance)
	w.Bool(false) // reduced debug info
	w.Bool(true)  // respawn screen
	w.Bool(false) // debug world
	w.Bool(v.Flat)
	return v110.One(w)
}

// packets sets the packets whose layout changed or that are new.
func packets(d *v110.Dialect) {
	// 1.17 added "required" and the prompt; 1.20.3 replaces both handlers.
	named(d, "resource_pack_send", func(w *p.Writer, v *p.ResourcePack) {
		w.String(v.URL)
		w.String(v.Hash)
		w.Bool(v.Required)
		w.Bool(v.Prompt != nil)
		if v.Prompt != nil {
			w.String(d.Text(*v.Prompt))
		}
	})
	// Client Settings appended "disable text filtering".
	settings := d.Decoder(p.StatePlay, "settings")
	d.Read(p.StatePlay, "settings", func(c *v110.Codec, r *p.Reader) p.Packet {
		pk := settings(c, r)
		r.Bool()
		return pk
	})
	const s = p.StatePlay
	v110.On(d, s, join)
	named(d, "respawn", func(w *p.Writer, v *p.Respawn) {
		w.Bytes(dimension)
		w.String(v.World)
		w.I64(0) // hashed seed
		w.Byte(byte(v.GameMode))
		w.Byte(byte(v.Previous))
		w.Bool(false) // debug world
		w.Bool(v.Flat)
		w.Bool(v.KeepMeta)
	})
	v110.On(d, s, chunk)

	named(d, "ping", func(w *p.Writer, v *p.Ping) { w.I32(v.ID) })
	d.Read(s, "pong", func(_ *v110.Codec, r *p.Reader) p.Packet { return &p.Pong{ID: r.I32()} })

	// Titles and death have packets of their own.
	named(d, "set_title_text", func(w *p.Writer, v *p.Title) { w.String(d.Text(v.Text)) })
	named(d, "set_title_subtitle", func(w *p.Writer, v *p.Subtitle) { w.String(d.Text(v.Text)) })
	named(d, "action_bar", func(w *p.Writer, v *p.ActionBar) { w.String(d.Text(v.Message)) })
	named(d, "set_title_time", func(w *p.Writer, v *p.TitleTimes) {
		w.I32(v.FadeIn)
		w.I32(v.Stay)
		w.I32(v.FadeOut)
	})
	named(d, "clear_titles", func(w *p.Writer, v *p.ClearTitles) { w.Bool(v.Reset) })
	named(d, "death_combat_event", func(w *p.Writer, v *p.DeathMessage) {
		w.VarInt(v.PlayerID)
		w.I32(v.KillerID)
		w.String(d.Text(v.Message))
	})

	named(d, "position", func(w *p.Writer, v *p.PlayerPosition) {
		pos64(w, v.Loc.Vec3)
		w.F32(v.Loc.Yaw)
		w.F32(v.Loc.Pitch)
		w.Byte(0) // absolute
		w.VarInt(v.TeleportID)
		w.Bool(false) // dismount
	})
	v110.On(d, s, func(c *v110.Codec, v *p.SpawnPosition) ([][]byte, error) {
		w := c.Packet("spawn_position")
		d.WritePosition(w, v.Pos)
		w.F32(v.Angle)
		return v110.One(w)
	})
	named(d, "explosion", func(w *p.Writer, v *p.Explosion) {
		vec32(w, v.Pos)
		w.F32(v.Radius)
		w.VarInt(int32(len(v.Blocks)))
		for _, b := range v.Blocks {
			w.I8(b[0])
			w.I8(b[1])
			w.I8(b[2])
		}
		vec32(w, v.PlayerMotion)
	})
	named(d, "entity_update_attributes", func(w *p.Writer, v *p.EntityAttributes) {
		w.VarInt(v.EntityID)
		w.VarInt(int32(len(v.Attributes)))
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
	})
	// 1.17 destroys one entity per packet.
	v110.On(d, s, func(c *v110.Codec, v *p.DestroyEntities) ([][]byte, error) {
		if c.Protocol() >= stateIDs {
			w := c.Packet("entity_destroy")
			w.VarInt(int32(len(v.IDs)))
			for _, id := range v.IDs {
				w.VarInt(id)
			}
			return v110.One(w)
		}
		var out [][]byte
		for _, id := range v.IDs {
			w := c.Packet("destroy_entity")
			w.VarInt(id)
			out = append(out, w.B)
		}
		return out, nil
	})
	windows(d)

	particles := v110.EncoderOf[p.Particles](d, s)
	v110.On(d, s, func(c *v110.Codec, v *p.Particles) ([][]byte, error) {
		switch mcdata.Show(mcdata.ParticleContent, c.Protocol(), strings.TrimPrefix(v.Name, "minecraft:")) {
		case "vibration": // the guilan has no path for it
			return nil, nil
		case "dust_color_transition":
			id, ok := d.Particles["dust_color_transition"]
			if !ok {
				return nil, nil
			}
			scale := v.Scale
			if scale == 0 {
				scale = 1
			}
			w := c.Packet("world_particles")
			w.I32(id)
			w.Bool(v.Long)
			pos64(w, v.Pos)
			vec32(w, v.Offset)
			w.F32(v.Speed)
			w.I32(v.Count)
			for _, f := range v.Color {
				w.F32(f)
			}
			w.F32(scale)
			for _, f := range v.ToColor {
				w.F32(f)
			}
			return v110.One(w)
		}
		return particles(c, v)
	})
}

// windows sets the container packets: 1.17.1 numbers the state of the window.
func windows(d *v110.Dialect) {
	const s = p.StatePlay
	v110.On(d, s, func(c *v110.Codec, v *p.SetSlot) ([][]byte, error) {
		w := c.Packet("set_slot")
		w.I8(v.WindowID)
		if c.Protocol() >= stateIDs {
			w.VarInt(v.StateID)
		}
		w.I16(v.Slot)
		d.WriteSlot(c, w, v.Item)
		return v110.One(w)
	})
	v110.On(d, s, func(c *v110.Codec, v *p.WindowItems) ([][]byte, error) {
		w := c.Packet("window_items")
		w.Byte(v.WindowID)
		if c.Protocol() >= stateIDs {
			w.VarInt(v.StateID)
			w.VarInt(int32(len(v.Items)))
		} else {
			w.I16(int16(len(v.Items)))
		}
		for _, it := range v.Items {
			d.WriteSlot(c, w, it)
		}
		if c.Protocol() >= stateIDs {
			d.WriteSlot(c, w, v.Cursor)
		}
		return v110.One(w)
	})
	d.Read(s, "window_click", func(c *v110.Codec, r *p.Reader) p.Packet {
		k := &p.ClickWindow{WindowID: r.Byte()}
		if c.Protocol() >= stateIDs {
			k.StateID = r.VarInt()
		}
		k.Slot, k.Button, k.Mode = r.I16(), r.I8(), r.VarInt()
		for i, n := 0, r.Count(128); i < n && r.Err == nil; i++ {
			k.Changed = append(k.Changed, p.SlotChange{Slot: r.I16(), Item: d.ReadSlot(c, r)})
		}
		k.Cursor = d.ReadSlot(c, r)
		return k
	})
}
