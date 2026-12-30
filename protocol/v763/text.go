package v763

import (
	"encoding/json"

	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
)

// TextNBT converts a text component to its NBT form (1.20.3+).
func TextNBT(t p.Text) p.Compound {
	var v map[string]any
	if err := json.Unmarshal([]byte(t.JSON()), &v); err != nil {
		panic(err) // Text always produces valid JSON
	}
	return nbtValue(v).(p.Compound)
}

func nbtValue(v any) any {
	switch x := v.(type) {
	case map[string]any:
		c := p.Compound{}
		for k, e := range x {
			c[k] = nbtValue(e)
		}
		return c
	case []any:
		for i := range x {
			x[i] = nbtValue(x[i])
		}
		return x
	case bool:
		if x {
			return int8(1)
		}
		return int8(0)
	}
	return v // strings
}

// text writes a component: a JSON string before 1.20.3, NBT after.
func (g *release) text(c *v110.Codec, w *p.Writer, t p.Text) {
	if g.version >= release1203 {
		w.NetworkNBT(g.nbt(t))
		return
	}
	w.String(c.Dialect().Text(t))
}

func (g *release) optText(c *v110.Codec, w *p.Writer, t *p.Text) {
	w.Bool(t != nil)
	if t != nil {
		g.text(c, w, *t)
	}
}

func orDefault(s, d string) string {
	if s == "" {
		return d
	}
	return s
}

// chatColor is the ChatFormatting ordinal; 21 is reset.
func chatColor(name string) int32 {
	if name == "" {
		return 21
	}
	code := p.ColorCode(name)
	if code >= 'a' {
		return int32(code-'a') + 10
	}
	return int32(code - '0')
}

// texts sets the packets with chat components, which became NBT in 1.20.3 with
// other changes; before it they are those of 1.19.4.
func (g *release) texts(d *v110.Dialect) {
	on(d, "player_chat", g.playerChat)
	if g.version < release1203 {
		return
	}
	d.WriteComponent = g.text
	on(d, "add_resource_pack", func(c *v110.Codec, w *p.Writer, v *p.ResourcePack) {
		w.UUID(v.ID)
		w.String(v.URL)
		w.String(v.Hash)
		w.Bool(v.Required)
		g.optText(c, w, v.Prompt)
	})
	on(d, "remove_resource_pack", func(_ *v110.Codec, w *p.Writer, v *p.ResourcePackRemove) {
		w.Bool(true) // one pack, not all of them
		w.UUID(v.ID)
	})
	d.Read(play, "resource_pack_receive", func(_ *v110.Codec, r *p.Reader) p.Packet {
		return &p.ResourcePackStatus{ID: r.UUID(), Status: r.VarInt()}
	})
	on(d, "kick_disconnect", func(c *v110.Codec, w *p.Writer, v *p.Disconnect) { g.text(c, w, v.Reason) })
	on(d, "system_chat", func(c *v110.Codec, w *p.Writer, v *p.Chat) {
		g.text(c, w, v.Message)
		w.Bool(false) // not the action bar
	})
	on(d, "action_bar", func(c *v110.Codec, w *p.Writer, v *p.ActionBar) { g.text(c, w, v.Message) })
	on(d, "set_title_text", func(c *v110.Codec, w *p.Writer, v *p.Title) { g.text(c, w, v.Text) })
	on(d, "set_title_subtitle", func(c *v110.Codec, w *p.Writer, v *p.Subtitle) { g.text(c, w, v.Text) })
	on(d, "playerlist_header", func(c *v110.Codec, w *p.Writer, v *p.TabHeader) {
		g.text(c, w, v.Header)
		g.text(c, w, v.Footer)
	})
	on(d, "boss_bar", func(c *v110.Codec, w *p.Writer, v *p.BossBar) {
		w.UUID(v.UUID)
		a := v.Action
		w.VarInt(int32(a))
		if a == p.BossAdd || a == p.BossTitle {
			g.text(c, w, v.Title)
		}
		if a == p.BossAdd || a == p.BossHealth {
			w.F32(v.Health)
		}
		if a == p.BossAdd || a == p.BossStyle {
			w.VarInt(v.Color)
			w.VarInt(v.Division)
		}
		if a == p.BossAdd || a == p.BossFlags {
			w.Byte(v.Flags)
		}
	})
	on(d, "scoreboard_objective", func(c *v110.Codec, w *p.Writer, v *p.ScoreboardObjective) {
		w.String(v.Name)
		w.I8(v.Mode)
		if v.Mode != 1 {
			g.text(c, w, v.Title)
			if v.Hearts {
				w.VarInt(1)
			} else {
				w.VarInt(0)
			}
			w.Bool(v.HideNumbers) // has a number format
			if v.HideNumbers {
				w.VarInt(0) // blank
			}
		}
	})
	v110.On(d, play, func(c *v110.Codec, v *p.UpdateScore) ([][]byte, error) {
		if v.Remove {
			w := c.Packet("reset_score")
			w.String(v.Entry)
			w.Bool(true)
			w.String(v.Objective)
			return v110.One(w)
		}
		w := c.Packet("scoreboard_score")
		w.String(v.Entry)
		w.String(v.Objective)
		w.VarInt(v.Value)
		w.Bool(false) // display name
		w.Bool(false) // number format
		return v110.One(w)
	})
	on(d, "teams", func(c *v110.Codec, w *p.Writer, v *p.Teams) {
		w.String(v.Name)
		w.I8(v.Mode)
		if v.Mode == 0 || v.Mode == 2 {
			g.text(c, w, v.DisplayName)
			var f byte
			if v.FriendlyFire {
				f |= 1
			}
			if v.SeeInvisible {
				f |= 2
			}
			w.Byte(f)
			w.String(orDefault(v.NameTag, "always"))
			w.String(orDefault(v.Collision, "always"))
			w.VarInt(chatColor(v.Color))
			g.text(c, w, v.Prefix)
			g.text(c, w, v.Suffix)
		}
		if v.Mode == 0 || v.Mode == 3 || v.Mode == 4 {
			w.VarInt(int32(len(v.Members)))
			for _, m := range v.Members {
				w.String(m)
			}
		}
	})
	list := v110.EncoderOf[p.PlayerInfo](d, play)
	v110.On(d, play, func(c *v110.Codec, v *p.PlayerInfo) ([][]byte, error) {
		// Only the display name is a component.
		const add, gameMode, listed, latency, display = 0x01, 0x04, 0x08, 0x10, 0x20
		var actions byte
		switch v.Action {
		case p.InfoAdd:
			actions = add | gameMode | listed | latency | display
		case p.InfoDisplayName:
			actions = display
		default:
			return list(c, v)
		}
		w := c.Packet("player_info")
		w.Byte(actions)
		w.VarInt(int32(len(v.Entries)))
		for _, e := range v.Entries {
			w.UUID(e.UUID)
			if actions&add != 0 {
				w.String(e.Name)
				w.VarInt(int32(len(e.Properties)))
				for _, pr := range e.Properties {
					w.String(pr.Name)
					w.String(pr.Value)
					w.Bool(pr.Signature != "")
					if pr.Signature != "" {
						w.String(pr.Signature)
					}
				}
				w.VarInt(int32(e.GameMode))
				w.Bool(true) // listed
				w.VarInt(e.Ping)
			}
			g.optText(c, w, e.DisplayName)
		}
		return v110.One(w)
	})
	on(d, "explosion", func(_ *v110.Codec, w *p.Writer, v *p.Explosion) {
		pos64(w, v.Pos)
		w.F32(v.Radius)
		w.VarInt(int32(len(v.Blocks)))
		for _, b := range v.Blocks {
			w.I8(b[0])
			w.I8(b[1])
			w.I8(b[2])
		}
		vec32(w, v.PlayerMotion)
		if len(v.Blocks) > 0 {
			w.VarInt(1) // destroy
		} else {
			w.VarInt(0)
		}
		w.VarInt(g.t.Particles["explosion"])
		w.VarInt(g.t.Particles["explosion_emitter"])
		w.VarInt(0) // inline sound
		w.String("minecraft:entity.generic.explode")
		w.Bool(false) // no fixed range
	})
}
