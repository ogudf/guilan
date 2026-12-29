package v759

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
	"github.com/ogudf/guilan/protocol/v110/v110test"
)

var releases = map[int32]string{759: "protocol759", 760: "protocol760", 761: "protocol761", 762: "protocol762"}

func codec(n int32) *v110.Codec {
	c, _ := p.NewCodec(n)
	return c.(*v110.Codec)
}

func TestSchema(t *testing.T) {
	sword := p.Stack(mcdata.ItemID("diamond_sword"), 1)
	extra := []p.Packet{&p.UpdateTags{}, &p.StopSound{}, &p.DigAck{},
		&p.BlockChange{State: mcdata.State("red_bed")},
		&p.Sound{Name: "music.overworld.grove"}, &p.Sound{Name: "entity.arrow.hit_player", EntityID: 2},
		&p.PlayerInfo{Action: p.InfoRemove, Entries: []p.PlayerInfoEntry{{}}},
		&p.EntityHurt{EntityID: 1, SourceID: 2}, &p.OpenWindow{WindowID: 1, Type: 22},
		&p.EntityMetadata{EntityID: 1, Kind: p.KindTextDisplay},
		&p.EntityMetadata{EntityID: 1, Kind: p.KindThrown, Meta: p.Metadata{Item: sword}}}
	for _, name := range []string{"barrier", "light", "block", "item", "dust", "dust_color_transition",
		"sculk_charge", "shriek"} {
		extra = append(extra, &p.Particles{Name: name, Count: 1, Block: 1, Item: sword})
	}
	v110test.Schema(t, releases, extra...)
}

func decode(t *testing.T, c *v110.Codec, state p.State, name string, body func(w *p.Writer)) p.Packet {
	t.Helper()
	id, ok := c.Release().IDs[state].Serverbound[name]
	if !ok {
		t.Fatal(c.Protocol(), "no serverbound", name)
	}
	w := &p.Writer{}
	w.VarInt(id)
	body(w)
	got, err := c.Decode(state, w.B)
	if err != nil {
		t.Fatal(c.Protocol(), name, err)
	}
	return got
}

func TestServerbound(t *testing.T) {
	for n := range releases {
		c := codec(n)
		cmd := decode(t, c, p.StatePlay, "chat_command", func(w *p.Writer) { w.String("spawn x"); w.I64(1) })
		if cmd.(*p.ChatMessage).Message != "/spawn x" {
			t.Fatal(cmd)
		}
		dig := decode(t, c, p.StatePlay, "block_dig", func(w *p.Writer) {
			w.VarInt(2)
			w.Position(p.BlockPos{Y: 64})
			w.I8(1)
			w.VarInt(9)
		})
		if dig.(*p.PlayerDig).Status != p.DigFinish {
			t.Fatal(dig)
		}
		// The block update carries the acknowledgement of sequence 9, once.
		out, _ := c.Encode(p.StatePlay, &p.BlockChange{State: 1})
		if len(out) != 2 || out[1][len(out[1])-1] != 9 {
			t.Fatalf("%d ack: %x", n, out)
		}
		if out, _ = c.Encode(p.StatePlay, &p.BlockChange{State: 1}); len(out) != 1 {
			t.Fatal(n, "acknowledged twice")
		}
		login := decode(t, c, p.StateLogin, "login_start", func(w *p.Writer) {
			w.String("Steve")
			if n <= release1192 {
				w.Bool(false)
			}
			if n >= release1192 {
				w.Bool(true)
				w.UUID(p.OfflineUUID("Steve"))
			}
		}).(*p.LoginStart)
		if login.Name != "Steve" || (login.UUID == p.UUID{}) != (n == release119) {
			t.Fatal(n, login)
		}
	}
}

// Items come back from the creative inventory as what they are.
func TestCreativeItems(t *testing.T) {
	for n := range releases {
		c := codec(n)
		for _, name := range []string{"diamond_sword", "music_disc_otherside", "music_disc_pigstep", "goat_horn", "echo_shard"} {
			want := p.Stack(mcdata.ItemID(name), 1)
			if name == "goat_horn" {
				want.Instrument = "ponder_goat_horn"
			}
			w := &p.Writer{}
			c.Dialect().WriteSlot(c, w, want)
			got := c.Dialect().ReadSlot(c, &p.Reader{B: w.B})
			if got.ID != want.ID || got.Instrument != want.Instrument || got.Name != nil {
				t.Error(n, name, got)
			}
		}
		// The disc is between Wait and "5".
		disc, _ := c.Item(mcdata.ItemID("music_disc_otherside"))
		wait, _ := c.Item(mcdata.ItemID("music_disc_wait"))
		if disc != wait+1 {
			t.Error(n, "disc", disc, wait)
		}
	}
}

// Releases before 1.19 are shown what they have.
func TestStandIns(t *testing.T) {
	c := codec(758)
	horn, _ := c.Item(mcdata.ItemID("goat_horn"))
	bone, _ := c.Item(mcdata.ItemID("bone"))
	if horn != bone {
		t.Error("horn", horn, bone)
	}
}
