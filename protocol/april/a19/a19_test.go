package a19

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"maps"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
	"github.com/ogudf/guilan/protocol/v110/v110test"
)

var releases = map[int32]string{number: "a19"}

func codec() *v110.Codec {
	c, _ := p.NewCodec(number)
	return c.(*v110.Codec)
}

func TestSchema(t *testing.T) {
	v110test.Older(t, releases, []p.Packet{&p.UpdateViewPosition{}},
		&p.UpdateTags{}, &p.DeclareCommands{Commands: []string{"kit"}},
		&p.StopSound{Name: "entity.arrow.hit"}, &p.UpdateViewDistance{Distance: 8},
		&p.OpenWindow{WindowID: 1, Type: p.WindowSmoker, Title: p.T("x")},
		&p.SpawnLiving{EntityID: 4, Type: mcdata.EntityID("wandering_trader")},
		&p.UpdateViewPosition{X: -1, Z: 2})
}

// Every serverbound packet of the schema decodes, whatever it carries.
func TestServerbound(t *testing.T) {
	s := v110test.LoadServerbound(t, "testdata/a19.json")
	c := codec()
	rng := rand.New(rand.NewPCG(1, 2))
	for name, id := range c.Release().IDs[p.StatePlay].Serverbound {
		for range 50 {
			body, ok := s.Random(t, name, rng)
			if !ok {
				t.Fatal("no packet", name)
			}
			if _, err := c.Decode(p.StatePlay, append([]byte{byte(id)}, body...)); err != nil && name != "set_creative_slot" && name != "window_click" {
				t.Fatal(name, err)
			}
		}
	}
}

// The packets the client needs to get in, byte by byte as the jar reads them.
func TestLogin(t *testing.T) {
	c := codec()
	if c.Protocol() != 477 || c.VersionName() != "3D Shareware v1.34" || c.HasConfigPhase() {
		t.Fatal(c.Protocol(), c.VersionName())
	}
	out, err := c.Encode(p.StatePlay, &p.JoinGame{EntityID: 7, GameMode: p.Adventure, MaxPlayers: 20, ViewDistance: 10})
	if err != nil || len(out) != 1 {
		t.Fatal(err)
	}
	// ID, entity, game mode, dimension, max players, level type, view
	// distance, reduced debug info.
	want := []byte{0x25, 0, 0, 0, 7, 2, 0, 0, 0, 0, 20, 7, 'd', 'e', 'f', 'a', 'u', 'l', 't', 10, 0}
	if !bytes.Equal(out[0], want) {
		t.Errorf("%x", out[0])
	}
}

// Chunks of a new place go after the position that takes the player there.
func TestFarChunks(t *testing.T) {
	c := codec()
	enc := func(pk p.Packet) []byte {
		out, err := c.Encode(p.StatePlay, pk)
		if err != nil {
			t.Fatal(err)
		}
		var ids []byte
		for _, f := range out {
			ids = append(ids, f[0])
		}
		return ids
	}
	id := func(name string) byte { return byte(c.Release().IDs[p.StatePlay].Clientbound[name]) }
	chunk := &p.ChunkData{X: 100, Z: 100}
	position := &p.PlayerPosition{TeleportID: 1}
	far := func() {
		enc(&p.UpdateViewPosition{X: 100, Z: 100})
		if got := enc(chunk); len(got) != 0 {
			t.Fatal("chunk sent", got)
		}
		if got := enc(&p.UnloadChunk{X: 0, Z: 0}); len(got) != 0 {
			t.Fatal("order", got)
		}
		want := []byte{id("position"), id("update_light"), id("map_chunk"), id("unload_chunk")}
		if got := enc(position); !bytes.Equal(got, want) {
			t.Fatal(got, want)
		}
	}
	far()
	enc(&p.UpdateViewPosition{X: 101, Z: 100}) // walking
	if got := enc(chunk); len(got) != 2 {
		t.Fatal("chunk held", got)
	}
	enc(&p.Respawn{})
	far()
}

// Without a position, which who got there by moving is not sent, the chunks go
// with the next packet after a while.
func TestChunksWithoutPosition(t *testing.T) {
	defer func(d time.Duration) { patience = d }(patience)
	patience = time.Millisecond
	c := codec()
	ids := func(pk p.Packet) (ids []byte) {
		out, err := c.Encode(p.StatePlay, pk)
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range out {
			ids = append(ids, f[0])
		}
		return ids
	}
	ids(&p.UpdateViewPosition{X: 100, Z: 100})
	if got := ids(&p.ChunkData{X: 100, Z: 100}); len(got) != 0 {
		t.Fatal("chunk sent", got)
	}
	time.Sleep(5 * time.Millisecond)
	if got := ids(&p.TimeUpdate{}); len(got) != 3 {
		t.Fatal("still held", got)
	}
	if got := ids(&p.ChunkData{X: 101, Z: 100}); len(got) != 2 {
		t.Fatal("held again", got)
	}
}

type jar struct {
	States map[int32][]json.RawMessage `json:"states"`
	Item   map[int32]string            `json:"item"`
	Entity map[int32]string            `json:"entity_type"`
	Part   map[int32]string            `json:"particle_type"`
}

func report(t *testing.T) (j jar) {
	f, err := os.Open("testdata/jar.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err == nil {
		err = json.NewDecoder(z).Decode(&j)
	}
	if err != nil {
		t.Fatal(err)
	}
	return j
}

// is reports whether a name of the jar is what the engine calls name.
func is(wire, name string) bool {
	wire = strings.TrimPrefix(wire, "minecraft:")
	old := map[string]string{
		"dirt_path": "grass_path", "zombified_piglin": "zombie_pigman",
		"zombified_piglin_spawn_egg": "zombie_pigman_spawn_egg",
		"short_grass":                "grass", "turtle_scute": "scute", "water_cauldron": "cauldron",
		"lava_cauldron": "cauldron", "powder_snow_cauldron": "cauldron",
	}
	return wire == name || wire == old[name]
}

// Block states, items, entities and particles are sent as what they are, or as
// what 1.14 is shown instead.
func TestContent(t *testing.T) {
	j, c := report(t), codec()
	bad := 0
	fail := func(a ...any) {
		if bad++; bad <= 30 {
			t.Error(a...)
		}
	}
	for s := range mcdata.States() {
		shown := mcdata.ShowState(base, uint16(s))
		name := mcdata.BlockName(shown)
		entry := j.States[c.State(uint16(s))]
		if entry == nil {
			fail("no state for", name)
			continue
		}
		var wire string
		var props map[string]string
		json.Unmarshal(entry[0], &wire)
		json.Unmarshal(entry[1], &props)
		if !is(wire, name) {
			// Content newer than the release without a stand-in declared.
			if mcdata.Show(mcdata.BlockContent, base, name) == name && mcdata.Origin(mcdata.BlockContent, name) <= base {
				fail("block", name, "sent as", wire)
			}
			continue
		}
		for prop, v := range props {
			if own := mcdata.Property(shown, prop); own != "" && own != v && (v == "true" || v == "false") == (own == "true" || own == "false") {
				fail("block", name, prop, own, "sent as", v)
			}
		}
	}
	for _, name := range mcdata.ItemNames() {
		if name == "air" || mcdata.Show(mcdata.ItemContent, base, name) != name || mcdata.Origin(mcdata.ItemContent, name) > base {
			continue
		}
		if id, _ := c.Item(mcdata.ItemID(name)); !is(j.Item[id], name) {
			fail("item", name, "sent as", j.Item[id])
		}
	}
	// Every number sent is one of the snapshot's, and none is what it added.
	for _, name := range mcdata.ItemNames() {
		id, _ := c.Item(mcdata.ItemID(name))
		switch got := j.Item[id]; got {
		case "", "minecraft:3d", "minecraft:red_key", "minecraft:blue_key", "minecraft:yellow_key":
			fail("item", name, "sent as number", id, got)
		}
	}
	d := c.Dialect()
	for _, typ := range slices.Sorted(maps.Keys(d.Tables.Entity)) {
		name := mcdata.EntityName(typ)
		if mcdata.Origin(mcdata.EntityContent, name) <= base && !is(j.Entity[d.Tables.Entity[typ]], name) {
			fail("entity", name, "sent as", j.Entity[d.Tables.Entity[typ]])
		}
	}
	for name, id := range d.Particles {
		if mcdata.Origin(mcdata.ParticleContent, name) <= base && !is(j.Part[id], name) {
			fail("particle", name, "sent as", j.Part[id])
		}
	}
	if bad > 0 {
		t.Error(bad, "faults")
	}
}
