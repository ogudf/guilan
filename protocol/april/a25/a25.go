// Package a25 implements the codec for 25w14craftmine, the April Fools
// snapshot of 2025, on top of protocol/v767 as 1.21.5 (protocol 770), whose
// blocks, items and packet formats it has. Nothing the snapshot added is sent
// but what the client needs to play as 1.21.5. Tables are built by
// tools/genapril/a25. Import for side effects.
package a25

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/gob"
	"slices"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/april/a25/table"
	"github.com/ogudf/guilan/protocol/v110"
	"github.com/ogudf/guilan/protocol/v767"
)

const (
	// number is what the client sends in the handshake.
	number = 1073742068
	base   = 770
	play   = p.StatePlay
)

//go:embed data.gob.gz
var raw []byte

// New returns the dialect of 25w14craftmine.
func New() *v110.Dialect {
	d, _ := build()
	return d
}

func build() (*v110.Dialect, *table.Data) {
	var data table.Data
	z, err := gzip.NewReader(bytes.NewReader(raw))
	if err == nil {
		err = gob.NewDecoder(z).Decode(&data)
	}
	if err != nil {
		panic(err)
	}
	old, r := v767.Table(base), &data.R
	t := &r.T
	t.States = make([]uint16, len(old.T.States))
	for i, s := range old.T.States {
		t.States[i] = uint16(data.States[s])
	}
	renumber := func(m map[int32]int32, to []int32) map[int32]int32 {
		out := make(map[int32]int32, len(m))
		for k, v := range m {
			out[k] = to[v]
		}
		return out
	}
	t.Blocks = renumber(old.T.Blocks, data.Blocks)
	t.Items = renumber(old.T.Items, data.Items)
	t.Entities = renumber(old.T.Entities, data.Entities)
	t.Effects = renumber(old.T.Effects, data.Effects)
	// The removed items stay out of the table, or they would also be what the
	// client's stand-in item is read back as.
	standIns := map[int32]int32{}
	for name := range data.Lacking {
		id := mcdata.ItemID(name)
		standIns[id] = t.Items[id]
		delete(t.Items, id)
	}
	d := v767.With(r, base)
	item := d.Item
	d.Item = func(c *v110.Codec, id int32) (int32, int16) {
		if wire, ok := standIns[id]; ok {
			return wire, 0
		}
		return item(c, id)
	}
	spawnInfo(d, data.Unlocks)
	windows(d)
	advancements(d)
	return d, &data
}

// entity is the key of the connection's own entity ID.
type entity struct{}

// spawnInfo completes Login and Respawn, and sends the unlocks: without them
// the client keeps only the hotbar of its inventory.
func spawnInfo(d *v110.Dialect, unlocks []int32) {
	complete := func(c *v110.Codec, out [][]byte, name string, id int32) [][]byte {
		wire := c.Release().IDs[play].Clientbound[name]
		for i, b := range out {
			if r := (p.Reader{B: b}); r.VarInt() == wire {
				// Both end in one more byte after the spawn info, which now
				// ends in "in a map" and two lists of world effects.
				out[i] = slices.Insert(b, len(b)-1, 0, 0, 0)
			}
		}
		w := c.Packet("player_unlocks")
		w.VarInt(id)
		w.Bool(true) // replaces all
		w.VarInt(0)  // exclusive ones switched on
		w.VarInt(0)  // visibility in the unlock screen
		w.VarInt(int32(len(unlocks)))
		for _, u := range unlocks {
			w.VarInt(u)
			w.Bool(true) // obtained
		}
		return append(out, w.B)
	}
	own := func(c *v110.Codec) *int32 { return c.Local(entity{}, func() any { return new(int32) }).(*int32) }
	join := v110.EncoderOf[p.JoinGame](d, play)
	v110.On(d, play, func(c *v110.Codec, v *p.JoinGame) ([][]byte, error) {
		out, err := join(c, v)
		if err != nil {
			return nil, err
		}
		*own(c) = v.EntityID
		return complete(c, out, "login", v.EntityID), nil
	})
	respawn := v110.EncoderOf[p.Respawn](d, play)
	v110.On(d, play, func(c *v110.Codec, v *p.Respawn) ([][]byte, error) {
		out, err := respawn(c, v)
		if err != nil {
			return nil, err
		}
		return complete(c, out, "respawn", *own(c)), nil
	})
}

// The inventory window has a 3x3 crafting grid, of which 1.21.5's 2x2 is the
// top left: 1.21.5 slots 1-4 are 1, 2, 4 and 5, and the rest moved up by 5.
const (
	baseSlots = 46
	slots     = baseSlots + 5
)

var grid = [...]int16{0, 1, 2, 4, 5}

func toWire(slot int16) int16 {
	switch {
	case slot < 0:
		return slot
	case int(slot) < len(grid):
		return grid[slot]
	}
	return slot + 5
}

// fromWire is false for the cells 1.21.5 lacks.
func fromWire(slot int16) (int16, bool) {
	switch {
	case slot < 0:
		return slot, true
	case slot >= 10:
		return slot - 5, true
	}
	i := slices.Index(grid[:], slot)
	return int16(i), i >= 0
}

func windows(d *v110.Dialect) {
	open := v110.EncoderOf[p.OpenWindow](d, play)
	v110.On(d, play, func(c *v110.Codec, v *p.OpenWindow) ([][]byte, error) {
		out, err := open(c, v)
		if err == nil && len(out) == 1 {
			out[0] = append(out[0], 0) // no additional data
		}
		return out, err
	})
	set := v110.EncoderOf[p.SetSlot](d, play)
	v110.On(d, play, func(c *v110.Codec, v *p.SetSlot) ([][]byte, error) {
		if v.WindowID == 0 {
			moved := *v
			moved.Slot = toWire(v.Slot)
			v = &moved
		}
		return set(c, v)
	})
	items := v110.EncoderOf[p.WindowItems](d, play)
	v110.On(d, play, func(c *v110.Codec, v *p.WindowItems) ([][]byte, error) {
		if v.WindowID == 0 {
			moved := *v
			moved.Items = make([]p.ItemStack, slots)
			for i, s := range v.Items[:min(len(v.Items), baseSlots)] {
				moved.Items[toWire(int16(i))] = s
			}
			v = &moved
		}
		return items(c, v)
	})
	click := d.Decoder(play, "window_click")
	d.Read(play, "window_click", func(c *v110.Codec, r *p.Reader) p.Packet {
		pk := click(c, r)
		k, ok := pk.(*p.ClickWindow)
		if !ok || k.WindowID != 0 {
			return pk
		}
		if k.Slot, ok = fromWire(k.Slot); !ok {
			k.Slot = -1 // refused, and the inventory is sent again
		}
		changed := k.Changed[:0]
		for _, s := range k.Changed {
			if s.Slot, ok = fromWire(s.Slot); ok {
				changed = append(changed, s)
			}
		}
		k.Changed = changed
		return k
	})
	creative := d.Decoder(play, "set_creative_slot")
	d.Read(play, "set_creative_slot", func(c *v110.Codec, r *p.Reader) p.Packet {
		pk := creative(c, r)
		if s, ok := pk.(*p.CreativeSlot); ok {
			if s.Slot, ok = fromWire(s.Slot); !ok {
				return nil
			}
		}
		return pk
	})
}

// advancements writes the 1.21.5 packet with the hint the snapshot added after
// the description, left empty.
func advancements(d *v110.Dialect) {
	v110.On(d, play, func(c *v110.Codec, v *p.Advancements) ([][]byte, error) {
		w := c.Packet("advancements")
		strings := func(list []string) {
			w.VarInt(int32(len(list)))
			for _, s := range list {
				w.String(s)
			}
		}
		w.Bool(v.Reset)
		w.VarInt(int32(len(v.Added)))
		for _, a := range v.Added {
			w.String(a.ID)
			w.Bool(a.Parent != "")
			if a.Parent != "" {
				w.String(a.Parent)
			}
			shown := a.Display
			w.Bool(true) // has a display
			d.WriteComponent(c, w, shown.Title)
			d.WriteComponent(c, w, shown.Description)
			d.WriteComponent(c, w, p.T("")) // hint
			d.WriteSlot(c, w, shown.Icon)
			w.VarInt(shown.Frame)
			var flags int32
			if shown.Background != "" {
				flags |= 1
			}
			if shown.Toast {
				flags |= 2
			}
			if shown.Hidden {
				flags |= 4
			}
			w.I32(flags)
			if shown.Background != "" {
				w.String(shown.Background)
			}
			w.F32(shown.X)
			w.F32(shown.Y)
			w.VarInt(int32(len(a.Requirements)))
			for _, group := range a.Requirements {
				strings(group)
			}
			w.Bool(false) // telemetry
		}
		w.VarInt(0) // none removed
		w.VarInt(int32(len(v.Progress)))
		for _, a := range v.Progress {
			w.String(a.ID)
			w.VarInt(int32(len(a.Criteria)))
			for _, k := range a.Criteria {
				w.String(k.Name)
				w.Bool(k.At != 0)
				if k.At != 0 {
					w.I64(k.At)
				}
			}
		}
		w.Bool(true) // show toasts
		return v110.One(w)
	})
}

func init() {
	d, data := build()
	t := &data.R.T
	d.Register(v110.Release{Protocol: base, Name: "25w14craftmine", Snapshot: number, IDs: map[p.State]v110.PacketIDs{
		p.StateLogin:  v110.PacketIDs(t.Login),
		p.StateConfig: v110.PacketIDs(t.Config),
		p.StatePlay:   v110.PacketIDs(t.Play),
	}})
}
