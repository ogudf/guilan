package v759

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110/v110test"
)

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
