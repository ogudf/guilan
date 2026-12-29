package v763

import (
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
)

// login appends the fields 1.20.5 added and reads the Login Start of 1.20.2,
// whose UUID is no longer optional.
func (g *release) login(d *v110.Dialect) {
	const s = p.StateLogin
	if g.version >= release1202 {
		d.Read(s, "login_start", func(_ *v110.Codec, r *p.Reader) p.Packet {
			return &p.LoginStart{Name: r.String(16), UUID: r.UUID()}
		})
		d.Read(s, "login_acknowledged", func(*v110.Codec, *p.Reader) p.Packet { return &p.LoginAcknowledged{} })
	}
	if g.version < release1205 {
		return
	}
	success := v110.EncoderOf[p.LoginSuccess](d, s)
	v110.On(d, s, func(c *v110.Codec, v *p.LoginSuccess) ([][]byte, error) {
		out, err := success(c, v)
		if err == nil {
			out[0] = append(out[0], 0) // strict error handling
		}
		return out, err
	})
	request := v110.EncoderOf[p.EncryptionRequest](d, s)
	v110.On(d, s, func(c *v110.Codec, v *p.EncryptionRequest) ([][]byte, error) {
		out, err := request(c, v)
		if err == nil {
			authenticate := byte(1)
			if v.SkipAuth {
				authenticate = 0
			}
			out[0] = append(out[0], authenticate)
		}
		return out, err
	})
}

// configuration writes a packet of the configuration phase.
func configuration[T any](d *v110.Dialect, name string, f func(c *v110.Codec, w *p.Writer, v *T)) {
	v110.On(d, p.StateConfig, func(c *v110.Codec, v *T) ([][]byte, error) {
		w := c.PacketIn(p.StateConfig, name)
		f(c, w, v)
		return v110.One(w)
	})
}

func (g *release) config(d *v110.Dialect) {
	const s = p.StateConfig
	v110.On(d, s, func(c *v110.Codec, _ *p.ConfigStart) ([][]byte, error) {
		var out [][]byte
		for _, body := range g.t.Registries {
			w := c.PacketIn(s, "registry_data")
			w.Bytes(body)
			out = append(out, w.B)
		}
		f := c.PacketIn(s, "feature_flags")
		f.VarInt(1)
		f.String("minecraft:vanilla")
		t := c.PacketIn(s, "tags")
		t.Bytes(g.t.Tags)
		return append(out, f.B, t.B), nil
	})
	configuration(d, "finish_configuration", func(*v110.Codec, *p.Writer, *p.ConfigFinish) {})
	configuration(d, "disconnect", func(c *v110.Codec, w *p.Writer, v *p.Disconnect) { g.text(c, w, v.Reason) })
	configuration(d, "keep_alive", func(_ *v110.Codec, w *p.Writer, v *p.KeepAlive) { w.I64(v.ID) })
	configuration(d, "custom_payload", func(_ *v110.Codec, w *p.Writer, v *p.PluginMessage) {
		w.String(v.Channel)
		w.Bytes(v.Data)
	})
	if g.version >= release1205 {
		configuration(d, "transfer", writeTransfer)
	}
	d.Read(s, "finish_configuration", func(*v110.Codec, *p.Reader) p.Packet { return &p.ConfigFinishAck{} })
	for _, name := range []string{"settings", "custom_payload"} {
		d.Read(s, name, d.Decoder(play, name))
	}
}

// serverbound reads the split chat command and the item packets of 1.20.5.
func (g *release) serverbound(d *v110.Dialect) {
	if g.version < release1205 {
		return
	}
	// The signed form carries the timestamp, salt and signatures.
	d.Read(play, "chat_command_signed", d.Decoder(play, "chat_command"))
	d.Read(play, "window_click", func(c *v110.Codec, r *p.Reader) p.Packet {
		k := &p.ClickWindow{WindowID: r.Byte(), StateID: r.VarInt(), Slot: r.I16(), Button: r.I8(), Mode: r.VarInt()}
		for i, n := 0, r.Count(128); i < n && r.Err == nil; i++ {
			slot := r.I16()
			if g.format >= release1215 {
				k.Changed = append(k.Changed, p.SlotChange{Slot: slot, Item: g.readHashed(r)})
				continue
			}
			item, complete := g.readComponents(c, r, 0)
			k.Changed = append(k.Changed, p.SlotChange{Slot: slot, Item: item})
			if !complete {
				return k // nothing after it can be read
			}
		}
		if g.format >= release1215 {
			k.Cursor = g.readHashed(r)
		} else {
			k.Cursor, _ = g.readComponents(c, r, 0)
		}
		return k
	})
	if g.format >= release1215 {
		d.Read(play, "set_creative_slot", func(c *v110.Codec, r *p.Reader) p.Packet {
			slot := r.I16()
			item, _ := g.readStack(c, r, 0, true)
			return &p.CreativeSlot{Slot: slot, Item: item}
		})
	}
}
