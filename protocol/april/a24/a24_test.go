package a24

import (
	"compress/gzip"
	"encoding/json"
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

func codec(t *testing.T) *v110.Codec {
	c, ok := p.NewCodec(number)
	if !ok {
		t.Fatal("not registered")
	}
	return c.(*v110.Codec)
}

var releases = map[int32]string{number: "24w14potato"}

func stack(n string) p.ItemStack { return p.Stack(mcdata.ItemID(n), 1) }

func TestSchema(t *testing.T) {
	sword := stack("diamond_sword")
	name := p.C("red", "nome")
	sword.Name, sword.Lore, sword.Damage, sword.Unbreakable = &name, []p.Text{name}, 3, true
	sword.Enchants = []p.Enchant{{ID: "sharpness", Level: 2}}
	extra := []p.Packet{&p.UpdateTags{}, &p.StopSound{}, &p.DigAck{}, &p.Transfer{Host: "h", Port: 1},
		&p.BlockChange{State: mcdata.State("vault")},
		&p.Sound{Name: "block.cobweb.break"}, &p.EntityHurt{EntityID: 1, SourceID: 2},
		&p.PlayerInfo{Action: p.InfoRemove, Entries: []p.PlayerInfoEntry{{}}},
		&p.EntityMetadata{EntityID: 1, Kind: p.KindTextDisplay},
		&p.EntityMetadata{EntityID: 1, Kind: p.KindThrown, Meta: p.Metadata{Item: sword}},
		&p.SetSlot{Item: sword}}
	for _, n := range []string{"barrier", "light", "block", "item", "dust", "dust_color_transition",
		"sculk_charge", "shriek", "dust_pillar", "infested"} {
		extra = append(extra, &p.Particles{Name: n, Count: 1, Block: 1, Item: sword})
	}
	v110test.Schema(t, releases, extra...)
}

func TestServerboundSchema(t *testing.T) {
	s := v110test.LoadServerbound(t, "testdata/24w14potato.json")
	c := codec(t)
	for name, id := range c.Release().IDs[p.StatePlay].Serverbound {
		read := c.Dialect().Decoder(p.StatePlay, name)
		if read == nil || name == "window_click" || name == "set_creative_slot" {
			continue
		}
		kind := name
		if name == "settings" {
			kind = "common_settings"
		}
		// The chat command of the snapshot is the signed one.
		if name == "chat_command" {
			continue
		}
		rng := rand.New(rand.NewPCG(1, uint64(id)))
		for range 200 {
			body, ok := s.Random(t, kind, rng)
			if !ok {
				t.Errorf("%s is not in the schema", name)
				break
			}
			r := &p.Reader{B: body}
			read(c, r)
			if r.Err != nil || len(r.B) != 0 {
				t.Errorf("%s: %x: err=%v, %d left", name, body, r.Err, len(r.B))
				break
			}
		}
	}
}

// decode reads a serverbound packet of a name.
func decode(t *testing.T, state p.State, name string, body func(w *p.Writer)) p.Packet {
	t.Helper()
	c := codec(t)
	id, ok := c.Release().IDs[state].Serverbound[name]
	if !ok {
		t.Fatal("no serverbound", name)
	}
	w := &p.Writer{}
	w.VarInt(id)
	body(w)
	got, err := c.Decode(state, w.B)
	if err != nil {
		t.Fatal(name, err)
	}
	return got
}

func TestLoginAndConfiguration(t *testing.T) {
	c := codec(t)
	if c.Protocol() != 766 || c.VersionName() != name || !c.HasConfigPhase() {
		t.Fatal(c.Protocol(), c.VersionName())
	}
	out, err := c.Encode(p.StateLogin, &p.LoginSuccess{UUID: p.UUID{1}, Name: "a"})
	// ID, UUID, name and no properties.
	if err != nil || len(out[0]) != 1+16+2+1 {
		t.Fatalf("%x %v", out, err)
	}
	out, err = c.Encode(p.StateConfig, &p.ConfigStart{})
	if err != nil || len(out) != len(load().Registries)+2 {
		t.Fatal(len(out), err)
	}
	// Unused packets of the client are ignored.
	for _, n := range []string{"cookie_response", "select_known_packs"} {
		if id, ok := c.Release().IDs[p.StateConfig].Serverbound[n]; ok {
			if pk, err := c.Decode(p.StateConfig, []byte{byte(id), 0}); pk != nil || err != nil {
				t.Fatal(n, pk, err)
			}
		}
	}
	if m := decode(t, p.StatePlay, "chat_command", func(w *p.Writer) { w.String("a b"); w.I64(1) }); m.(*p.ChatMessage).Message != "/a b" {
		t.Fatal(m)
	}
	decode(t, p.StateConfig, "finish_configuration", func(*p.Writer) {})
}

// Login and Respawn end the world description with no grid.
func TestSpawnInfo(t *testing.T) {
	c := codec(t)
	join, err := c.Encode(p.StatePlay, &p.JoinGame{World: "w"})
	if err != nil {
		t.Fatal(err)
	}
	respawn, err := c.Encode(p.StatePlay, &p.Respawn{World: "w"})
	if err != nil {
		t.Fatal(err)
	}
	if b := join[0]; !slices.Equal(b[len(b)-3:], []byte{0, 0, 0}) {
		t.Fatalf("%x", b)
	}
	if b := respawn[0]; !slices.Equal(b[len(b)-2:], []byte{0, 0}) {
		t.Fatalf("%x", b)
	}
}

// The living entities have a field more before the sleeping position.
func TestMetaLayout(t *testing.T) {
	m := codec(t).Dialect().Meta
	if m.Arrows != 12 || m.Mob != 16 || m.Absorption != 16 || m.SkinParts != 18 || m.MainHand != 19 || m.StandFlags != 16 || m.Item != 8 {
		t.Fatalf("%+v", m)
	}
}

// Every content is sent under the number the jar gives its name.
func TestNames(t *testing.T) {
	f, err := os.Open("testdata/registries.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	var reg struct {
		Blocks                                                    map[string][2]int32
		Items, Entities, Particles, Effects, Menus, BlockEntities map[string]int32 `json:",omitempty"`
		BlockEnt                                                  map[string]int32 `json:"block_entities"`
	}
	if err := json.NewDecoder(z).Decode(&reg); err != nil {
		t.Fatal(err)
	}
	short := func(m map[string]int32) map[int32]string {
		out := map[int32]string{}
		for n, id := range m {
			out[id] = strings.TrimPrefix(n, "minecraft:")
		}
		return out
	}
	has := func(m map[int32]string, n string) bool {
		for _, v := range m {
			if v == n {
				return true
			}
		}
		return false
	}
	tb := load()
	renames := map[string]string{"grass": "short_grass", "scute": "turtle_scute", "bad_luck": "unluck"}
	check := func(kind string, names map[int32]string, want string, wire int32) {
		t.Helper()
		got := names[wire]
		if got == "" {
			t.Errorf("%s %q: %d is not registered", kind, want, wire)
		} else if got != want && got != renames[want] && (has(names, want) || has(names, renames[want])) {
			t.Errorf("%s %q sent as %q", kind, want, got)
		}
	}
	for s, wire := range tb.States {
		want := mcdata.BlockName(uint16(s))
		if !slices.ContainsFunc([]string{want, renames[want]}, func(n string) bool {
			r, ok := reg.Blocks[n]
			return ok && int32(wire) >= r[0] && int32(wire) <= r[1]
		}) {
			if _, ok := reg.Blocks[want]; ok {
				t.Errorf("state %d of %s sent as %d", s, want, wire)
			}
		}
	}
	items, entities := short(reg.Items), short(reg.Entities)
	for id, wire := range tb.Items {
		if n := mcdata.ItemName(id); n != "" {
			check("item", items, n, wire)
		}
	}
	for id, wire := range tb.Entities {
		if n := mcdata.EntityName(id); n != "" {
			check("entity", entities, n, wire)
		}
	}
	effects := short(reg.Effects)
	for id, wire := range tb.Effects {
		check("effect", effects, mcdata.EffectName(int8(id)), wire)
	}
	particles := short(reg.Particles)
	for n, wire := range tb.Particles {
		check("particle", particles, n, wire)
	}
	menus := short(reg.Menus)
	for _, wire := range tb.Menus {
		if menus[wire] == "" {
			t.Error("menu", wire)
		}
	}
	be := short(reg.BlockEnt)
	for n, wire := range tb.BlockEntities {
		check("block entity", be, n, wire)
	}
}

// Damaged and random serverbound packets do not panic.
func TestHostilePackets(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 4))
	c := codec(t)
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

// What the creative inventory sends back is the item sent.
func TestCreativeSlot(t *testing.T) {
	title := p.C("red", "nome")
	for _, n := range []string{"diamond_sword", "potato", "shulker_box", "enchanted_book"} {
		want := stack(n)
		want.Name, want.Lore, want.Damage = &title, []p.Text{title}, 3
		c := codec(t)
		got := decode(t, p.StatePlay, "set_creative_slot", func(w *p.Writer) {
			w.I16(36)
			c.Dialect().WriteSlot(c, w, want)
		}).(*p.CreativeSlot)
		if got.Slot != 36 || got.Item.ID != want.ID || got.Item.Damage != 3 {
			t.Fatal(n, got.Item)
		}
	}
}
