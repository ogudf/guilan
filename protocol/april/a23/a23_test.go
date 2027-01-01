package a23

import (
	"bytes"
	"compress/gzip"
	"encoding/gob"
	"encoding/hex"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
	"github.com/ogudf/guilan/protocol/v110/v110test"
)

func codec() *v110.Codec {
	c, _ := p.NewCodec(number)
	return c.(*v110.Codec)
}

// names are those of the reports of the jar, by ID.
func names(t *testing.T) (n struct {
	States                                   []string
	Items, Entities, Particles, Blocks, Menu []string
}) {
	f, err := os.Open("testdata/names.gob.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err == nil {
		err = gob.NewDecoder(z).Decode(&n)
	}
	if err != nil {
		t.Fatal(err)
	}
	return n
}

var extra = []p.Packet{&p.UpdateTags{}, &p.StopSound{}, &p.DigAck{},
	&p.BlockChange{State: mcdata.State("red_bed")}, &p.Sound{Name: "item.brush.brushing"},
	&p.PlayerInfo{Action: p.InfoRemove, Entries: []p.PlayerInfoEntry{{}}},
	&p.EntityHurt{EntityID: 1, SourceID: 2}, &p.OpenWindow{WindowID: 1, Type: 22},
	&p.EntityMetadata{EntityID: 1, Kind: p.KindTextDisplay}}

func TestSchema(t *testing.T) {
	v110test.Schema(t, map[int32]string{number: name}, extra...)
}

func TestRelease(t *testing.T) {
	c := codec()
	if c.Protocol() != base || c.VersionName() != name || c.HasConfigPhase() {
		t.Fatal(c.Protocol(), c.VersionName())
	}
	if !slices.Contains(p.Snapshots(), number) || slices.Contains(p.Versions(), number) {
		t.Fatal("not registered as a snapshot")
	}
}

// Everything is what the jar calls by the same name, whenever it has it.
func TestContent(t *testing.T) {
	c, n := codec(), names(t)
	d := c.Dialect()
	has := map[string]bool{}
	for _, s := range n.States {
		has[s[:strings.Index(s, "[")]] = true
	}
	odd := map[string]bool{}
	for s := range mcdata.States() {
		wire := c.State(uint16(s))
		if int(wire) >= len(n.States) || wire < 0 {
			t.Fatal("state", s, wire)
		}
		name, got := mcdata.BlockName(uint16(s)), n.States[wire]
		if !has[name] || mcdata.ShowState(base, uint16(s)) != uint16(s) {
			continue
		}
		block, props, _ := strings.Cut(got, "[")
		if block != name && name != "torchflower_crop" {
			t.Fatal("state of", name, "is", got)
		}
		for _, kv := range strings.Split(strings.TrimSuffix(props, "]"), ",") {
			k, v, _ := strings.Cut(kv, "=")
			if want := mcdata.Property(uint16(s), k); want != "" && want != v && mcdata.HasValue(uint16(s), k, v) {
				odd[name+" "+k+"="+want+" as "+v] = true
			}
		}
	}
	for s := range odd {
		t.Log("property:", s)
	}
	// What 1.20 brought is shown as 1.19.4 has it, though the jar has it too.
	gravel, _ := c.Item(mcdata.ItemID("suspicious_gravel"))
	if n.States[c.State(mcdata.State("suspicious_gravel"))][:6] != "gravel" || n.Items[gravel] != "gravel" {
		t.Error("suspicious gravel")
	}
	for _, name := range []string{"cherry_planks", "torchflower", "decorated_pot"} {
		w, _ := c.Item(mcdata.ItemID(name))
		if !strings.HasPrefix(n.States[c.State(mcdata.State(name))], name+"[") || n.Items[w] != name {
			t.Error(name)
		}
	}
	// standIn reports content that 1.19.4 does not have.
	standIn := func(kind mcdata.Kind, name string) bool { return mcdata.Show(kind, base, name) != name }
	check := func(kind string, id int32, want string, list []string, wire int32, ok bool) {
		if !ok {
			return
		}
		if wire < 0 || int(wire) >= len(list) {
			t.Fatal(kind, want, wire)
		}
		if slices.Contains(list, want) && list[wire] != want {
			t.Error(kind, want, "is", list[wire])
		}
	}
	for i := range int32(mcdata.ExtBase + 1024) {
		if want := mcdata.ItemName(i); want != "" && !standIn(mcdata.ItemContent, want) {
			w, _ := c.Item(i)
			check("item", i, want, n.Items, w, true)
		}
		if want := mcdata.EntityName(i); want != "" && !standIn(mcdata.EntityContent, want) {
			w, ok := c.EntityType(i)
			check("entity", i, want, n.Entities, w, ok)
		}
	}
	for _, want := range mcdata.ParticleNames() {
		if id, ok := d.Particles[want]; ok && slices.Contains(n.Particles, want) && n.Particles[id] != want {
			t.Error("particle", want, n.Particles[id])
		}
	}
	for want, id := range d.Particles {
		if id < 0 || int(id) >= len(n.Particles) {
			t.Error("particle", want, id)
		}
	}
	// Menus: the snapshot has one smithing table, so nothing moves.
	for _, kind := range []int32{0, 20, 21, 22} {
		out, _ := c.Encode(p.StatePlay, &p.OpenWindow{WindowID: 1, Type: kind, Title: p.T("x")})
		if out[0][2] != byte(kind) || int(kind) >= len(n.Menu) {
			t.Error("menu", kind, out[0][2])
		}
	}
	if n.Menu[20] != "smithing" {
		t.Error(n.Menu)
	}
}

// The two fields of every living entity move what follows them.
func TestMetadata(t *testing.T) {
	m := codec().Dialect().Meta
	if m.Health != 9 || m.SkinParts != 19 || m.MainHand != 20 || m.Absorption != 17 || m.StandFlags != 17 || m.Item != 8 {
		t.Fatalf("%+v", m)
	}
}

// Vote Cast and Crash Vehicle are ignored, and so is the rest the parent drops.
func TestServerbound(t *testing.T) {
	c := codec()
	for _, raw := range [][]byte{{0x33, 1, 2, 3}, {0x34}} {
		if pk, err := c.Decode(p.StatePlay, raw); pk != nil || err != nil {
			t.Fatal(pk, err)
		}
	}
	stack := p.Stack(mcdata.ItemID("diamond_sword"), 1)
	stack.Damage = 3
	w := &p.Writer{}
	c.Dialect().WriteSlot(c, w, stack)
	r := &p.Reader{B: append(w.B, 0xab)}
	got := c.Dialect().ReadSlot(c, r)
	if got.ID != stack.ID || got.Damage != 3 || r.Err != nil || !bytes.Equal(r.B, []byte{0xab}) {
		t.Fatal(got, r.Err, r.B)
	}
	id := c.Release().IDs[p.StatePlay].Serverbound["set_creative_slot"]
	creative := &p.Writer{}
	creative.VarInt(id)
	creative.I16(36)
	creative.Bytes(w.B)
	if pk, err := c.Decode(p.StatePlay, creative.B); err != nil || pk == nil {
		t.Fatal(pk, err)
	}
}

// TestDump writes the packets to A23_DUMP, one "state hex type" per line, for
// a harness to decode with the classes of the jar.
func TestDump(t *testing.T) {
	path := os.Getenv("A23_DUMP")
	if path == "" {
		t.Skip("A23_DUMP not set")
	}
	c := codec()
	var b strings.Builder
	add := func(state p.State, label string, pk p.Packet) {
		out, err := c.Encode(state, pk)
		if err != nil {
			t.Fatal(err)
		}
		for _, raw := range out {
			fmt.Fprintf(&b, "%s %s %T\n", label, hex.EncodeToString(raw), pk)
		}
	}
	name := p.C("red", "nome")
	sword := p.Stack(mcdata.ItemID("diamond_sword"), 1)
	sword.Name, sword.Lore, sword.Damage = &name, []p.Text{name}, 3
	sword.Enchants = []p.Enchant{{ID: "sharpness", Level: 2}}
	horn := p.Stack(mcdata.ItemID("goat_horn"), 1)
	horn.Instrument = "ponder_goat_horn"
	pos := p.BlockPos{X: -3, Y: 70, Z: 8}
	loc := p.Location{Vec3: p.Vec3{X: -3.5, Y: 70, Z: 8}, Yaw: 90, Pitch: 10}
	meta := p.Metadata{Flags: 2, CustomName: &name, Health: 20, Item: sword, Hooked: 3, Fuse: 10}
	section := &p.ChunkSection{NonAir: 4096}
	for i := range section.Blocks {
		section.Blocks[i] = uint16(i % 2000)
	}
	section.Blocks[0] = mcdata.State("purple_bed")
	section.Blocks[1] = mcdata.State("player_head")
	section.Blocks[2] = mcdata.State("oak_sign")
	list := []p.Packet{
		&p.JoinGame{EntityID: 1, World: "minecraft:overworld", Worlds: []string{"minecraft:overworld"}, MaxPlayers: 20, ViewDistance: 8},
		&p.Respawn{World: "minecraft:overworld"}, &p.ChunkData{X: 1, Z: -1, Sections: [16]*p.ChunkSection{section}},
		&p.BlockChange{Pos: pos, State: mcdata.State("player_head")}, &p.DigAck{Pos: pos, State: mcdata.State("red_bed")},
		&p.MultiBlockChange{Changes: []p.BlockChange{{Pos: pos, State: 1}}},
		&p.SetSlot{Slot: 36, Item: sword}, &p.WindowItems{WindowID: 1, Items: []p.ItemStack{sword, {}, horn}},
		&p.OpenWindow{WindowID: 1, Type: 20, Title: name}, &p.OpenWindow{WindowID: 1, Type: p.WindowMerchant, Title: name},
		&p.TradeList{WindowID: 1, Level: 2, Trades: []p.TradeOffer{{Buy: p.Stack(mcdata.ItemID("emerald"), 1), Sell: sword, MaxUses: 3}}},
		&p.EntityEquipment{EntityID: 9, Items: []p.EquipmentItem{{Slot: p.EquipHead, Item: sword}}},
		&p.UpdateHealth{Health: 20, Food: 20, Saturation: 5}, &p.EntityVelocity{EntityID: 9, Velocity: p.Vec3{Y: 1}},
		&p.PlayerPosition{Loc: loc, TeleportID: 1}, &p.SpawnPlayer{EntityID: 9, UUID: p.UUID{1}, Loc: loc},
		&p.SpawnLiving{EntityID: 9, Type: mcdata.EntityID("zombie"), Loc: loc},
		&p.SpawnEntity{EntityID: 9, Type: mcdata.EntityID("falling_block"), Loc: loc, Data: int32(mcdata.State("sand"))},
		&p.Particles{Name: "flame", Count: 3}, &p.Particles{Name: "dust", Count: 3}, &p.Particles{Name: "item", Item: sword, Count: 1},
		&p.Particles{Name: "block", Block: 1, Count: 1}, &p.Sound{Name: "entity.arrow.hit_player", Volume: 1, Pitch: 1},
		&p.PlayerInfo{Action: p.InfoAdd, Entries: []p.PlayerInfoEntry{{UUID: p.UUID{1}, Name: "a", DisplayName: &name}}},
		&p.EntityEffect{EntityID: 9, Effect: 1, Ticks: 100}, &p.EntityAttributes{EntityID: 9, Attributes: []p.Attribute{{Key: "generic.attack_speed", Value: 4}}},
		&p.Explosion{Pos: loc.Vec3, Radius: 2, Blocks: [][3]int8{{1, 2, 3}}},
		&p.DeclareCommands{Commands: []string{"spawn"}},
		&p.PlayerChat{Sender: p.UUID{1}, Name: name, Message: "oi"}, &p.Chat{Message: name},
		&p.Advancements{Reset: true, Added: []p.Advancement{{ID: "guilan:a", Requirements: [][]string{{"x"}},
			Display: p.AdvancementDisplay{Title: name, Description: name, Icon: sword, Background: "block/stone", Toast: true}}},
			Progress: []p.CriteriaProgress{{ID: "guilan:a", Criteria: []p.CriterionDone{{Name: "x", At: 5}}}}},
	}
	for kind := p.KindOther; kind <= p.KindTextDisplay; kind++ {
		list = append(list, &p.EntityMetadata{EntityID: 9, Kind: kind, Meta: meta})
	}
	for _, pk := range append(list, extra...) {
		add(p.StatePlay, "play", pk)
	}
	add(p.StateLogin, "login", &p.LoginSuccess{Name: "a"})
	add(p.StateLogin, "login", &p.SetCompression{Threshold: 256})
	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}
