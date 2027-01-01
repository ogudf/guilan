package a26

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"math/rand/v2"
	"os"
	"slices"
	"testing"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
	"github.com/ogudf/guilan/protocol/v110/v110test"
)

// The schema is that of 26.1 with the follow component added.
var releases = map[int32]string{snapshot: "protocol26w14a"}

func codec(t *testing.T) *v110.Codec {
	t.Helper()
	c, ok := p.NewCodec(snapshot)
	if !ok {
		t.Fatal("not registered")
	}
	return c.(*v110.Codec)
}

func TestSchema(t *testing.T) {
	sword := p.Stack(mcdata.ItemID("diamond_sword"), 1)
	extra := []p.Packet{&p.UpdateTags{}, &p.StopSound{}, &p.DigAck{}, &p.SetSlot{Item: sword},
		&p.EntityMetadata{EntityID: 1, Kind: p.KindThrown, Meta: p.Metadata{Item: sword}}}
	v110test.Schema(t, releases, extra...)
}

func TestServerboundSchema(t *testing.T) {
	s := v110test.LoadServerbound(t, "testdata/protocol26w14a.json")
	c := codec(t)
	for name, id := range c.Release().IDs[p.StatePlay].Serverbound {
		read := c.Dialect().Decoder(p.StatePlay, name)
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
				t.Errorf("%s (%#x) is not in the schema", name, id)
				break
			}
			r := &p.Reader{B: body}
			read(c, r)
			if r.Err != nil && name != "entity_action" {
				t.Errorf("%s: %x: %v", name, body, r.Err)
				break
			}
		}
	}
}

// Everything sent has, in the jar's reports, the name it was meant to have.
func TestNames(t *testing.T) {
	b, err := os.ReadFile("testdata/reports.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	z, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	var rep struct {
		Registries map[string][]string
		States     []string
	}
	if err := json.NewDecoder(z).Decode(&rep); err != nil {
		t.Fatal(err)
	}
	c := codec(t)
	renames := map[string]string{"grass": "short_grass", "chain": "iron_chain", "scute": "turtle_scute",
		"potion": "splash_potion", "boat": "oak_boat", "chest_boat": "oak_chest_boat"}
	check := func(registry []string, wire int32, kind mcdata.Kind, name string) {
		t.Helper()
		want := name
		if !slices.Contains(registry, want) {
			want = renames[name]
		}
		if want == "" || !slices.Contains(registry, want) {
			want = mcdata.Show(kind, base, name)
			if !slices.Contains(registry, want) {
				want = renames[want]
			}
		}
		if int(wire) >= len(registry) || registry[wire] != want {
			t.Errorf("%s: sent %d, want %s", name, wire, want)
		}
	}
	blocks := slices.Compact(slices.Clone(rep.States))
	for s := range mcdata.States() {
		name, wire := mcdata.BlockName(uint16(s)), c.State(uint16(s))
		sent := rep.States[wire]
		if sent != name && sent != renames[name] && (slices.Contains(blocks, name) || sent != mcdata.Show(mcdata.BlockContent, base, name)) {
			t.Errorf("state %s sent as %s", name, sent)
		}
	}
	items := rep.Registries["item"]
	for _, name := range mcdata.ItemNames() {
		if wire, _ := c.Item(mcdata.ItemID(name)); wire != 0 {
			check(items, wire, mcdata.ItemContent, name)
		}
	}
	entities := rep.Registries["entity_type"]
	for _, name := range mcdata.EntityNames() {
		wire, ok := c.EntityType(mcdata.EntityID(name))
		switch {
		case !ok:
		case name == "item":
			if entities[wire] != "hovering_item" {
				t.Error("dropped item sent as", entities[wire])
			}
		default:
			check(entities, wire, mcdata.EntityContent, name)
		}
	}
	for name, wire := range c.Dialect().Particles {
		if rep.Registries["particle_type"][wire] != name {
			t.Error("particle", name, wire)
		}
	}
	for registry, names := range load().Names {
		if !slices.Equal(names, rep.Registries[registry]) {
			t.Error("registry", registry)
		}
	}
}

func TestLogin(t *testing.T) {
	c := codec(t)
	if c.Protocol() != base {
		t.Error(c.Protocol())
	}
	if _, err := c.Encode(p.StateLogin, &p.LoginSuccess{Name: "a"}); err != nil {
		t.Fatal(err)
	}
	out, err := c.Encode(p.StateConfig, &p.ConfigStart{})
	if err != nil || len(out) != len(load().T.Registries)+3 {
		t.Fatal(len(out), err)
	}
	if !slices.ContainsFunc(out, func(b []byte) bool { return bytes.Contains(b, []byte("\x04core\x0626w14a")) }) {
		t.Error("known pack")
	}
}

func TestDroppedItems(t *testing.T) {
	c := codec(t)
	count := func(pk p.Packet) int {
		t.Helper()
		out, err := c.Encode(p.StatePlay, pk)
		if err != nil {
			t.Fatal(err)
		}
		return len(out)
	}
	stack := p.Stack(mcdata.ItemID("stone"), 10)
	count(&p.EntityMetadata{EntityID: 7, Kind: p.KindItem, Meta: p.Metadata{Item: stack}})
	if count(&p.CollectItem{Collected: 7, Count: 4}) != 0 {
		t.Error("partial pickup removes the entity")
	}
	if count(&p.CollectItem{Collected: 7, Count: 10}) != 1 {
		t.Error("full pickup")
	}
	count(&p.DestroyEntities{IDs: []int32{7}})
	if count(&p.CollectItem{Collected: 7, Count: 4}) != 1 {
		t.Error("count kept")
	}
}

func TestDig(t *testing.T) {
	c := codec(t)
	for action := range int32(10) {
		var w p.Writer
		w.VarInt(c.Release().IDs[p.StatePlay].Serverbound["block_dig"])
		w.VarInt(action)
		w.Position(p.BlockPos{X: 1})
		w.Byte(1)
		w.VarInt(3)
		got, err := c.Decode(p.StatePlay, w.B)
		if err != nil || (got == nil) != (action >= commandPos) {
			t.Error(action, got, err)
		}
	}
}
