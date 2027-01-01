package v404

import (
	"math/bits"
	"strings"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
)

// section writes one non-empty chunk section.
func section(c *v110.Codec, w *p.Writer, s *p.ChunkSection) {
	index := map[uint16]int{}
	var palette []uint16
	states := make([]uint64, len(s.Blocks))
	for i, b := range s.Blocks {
		b := uint16(c.State(b))
		j, ok := index[b]
		if !ok {
			j = len(palette)
			index[b] = j
			palette = append(palette, b)
		}
		states[i] = uint64(j)
	}
	size := max(4, bits.Len(uint(len(palette)-1)))
	if size > 8 { // no palette: the states themselves
		size = 14
		for i, v := range states {
			states[i] = uint64(palette[v])
		}
		w.Byte(byte(size))
	} else {
		w.Byte(byte(size))
		w.VarInt(int32(len(palette)))
		for _, b := range palette {
			w.VarInt(int32(b))
		}
	}
	longs := make([]uint64, (len(states)*size+63)/64) // entries span longs
	for i, v := range states {
		bit := i * size
		longs[bit/64] |= v << (bit % 64)
		if bit%64+size > 64 {
			longs[bit/64+1] |= v >> (64 - bit%64)
		}
	}
	w.VarInt(int32(len(longs)))
	for _, v := range longs {
		w.I64(int64(v))
	}
}

func biomes(_ *v110.Codec, w *p.Writer) {
	for range 256 {
		w.I32(1) // plains
	}
}

// blockEntity is the block entity a state has. Colors and skull kinds are in
// the state: there is no data but the position.
func blockEntity(c *v110.Codec, state uint16, pos p.BlockPos) (p.Compound, byte) {
	n := mcdata.BlockName(mcdata.Legacy(mcdata.ShowState(c.Protocol(), state)))
	var kind string
	var action byte // of Update Block Entity; 0 is ignored by the client
	switch {
	case n == "chest" || n == "ender_chest" || n == "trapped_chest" || n == "beacon" || n == "conduit" ||
		n == "end_portal" || n == "enchanting_table":
		kind = n
	case strings.HasSuffix(n, "_bed"):
		kind, action = "bed", 11
	case strings.HasSuffix(n, "_sign"):
		kind = "sign"
	case strings.HasSuffix(n, "_banner"):
		kind, action = "banner", 6
	case strings.HasSuffix(n, "_head") && n != "piston_head" || strings.HasSuffix(n, "_skull"):
		kind, action = "skull", 4
	case strings.HasSuffix(n, "shulker_box"):
		kind = "shulker_box"
	default:
		return nil, 0
	}
	return p.Compound{"id": "minecraft:" + kind, "x": pos.X, "y": pos.Y, "z": pos.Z}, action
}

// formatting are the team color numbers; 21 is none.
var formatting = map[string]int32{
	"black": 0, "dark_blue": 1, "dark_green": 2, "dark_aqua": 3, "dark_red": 4, "dark_purple": 5,
	"gold": 6, "gray": 7, "dark_gray": 8, "blue": 9, "green": 10, "aqua": 11, "red": 12,
	"light_purple": 13, "yellow": 14, "white": 15,
}

// packets sets the packets whose layout changed or that are new.
func packets(d *v110.Dialect) {
	const s = p.StatePlay
	v110.On(d, s, func(c *v110.Codec, v *p.PluginMessage) ([][]byte, error) {
		w := c.Packet("custom_payload")
		w.String(v.Channel)
		w.Bytes(v.Data)
		return v110.One(w)
	})
	d.Read(s, "custom_payload", func(_ *v110.Codec, r *p.Reader) p.Packet {
		return &p.PluginMessage{Channel: r.String(32767), Data: append([]byte(nil), r.Rest()...)}
	})
	v110.On(d, s, func(c *v110.Codec, v *p.TabCompleteResponse) ([][]byte, error) {
		w := c.Packet("tab_complete")
		w.VarInt(v.Transaction)
		w.VarInt(v.Start)
		w.VarInt(v.Length)
		w.VarInt(int32(len(v.Matches)))
		for _, m := range v.Matches {
			w.String(m)
			w.Bool(false) // tooltip
		}
		return v110.One(w)
	})
	d.Read(s, "tab_complete", func(_ *v110.Codec, r *p.Reader) p.Packet {
		return &p.TabCompleteRequest{Transaction: r.VarInt(), Text: r.String(32500)}
	})
	v110.On(d, s, declareCommands)
	v110.On(d, s, func(c *v110.Codec, v *p.TradeList) ([][]byte, error) {
		return v110.TradeListMessage(c, "minecraft:trader_list", v)
	})
	d.Read(s, "select_trade", func(_ *v110.Codec, r *p.Reader) p.Packet {
		return &p.SelectTrade{Index: r.VarInt()}
	})
	v110.On(d, s, func(c *v110.Codec, v *p.StopSound) ([][]byte, error) {
		name := strings.TrimPrefix(v.Name, "minecraft:")
		if name != "" {
			if name = mcdata.Show(mcdata.SoundContent, c.Protocol(), name); name == "" {
				return nil, nil
			}
			name = d.SoundName(name)
		}
		w := c.Packet("stop_sound")
		if name == "" {
			w.Byte(0) // all
		} else {
			w.Byte(2) // by name
			w.String(name)
		}
		return v110.One(w)
	})
	v110.On(d, s, func(c *v110.Codec, v *p.ScoreboardObjective) ([][]byte, error) {
		w := c.Packet("scoreboard_objective")
		w.String(v.Name)
		w.I8(v.Mode)
		if v.Mode != 1 {
			w.String(d.Text(v.Title))
			var kind int32
			if v.Hearts {
				kind = 1
			}
			w.VarInt(kind)
		}
		return v110.One(w)
	})
	v110.On(d, s, func(c *v110.Codec, v *p.Teams) ([][]byte, error) {
		w := c.Packet("teams")
		w.String(v.Name)
		w.I8(v.Mode)
		if v.Mode == 0 || v.Mode == 2 {
			w.String(d.Text(v.DisplayName))
			var flags int8
			if v.FriendlyFire {
				flags |= 1
			}
			if v.SeeInvisible {
				flags |= 2
			}
			w.I8(flags)
			or := func(s string) string {
				if s == "" {
					return "always"
				}
				return s
			}
			w.String(or(v.NameTag))
			w.String(or(v.Collision))
			color, ok := formatting[v.Color]
			if !ok {
				color = 21
			}
			w.VarInt(color)
			w.String(d.Text(v.Prefix))
			w.String(d.Text(v.Suffix))
		}
		if v.Mode == 0 || v.Mode == 3 || v.Mode == 4 {
			w.VarInt(int32(len(v.Members)))
			for _, m := range v.Members {
				w.String(m)
			}
		}
		return v110.One(w)
	})
	v110.On(d, s, particles)
}

// declareCommands lists each command with one greedy argument the server
// completes.
func declareCommands(c *v110.Codec, v *p.DeclareCommands) ([][]byte, error) {
	w := c.Packet("declare_commands")
	w.VarInt(int32(1 + 2*len(v.Commands)))
	w.Byte(0) // root
	w.VarInt(int32(len(v.Commands)))
	for i := range v.Commands {
		w.VarInt(int32(1 + 2*i))
	}
	for i, n := range v.Commands {
		w.Byte(0x01 | 0x04) // literal, executable
		w.VarInt(1)
		w.VarInt(int32(2 + 2*i))
		w.String(n)
		w.Byte(0x02 | 0x04 | 0x10) // argument, executable, custom suggestions
		w.VarInt(0)
		w.String("args")
		w.String("brigadier:string")
		w.VarInt(2) // greedy
		w.String("minecraft:ask_server")
	}
	w.VarInt(0) // root index
	return v110.One(w)
}

// particles writes the data typed by particle; dust has its color.
func particles(c *v110.Codec, v *p.Particles) ([][]byte, error) {
	d := c.Dialect()
	name := mcdata.Show(mcdata.ParticleContent, c.Protocol(), strings.TrimPrefix(v.Name, "minecraft:"))
	if name == "" {
		return nil, nil
	}
	id, ok := d.Particles[name]
	if !ok {
		name, id = "poof", d.Particles["poof"]
	}
	// An item particle without an item the client has would break it.
	if item, _ := c.Item(v.Item.ID); name == "item" && (v.Item.Empty() || item == 0) {
		return nil, nil
	}
	w := c.Packet("world_particles")
	w.I32(id)
	w.Bool(v.Long)
	for _, f := range []float64{v.Pos.X, v.Pos.Y, v.Pos.Z, v.Offset.X, v.Offset.Y, v.Offset.Z} {
		w.F32(float32(f))
	}
	w.F32(v.Speed)
	w.I32(v.Count)
	switch name {
	case "item":
		d.WriteSlot(c, w, v.Item)
	case "block", "falling_dust":
		w.VarInt(c.State(v.Block))
	case "dust":
		for _, f := range v.Color {
			w.F32(f)
		}
		scale := v.Scale
		if scale == 0 {
			scale = 1
		}
		w.F32(scale)
	}
	return v110.One(w)
}
