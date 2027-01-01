package a22

import (
	"bytes"
	"compress/gzip"
	"encoding/gob"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
	"github.com/ogudf/guilan/protocol/v110/v110test"
)

// reports is what the server.jar of the snapshot numbers, by name.
type reports struct {
	States, Blocks, Items, Entities, Particles, Menus []string
}

func load(t *testing.T) (r reports) {
	t.Helper()
	f, err := os.Open("testdata/reports.gob.gz")
	if err == nil {
		defer f.Close()
		var z *gzip.Reader
		if z, err = gzip.NewReader(f); err == nil {
			err = gob.NewDecoder(z).Decode(&r)
		}
	}
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func codec(t *testing.T, n int32) *v110.Codec {
	t.Helper()
	c, ok := p.NewCodec(n)
	if !ok {
		t.Fatal("no codec", n)
	}
	return c.(*v110.Codec)
}

func TestSchema(t *testing.T) {
	c := &p.ChunkData{X: 3, Z: -2}
	s := &p.ChunkSection{NonAir: 300}
	for i := range 300 {
		s.Blocks[i] = uint16(i + 1)
	}
	c.Sections[0] = s
	extra := []p.Packet{&p.UpdateTags{}, c, &p.StopSound{}, &p.BlockChange{State: mcdata.State("red_bed")}}
	for _, name := range []string{"barrier", "light", "block", "dust", "dust_color_transition", "small_flame"} {
		extra = append(extra, &p.Particles{Name: name, Count: 1, Block: 1})
	}
	v110test.Older(t, map[int32]string{Number: "protocol"}, []p.Packet{&p.TradeList{}}, extra...)
}

func TestRelease(t *testing.T) {
	c := codec(t, Number)
	if c.Protocol() != base || c.VersionName() != name || !slices.Contains(p.Snapshots(), Number) {
		t.Fatal(c.Protocol(), c.VersionName(), p.Snapshots())
	}
	// 1.18.2 keeps its own tables.
	old := codec(t, base)
	stone := mcdata.State("stone")
	if old.State(stone) == c.State(stone) {
		t.Fatal("the tables of 1.18.2 moved")
	}
}

// Every state and item goes out with the number the snapshot gives to what
// 1.18.2 would be shown.
func TestContent(t *testing.T) {
	r, c, old := load(t), codec(t, Number), codec(t, base)
	for s := range mcdata.States() {
		was := uint16(old.State(uint16(s)))
		got := r.States[c.State(uint16(s))]
		block, props, _ := strings.Cut(strings.TrimSuffix(got, "]"), "[")
		if block != mcdata.BlockName(was) && block != mcdata.Former(base, mcdata.BlockName(was)) {
			t.Fatalf("state %d: %s, want %s", s, got, mcdata.BlockName(was))
		}
		for _, kv := range strings.Split(props, ",") {
			k, v, ok := strings.Cut(kv, "=")
			if ok && mcdata.Property(was, k) != "" && mcdata.Property(was, k) != v {
				t.Fatalf("state %d: %s, %s was %s", s, got, k, mcdata.Property(was, k))
			}
		}
	}
	otherside := mcdata.ItemID(disc)
	for id := int32(1); mcdata.ItemName(id) != ""; id++ {
		was, _ := old.Item(id)
		got, _ := c.Item(id)
		want := ""
		switch {
		case was == 0:
			want = "air"
		case was == 1027:
			want = disc
		case was > 1027:
			want = mcdata.ItemName(was - 1)
		default:
			want = mcdata.ItemName(was)
		}
		if r.Items[got] != want && r.Items[got] != mcdata.Former(base, want) {
			t.Fatal("item", mcdata.ItemName(id), r.Items[got], want)
		}
	}
	for _, id := range []int32{mcdata.ItemID("stone"), otherside, mcdata.ItemID("music_disc_pigstep")} {
		w := &p.Writer{}
		c.Dialect().WriteSlot(c, w, p.Stack(id, 3))
		if got := c.Dialect().ReadSlot(c, &p.Reader{B: w.B}); got.ID != id || got.Count != 3 {
			t.Error("slot back", mcdata.ItemName(id), got)
		}
	}
}

func TestEntitiesAndParticles(t *testing.T) {
	r, c, old := load(t), codec(t, Number), codec(t, base)
	for kind := int32(0); mcdata.EntityName(kind) != ""; kind++ {
		id, ok := c.EntityType(kind)
		was, had := old.EntityType(kind)
		if ok != had || id != was {
			t.Fatal("entity", mcdata.EntityName(kind), id, was)
		}
		if ok && mcdata.Show(mcdata.EntityContent, base, mcdata.EntityName(kind)) == mcdata.EntityName(kind) &&
			r.Entities[id] != mcdata.EntityName(kind) {
			t.Error("entity", mcdata.EntityName(kind), r.Entities[id])
		}
	}
	if len(c.Dialect().Particles) != len(old.Dialect().Particles) {
		t.Fatal("particles")
	}
	for n, id := range c.Dialect().Particles {
		if r.Particles[id] != n {
			t.Error("particle", n, r.Particles[id])
		}
	}
	out, err := c.Encode(p.StatePlay, &p.Particles{Name: "barrier", Count: 1})
	if err != nil || r.Particles[out[0][4]] != "block_marker" {
		t.Error("barrier", out, err)
	}
}

func TestWindows(t *testing.T) {
	r, c := load(t), codec(t, Number)
	for kind, menu := range map[int32]string{
		p.WindowGeneric9x3: "generic_9x3", p.WindowGeneric3x3: "generic_9x1", p.WindowHopper: "hopper",
		p.WindowFurnace: "furnace", p.WindowSmoker: "smoker", p.WindowBlastFurnace: "blast_furnace",
		22: "cartography_table", 23: "stonecutter",
	} {
		out, err := c.Encode(p.StatePlay, &p.OpenWindow{WindowID: 1, Type: kind})
		if err != nil || len(out) != 1 {
			t.Fatal(kind, out, err)
		}
		pr := &p.Reader{B: out[0]}
		pr.VarInt()
		pr.VarInt()
		if got := r.Menus[pr.VarInt()]; got != menu {
			t.Error(kind, got, menu)
		}
	}
	for _, pk := range []p.Packet{&p.TradeList{}} {
		if out, err := c.Encode(p.StatePlay, pk); err != nil || len(out) != 0 {
			t.Error(pk, out, err)
		}
	}
}

// Join Game and Respawn are those of 1.18.2 byte by byte.
func TestJoin(t *testing.T) {
	c, old := codec(t, Number), codec(t, base)
	for _, pk := range []p.Packet{
		&p.JoinGame{EntityID: 1, Worlds: []string{"minecraft:overworld"}, World: "minecraft:overworld"},
		&p.Respawn{World: "minecraft:overworld"},
	} {
		a, err := c.Encode(p.StatePlay, pk)
		b, err2 := old.Encode(p.StatePlay, pk)
		if err != nil || err2 != nil || len(a) != 1 || !bytes.Equal(a[0], b[0]) {
			t.Error(pk, err, err2)
		}
	}
}

func TestServerbound(t *testing.T) {
	c := codec(t, Number)
	ids := c.Release().IDs[p.StatePlay].Serverbound
	if ids["arm_animation"] != 0x2c || ids["throw"] != 0x2d || ids["block_place"] != 0x2f || ids["use_item"] != 0x30 {
		t.Fatal(ids)
	}
	w := &p.Writer{}
	w.VarInt(ids["throw"])
	for range 3 {
		w.I64(0)
	}
	if got, err := c.Decode(p.StatePlay, w.B); got != nil || err != nil {
		t.Error("throw", got, err)
	}
	s := v110test.LoadServerbound(t, "testdata/protocol.json")
	for name := range ids {
		if _, ok := s.Random(t, name, rand.New(rand.NewPCG(1, 2))); !ok {
			t.Error("not in the schema", name)
		}
	}
	u := &p.Writer{}
	u.VarInt(ids["use_item"])
	u.VarInt(0)
	if got, err := c.Decode(p.StatePlay, u.B); got == nil || err != nil {
		t.Error("use item", got, err)
	}
}
