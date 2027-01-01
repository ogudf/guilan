package a20

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"encoding/json"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
	"github.com/ogudf/guilan/protocol/v110/v110test"
)

func codec(n int32) *v110.Codec {
	c, ok := p.NewCodec(n)
	if !ok {
		panic(n)
	}
	return c.(*v110.Codec)
}

// names are the names by wire number of the jar reports.
var names = func() (n Names) {
	f, err := os.Open("testdata/names.json.gz")
	if err != nil {
		panic(err)
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err == nil {
		err = json.NewDecoder(z).Decode(&n)
	}
	if err != nil {
		panic(err)
	}
	return n
}()

type Names struct {
	States, Blocks, Items, Entities, Particles []string
}

// spelled is the name the snapshot has for a guilan name it has, "" if not.
func spelled(name string, all []string) string {
	if r, ok := map[string]string{"soul_torch": "soul_fire_torch", "soul_wall_torch": "soul_fire_wall_torch",
		"soul_lantern": "soul_fire_lantern", "short_grass": "grass", "dirt_path": "grass_path",
		"turtle_scute": "scute"}[name]; ok {
		name = r
	}
	for _, n := range all {
		if n == name {
			return n
		}
	}
	return ""
}

func TestSchema(t *testing.T) {
	v110test.Schema(t, map[int32]string{709: "20w14infinite"}, &p.UpdateTags{}, &p.DeclareCommands{Commands: []string{"kit"}},
		&p.StopSound{Name: "entity.zombie_pigman.hurt"}, &p.UpdateViewPosition{},
		&p.UpdateViewDistance{Distance: 8}, &p.Sound{Name: "music.nether"}, &p.DigAck{Success: true},
		&p.GameState{Reason: p.GameImmediateSpawn, Value: 1},
		&p.EntityEquipment{EntityID: 1, Items: []p.EquipmentItem{{Slot: p.EquipMainHand,
			Item: p.Stack(mcdata.ItemID("netherite_sword"), 1)}, {Slot: p.EquipHead}}},
		&p.OpenWindow{WindowID: 1, Type: p.WindowSmoker}, advancements, trades)
}

// Both take the layout of 1.15 although the engine sees 1.16.1.
var advancements = &p.Advancements{Reset: true,
	Added: []p.Advancement{
		{ID: "a:root", Display: p.AdvancementDisplay{Title: p.T("t"), Description: p.T("d"),
			Icon: p.Stack(mcdata.ItemID("netherite_ingot"), 1), Background: "minecraft:gui/advancements/backgrounds/stone", Toast: true},
			Requirements: [][]string{{"x"}}},
		{ID: "a:kid", Parent: "a:root", Display: p.AdvancementDisplay{Title: p.T("t"), Description: p.T("d"),
			Icon: p.Stack(mcdata.ItemID("chain"), 1), X: 1}, Requirements: [][]string{{"x", "y"}}},
	},
	Progress: []p.CriteriaProgress{{ID: "a:root", Criteria: []p.CriterionDone{{Name: "x", At: 5}, {Name: "y"}}}},
}

var trades = &p.TradeList{WindowID: 1, Level: 2, XP: 10, ShowProgress: true, CanRestock: true, Trades: []p.TradeOffer{
	{Buy: p.Stack(mcdata.ItemID("emerald"), 1), Sell: p.Stack(mcdata.ItemID("chain"), 1), MaxUses: 3, XP: 1},
	{Buy: p.Stack(mcdata.ItemID("emerald"), 1), Buy2: p.Stack(mcdata.ItemID("stick"), 1),
		Sell: p.Stack(mcdata.ItemID("bread"), 1), Disabled: true},
}}

func TestRelease(t *testing.T) {
	c := codec(709)
	if c.Protocol() != 736 || c.VersionName() != "20w14infinite" {
		t.Fatal(c.Protocol(), c.VersionName())
	}
	// Registration order of ConnectionProtocol in the jar.
	play := c.Release().IDs[p.StatePlay].Clientbound
	for name, id := range map[string]int32{"spawn_entity": 0, "spawn_entity_weather": 2, "login": 0x26,
		"respawn": 0x3b, "spawn_position": 0x43, "scoreboard_display_objective": 0x44,
		"entity_equipment": 0x48, "scoreboard_score": 0x4e, "update_time": 0x4f} {
		if play[name] != id {
			t.Errorf("%s: %#x", name, play[name])
		}
	}
	if len(play) != len(codec(578).Release().IDs[p.StatePlay].Clientbound) {
		t.Error(len(play))
	}
}

// Every block, item and entity reaches the client by its own name, or as
// something when the snapshot lacks it.
func TestContent(t *testing.T) {
	c := codec(709)
	for i := range mcdata.States() {
		s := uint16(i)
		wire := int(c.State(s))
		if wire >= len(names.States) {
			t.Fatal("state", wire)
		}
		got, _, _ := strings.Cut(names.States[wire], "[")
		if want := spelled(mcdata.BlockName(s), names.Blocks); want != "" && got != want {
			t.Error("block", want, got)
		}
		if got == "air" && len(mcdata.Collision(s)) > 0 {
			t.Error("solid block is air", mcdata.BlockName(s))
		}
		for _, k := range []string{"facing", "half", "axis", "north", "waterlogged"} {
			v := mcdata.Property(s, k)
			if v != "" && got == mcdata.BlockName(s) && strings.Contains(names.States[wire], k+"=") && !strings.Contains(names.States[wire], k+"="+v) {
				t.Error("property", mcdata.BlockName(s), k, v, names.States[wire])
			}
		}
		if t.Failed() {
			return
		}
	}
	for id := int32(1); mcdata.ItemName(id) != ""; id++ {
		name := mcdata.ItemName(id)
		wire, _ := c.Item(id)
		if int(wire) >= len(names.Items) || wire == 0 && name != "air" {
			t.Error("item", name, wire)
		} else if want := spelled(name, names.Items); want != "" && names.Items[wire] != want {
			t.Error("item", want, names.Items[wire])
		}
	}
	for _, name := range mcdata.EntityNames() {
		wire, ok := c.EntityType(mcdata.EntityID(name))
		want := spelled(name, names.Entities)
		if want != "" && (!ok || names.Entities[wire] != want) {
			t.Error("entity", name, wire, ok)
		}
		if ok && int(wire) >= len(names.Entities) {
			t.Error("entity", name, wire)
		}
	}
	for _, name := range names.Particles {
		if spelled(name, names.Particles) == "" || mcdata.Show(mcdata.ParticleContent, 736, name) != name {
			continue // the joke's own
		}
		out, err := c.Encode(p.StatePlay, &p.Particles{Name: name, Item: p.Stack(mcdata.ItemID("stone"), 1), Count: 1})
		if err != nil || len(out) != 1 {
			continue
		}
		if wire := binary.BigEndian.Uint32(out[0][1:]); wire > math.MaxInt32 || names.Particles[wire] != name {
			t.Error("particle", name, wire)
		}
	}
	for name, want := range map[string]string{"netherite_block": "netherite_block", "soul_lantern": "soul_fire_lantern",
		"crimson_stairs": "crimson_stairs", "chain": "iron_bars"} {
		if got, _, _ := strings.Cut(names.States[c.State(mcdata.State(name))], "["); got != want {
			t.Error(name, got)
		}
	}
}

// Login Success has the UUID as 16 bytes, and Join Game is that of 1.15: a
// numeric dimension, no codec.
func TestLogin(t *testing.T) {
	c := codec(709)
	out, err := c.Encode(p.StateLogin, &p.LoginSuccess{UUID: p.UUID{1, 2}, Name: "a"})
	want := append([]byte{2, 1, 2}, make([]byte, 14)...)
	if err != nil || len(out) != 1 || !bytes.Equal(out[0], append(want, 1, 'a')) {
		t.Fatal(out, err)
	}
	out, err = c.Encode(p.StatePlay, &p.JoinGame{EntityID: 7, MaxPlayers: 20, ViewDistance: 8, World: "w"})
	if err != nil || len(out) != 1 {
		t.Fatal(err)
	}
	r := &p.Reader{B: out[0]}
	if id, eid, mode, dim, seed, max := r.VarInt(), r.I32(), r.Byte(), r.I32(), r.I64(), r.Byte(); id != 0x26 ||
		eid != 7 || mode != 0 || dim != 0 || seed != 0 || max != 20 {
		t.Error(id, eid, mode, dim, seed, max)
	}
	if level, view := r.String(16), r.VarInt(); level != "default" || view != 8 || r.Bool() || !r.Bool() || len(r.B) != 0 {
		t.Error(level, view, r.B)
	}
}
