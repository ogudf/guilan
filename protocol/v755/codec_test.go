package v755

import (
	"reflect"
	"testing"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
	"github.com/ogudf/guilan/protocol/v110/v110test"
)

var releases = map[int32]string{755: "protocol755", 756: "protocol756"}

func codec(n int32) *v110.Codec {
	c, _ := p.NewCodec(n)
	return c.(*v110.Codec)
}

func TestSchema(t *testing.T) {
	sword := p.Stack(mcdata.ItemID("netherite_sword"), 1)
	extra := []p.Packet{&p.UpdateTags{}, &p.DeclareCommands{Commands: []string{"kit"}},
		&p.StopSound{}, &p.UpdateViewPosition{}, &p.UpdateViewDistance{Distance: 8},
		&p.Sound{Name: "item.sweet_berries.pick_from_bush"}, &p.DigAck{Success: true},
		&p.MultiBlockChange{Changes: []p.BlockChange{{Pos: p.BlockPos{X: -3, Y: 70, Z: 5}, State: mcdata.State("deepslate")}}},
		&p.WindowItems{Items: []p.ItemStack{sword}, Cursor: sword, StateID: 3},
		&p.SpawnLiving{EntityID: 4, Type: mcdata.EntityID("axolotl")},
		&p.OpenWindow{WindowID: 1, Type: p.WindowSmoker},
		&p.EntityMetadata{EntityID: 1, Kind: p.KindPlayer, Meta: p.Metadata{Pose: p.PoseDying}}}
	for _, name := range []string{"dust_color_transition", "small_flame", "soul_fire_flame", "barrier", "light"} {
		extra = append(extra, &p.Particles{Name: name, Count: 1})
	}
	v110test.Schema(t, releases, extra...)
}

// What 1.17 added reaches it as itself and 1.16 as something it has.
func TestContent(t *testing.T) {
	for name := range introduced().Blocks {
		s := mcdata.State(name)
		if mcdata.ShowState(755, s) != s || name != "light" && codec(754).State(s) == 0 {
			t.Error("block", name)
		}
		if codec(755).State(s) != int32(s) {
			t.Error("state", name)
		}
	}
	for name, as := range introduced().Blocks {
		if as != "" && mcdata.ShowState(754, mcdata.State(name)) == 0 {
			t.Error("no stand-in", name, as)
		}
	}
	for name, as := range introduced().Items {
		mcdata.ItemID(name)
		mcdata.ItemID(as)
	}
	for _, name := range []string{"copper_ingot", "waxed_cut_copper_slab", "netherite_sword", "candle", "light"} {
		for _, n := range []int32{754, 755, 756} {
			c, s := codec(n), p.Stack(mcdata.ItemID(name), 1)
			w := &p.Writer{}
			c.Dialect().WriteSlot(c, w, s)
			if got := c.Dialect().ReadSlot(c, &p.Reader{B: w.B}); got.ID != s.ID {
				t.Error(n, name, mcdata.ItemName(got.ID))
			}
		}
	}
}

func TestDecode(t *testing.T) {
	for n := range releases {
		c := codec(n)
		decode := func(name string, body ...byte) p.Packet {
			t.Helper()
			id, ok := c.Release().IDs[p.StatePlay].Serverbound[name]
			if !ok {
				t.Fatal(n, "no packet", name)
			}
			pk, err := c.Decode(p.StatePlay, append([]byte{byte(id)}, body...))
			if err != nil {
				t.Fatal(n, name, err)
			}
			return pk
		}
		if v, ok := decode("pong", 0, 1, 0x11, 0x70).(*p.Pong); !ok || v.ID != 70000 {
			t.Error(n, "pong", v)
		}
		// Window 0, (state 5,) slot 36, button 0, mode 1, one empty change and
		// an empty cursor.
		body := []byte{0, 0, 36, 0, 1, 1, 0, 36, 0, 0}
		want := &p.ClickWindow{Slot: 36, Mode: 1, Changed: []p.SlotChange{{Slot: 36}}}
		if n >= stateIDs {
			body = append([]byte{0, 5}, body[1:]...)
			want.StateID = 5
		}
		if k := decode("window_click", body...); !reflect.DeepEqual(k, want) {
			t.Errorf("%d: %+v", n, k)
		}
	}
}
