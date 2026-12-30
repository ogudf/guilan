package v775

import (
	"math/rand/v2"
	"testing"

	p "github.com/ogudf/guilan/protocol"
	v110 "github.com/ogudf/guilan/protocol/v110"
	"github.com/ogudf/guilan/protocol/v110/v110test"
)

func frame(c *v110.Codec, name string, body func(w *p.Writer)) []byte {
	w := &p.Writer{}
	w.VarInt(packet(c, name))
	if body != nil {
		body(w)
	}
	return w.B
}

func TestDecode(t *testing.T) {
	for protocol := int32(775); protocol <= 779; protocol++ {
		c := codec(t, protocol)
		got, err := c.Decode(p.StatePlay, frame(c, "attack", func(w *p.Writer) { w.VarInt(7) }))
		if u, ok := got.(*p.UseEntity); err != nil || !ok || u.Target != 7 || u.Action != p.UseAttack {
			t.Fatal(protocol, got, err)
		}
		got, err = c.Decode(p.StatePlay, frame(c, "use_entity", func(w *p.Writer) {
			w.VarInt(7)
			w.VarInt(1)
			w.Byte(0)
			w.Bool(true)
		}))
		if u, ok := got.(*p.UseEntity); err != nil || !ok || u.Action != p.UseInteract || u.Hand != p.OffHand || !u.Sneaking {
			t.Fatal(protocol, got, err)
		}
		dig := func(action int32) p.Packet {
			got, err := c.Decode(p.StatePlay, frame(c, "block_dig", func(w *p.Writer) {
				w.VarInt(action)
				w.Position(p.BlockPos{X: 1})
				w.Byte(1)
				w.VarInt(3)
			}))
			if err != nil {
				t.Fatal(protocol, action, err)
			}
			return got
		}
		release := int32(5)
		if protocol >= 777 {
			release = 6
			if got := dig(1); got != nil {
				t.Fatal(got)
			}
		}
		if d, ok := dig(release).(*p.PlayerDig); !ok || d.Status != p.ReleaseUse {
			t.Fatal(protocol, d)
		}
		swap := int32(6)
		switch {
		case protocol >= 778:
			swap = 8
			if got := dig(7); got != nil { // cancel use
				t.Fatal(got)
			}
		case protocol == 777:
			swap = 7
		}
		if d, ok := dig(swap).(*p.PlayerDig); !ok || d.Status != p.SwapHands {
			t.Fatal(protocol, "swap", d)
		}
		// Unknown bodies must never panic.
		for name := range c.Release().IDs[p.StatePlay].Serverbound {
			c.Decode(p.StatePlay, frame(c, name, nil))
		}
	}
	c := codec(t, 777)
	got, err := c.Decode(p.StatePlay, frame(c, "teleport_confirm", func(w *p.Writer) {
		w.VarInt(9)
		w.Bytes(make([]byte, 32))
	}))
	if v, ok := got.(*p.TeleportConfirm); err != nil || !ok || v.ID != 9 {
		t.Fatal(got, err)
	}
	got, err = c.Decode(p.StatePlay, frame(c, "punch", nil))
	if _, ok := got.(*p.ArmSwing); err != nil || !ok {
		t.Fatal(got, err)
	}
}

func FuzzDecode(f *testing.F) {
	f.Add([]byte{0})
	c := codec(f, 777)
	f.Fuzz(func(_ *testing.T, b []byte) { c.Decode(p.StatePlay, b) })
}

// Every play packet of 26.1 the codec reads is read as the schema lays it out.
func TestServerboundSchema(t *testing.T) {
	for version, file := range releases {
		s := v110test.LoadServerbound(t, "testdata/"+file+".json")
		c := codec(t, version)
		for name, id := range c.Release().IDs[p.StatePlay].Serverbound {
			read := c.Dialect().Decoder(p.StatePlay, name)
			// Items are components: see TestItems.
			if read == nil || name == "window_click" || name == "set_creative_slot" {
				continue
			}
			rng := rand.New(rand.NewPCG(1, uint64(id)))
			for range 200 {
				kind := name
				if name == "settings" {
					kind = "common_settings"
				}
				body, ok := s.Random(t, kind, rng)
				if !ok {
					t.Errorf("%d: %s (%#x) is not in the schema", version, name, id)
					break
				}
				r := &p.Reader{B: body}
				read(c, r)
				// Actions out of range are refused.
				if name == "entity_action" && r.Err != nil {
					continue
				}
				if r.Err != nil {
					t.Errorf("%d: %s: %x: %v", version, name, body, r.Err)
					break
				}
			}
		}
	}
}

// Damaged stacks and random serverbound packets do not panic.
func TestHostile(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 4))
	for protocol := int32(release261); protocol <= release2641; protocol++ {
		c := codec(t, protocol)
		w := &p.Writer{}
		c.Dialect().WriteSlot(c, w, full("shulker_box"))
		for range 5000 {
			body := append([]byte(nil), w.B...)
			for range 1 + rng.IntN(4) {
				body[rng.IntN(len(body))] = byte(rng.IntN(256))
			}
			c.Dialect().ReadSlot(c, &p.Reader{B: body[:1+rng.IntN(len(body))]})
		}
		for _, state := range []p.State{p.StateLogin, p.StateConfig, p.StatePlay} {
			for _, id := range c.Release().IDs[state].Serverbound {
				for range 300 {
					w := &p.Writer{}
					w.VarInt(id)
					for range rng.IntN(60) {
						w.Byte(byte(rng.IntN(8)))
					}
					c.Decode(state, w.B)
				}
			}
		}
	}
}
