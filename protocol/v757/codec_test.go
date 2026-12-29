package v757

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
	"github.com/ogudf/guilan/protocol/v110/v110test"
)

var releases = map[int32]string{757: "protocol757", 758: "protocol758"}

func codec(n int32) *v110.Codec {
	c, _ := p.NewCodec(n)
	return c.(*v110.Codec)
}

func testChunk() *p.ChunkData {
	s := &p.ChunkSection{NonAir: 2}
	s.Blocks[1], s.Blocks[255] = mcdata.State("chest"), mcdata.State("red_bed")
	d := &p.ChunkSection{NonAir: 300}
	for i := range 300 {
		d.Blocks[i] = uint16(i + 1)
	}
	c := &p.ChunkData{X: 3, Z: -2}
	c.Sections[0], c.Sections[2] = s, d
	return c
}

func TestSchema(t *testing.T) {
	extra := []p.Packet{&p.UpdateTags{}, testChunk(), &p.StopSound{},
		&p.BlockChange{State: mcdata.State("red_bed")},
		&p.Sound{Name: "music.overworld.grove"}}
	for _, name := range []string{"barrier", "light", "block", "dust", "dust_color_transition", "small_flame"} {
		extra = append(extra, &p.Particles{Name: name, Count: 1, Block: 1})
	}
	v110test.Schema(t, releases, extra...)
}

func TestContent(t *testing.T) {
	pigstep, otherside := mcdata.ItemID("music_disc_pigstep"), mcdata.ItemID(disc)
	for n := range releases {
		c := codec(n)
		for id, wire := range map[int32]int32{pigstep: discID + 1, otherside: discID} {
			if got, _ := c.Item(id); got != wire {
				t.Error(n, mcdata.ItemName(id), got)
			}
			w := &p.Writer{}
			c.Dialect().WriteSlot(c, w, p.Stack(id, 1))
			if got := c.Dialect().ReadSlot(c, &p.Reader{B: w.B}); got.ID != id {
				t.Error(n, "back", mcdata.ItemName(id), got.ID)
			}
		}
		for name, id := range map[string]int32{"block": 2, "dust": 14, "falling_dust": 24, "item": 35, "flame": 25} {
			if name != "flame" && c.Dialect().Particles[name] != id {
				t.Error(n, name, c.Dialect().Particles[name])
			}
		}
		out, err := c.Encode(p.StatePlay, &p.Particles{Name: "barrier", Count: 1})
		if err != nil || len(out) != 1 || out[0][4] != blockMarker {
			t.Error(n, "barrier", out, err)
		}
	}
	if got, _ := codec(756).Item(otherside); got != pigstep {
		t.Error("1.17 disc", got)
	}
}

// The block entities of a chunk are typed by the 1.18 registry.
func TestBlockEntities(t *testing.T) {
	out, err := codec(757).Encode(p.StatePlay, testChunk())
	if err != nil || len(out) != 1 {
		t.Fatal(out, err)
	}
	r := &p.Reader{B: out[0]}
	r.VarInt()
	r.I32()
	r.I32()
	r.NBT()
	r.Bytes(int(r.VarInt()))
	if n := r.VarInt(); n != 2 {
		t.Fatal("entities", n)
	}
	for _, want := range []int32{1, 23} {
		r.Byte()
		r.I16()
		if got := r.VarInt(); got != want {
			t.Error("type", got, want)
		}
		r.NBT()
	}
}

func TestDecodeSettings(t *testing.T) {
	c := codec(757)
	w := &p.Writer{}
	w.VarInt(c.Release().IDs[p.StatePlay].Serverbound["settings"])
	w.String("pt_br")
	w.I8(8)
	w.VarInt(0)
	w.Bool(true)
	w.Byte(0x7f)
	w.VarInt(1)
	w.Bool(false)
	w.Bool(true)
	got, err := c.Decode(p.StatePlay, w.B)
	if err != nil || got.(*p.ClientSettings).Locale != "pt_br" {
		t.Fatal(got, err)
	}
	if _, err := c.Decode(p.StatePlay, w.B[:len(w.B)-1]); err == nil {
		t.Fatal("1.17 layout accepted")
	}
}
