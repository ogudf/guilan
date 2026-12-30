package v316

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	v110 "github.com/ogudf/guilan/protocol/v110"
	"github.com/ogudf/guilan/protocol/v110/v110test"
)

func TestSchema(t *testing.T) { v110test.Schema(t, map[int32]string{315: "1.11", 316: "1.11"}) }

func codec(n int32) *v110.Codec {
	c, _ := p.NewCodec(n)
	return c.(*v110.Codec)
}

func encode(t *testing.T, n int32, pk p.Packet) []byte {
	t.Helper()
	out, err := codec(n).Encode(p.StatePlay, pk)
	if err != nil || len(out) != 1 {
		t.Fatalf("%d: %T: %d packets, %v", n, pk, len(out), err)
	}
	return out[0]
}

// 1.11 has its blocks, 1.10 is shown others.
func TestBlocks(t *testing.T) {
	for name, want := range map[string][2]int32{
		"observer": {218, 23}, "white_shulker_box": {219, 159}, "shulker_box": {229, 159},
		"black_shulker_box": {234, 159},
		// 1.12 is shown as before.
		"white_concrete": {159, 159},
	} {
		s := mcdata.State(name)
		if got := [2]int32{codec(315).State(s) >> 4, codec(210).State(s) >> 4}; got != want {
			t.Errorf("%s: %v", name, got)
		}
	}
}

func TestItems(t *testing.T) {
	for name, want := range map[string][3]int32{ // 316, 315, 210
		"observer":         {218, 218, 23},
		"totem_of_undying": {449, 449, 322},
		"shulker_shell":    {450, 450, 318},
		"iron_nugget":      {452, 371, 371},
	} {
		id := mcdata.ItemID(name)
		var got [3]int32
		for i, n := range []int32{316, 315, 210} {
			got[i], _ = codec(n).Item(id)
		}
		if got != want {
			t.Errorf("%s: %v", name, got)
		}
	}
}

// No block or item gets a number the version lacks.
func TestNumbers(t *testing.T) {
	b, err := os.ReadFile("../v110/testdata/ids.json")
	if err != nil {
		t.Fatal(err)
	}
	var ids struct{ Blocks, Items []int32 }
	if err := json.Unmarshal(b, &ids); err != nil {
		t.Fatal(err)
	}
	blocks, items := map[int32]bool{}, map[int32]bool{}
	added := ids.Blocks
	for id := int32(213); id <= 234; id++ {
		added = append(added, id)
	}
	for _, id := range added {
		blocks[id], items[id] = true, true
	}
	for _, id := range append(ids.Items, 449, 450) {
		items[id] = true
	}
	for _, n := range []int32{315, 316} {
		items[452] = n == 316
		c := codec(n)
		for s := range mcdata.States() {
			if id := c.State(uint16(s)) >> 4; !blocks[id] {
				t.Errorf("%d: %s: block %d", n, mcdata.Spec(uint16(s)), id)
			}
		}
		for id := int32(1); id < mcdata.ExtBase*2; id++ {
			if got, _ := c.Item(id); got != 0 && !items[got] {
				t.Errorf("%d: %s: item %d", n, mcdata.ItemName(id), got)
			}
		}
	}
}

// Items come back as themselves from a client, lookalike or not.
func TestSlotRoundTrip(t *testing.T) {
	for _, n := range []int32{210, 315, 316} {
		c := codec(n)
		for _, name := range []string{"observer", "lime_shulker_box", "totem_of_undying", "shulker_shell", "iron_nugget"} {
			s := p.Stack(mcdata.ItemID(name), 1)
			w := &p.Writer{}
			c.Dialect().WriteSlot(c, w, s)
			if got := c.Dialect().ReadSlot(c, &p.Reader{B: w.B}); got.ID != s.ID || got.Name != nil {
				t.Errorf("%d: %s: %s", n, name, mcdata.ItemName(got.ID))
			}
		}
	}
}

func TestEnchants(t *testing.T) {
	s := p.Stack(mcdata.ItemID("diamond_sword"), 1)
	s.Enchants = []p.Enchant{{ID: "sweeping", Level: 1}, {ID: "vanishing_curse", Level: 1}}
	for n, want := range map[int32]int{210: 0, 315: 1, 316: 2} {
		c := codec(n)
		if l, _ := c.Dialect().ItemTag(c, s)["ench"].([]any); len(l) != want {
			t.Errorf("%d: %v", n, l)
		}
	}
}

// The mobs 1.10 knows as variants have their own type, without metadata; what
// later versions added is replaced.
func TestMobs(t *testing.T) {
	for name, want := range map[string]byte{
		"husk": 23, "stray": 6, "wither_skeleton": 5, "elder_guardian": 4, "zombie_villager": 27,
		"skeleton_horse": 28, "zombie_horse": 29, "donkey": 31, "mule": 32, "llama": 103, "evoker": 34,
		"vex": 35, "vindicator": 36, "polar_bear": 102, "parrot": 93, "illusioner": 120,
	} {
		for _, n := range []int32{315, 316} {
			raw := encode(t, n, &p.SpawnLiving{EntityID: 9, Type: mcdata.EntityID(name)})
			// id, entity, uuid, type.
			if raw[18] != want || raw[len(raw)-1] != 0xff || len(raw) != 53 {
				t.Errorf("%d: %s: type %d, %x", n, name, raw[18], raw)
			}
		}
	}
}

func TestPackets(t *testing.T) {
	bar := encode(t, 316, &p.ActionBar{Message: p.T("a")})
	if bar[0] != byte(codec(316).Release().IDs[p.StatePlay].Clientbound["title"]) || bar[1] != 2 {
		t.Errorf("action bar: %x", bar)
	}
	for action, pk := range map[byte]p.Packet{3: &p.TitleTimes{}, 4: &p.ClearTitles{}, 5: &p.ClearTitles{Reset: true}} {
		if raw := encode(t, 315, pk); raw[1] != action {
			t.Errorf("title %d: %x", action, raw)
		}
	}
	if raw := encode(t, 316, &p.CollectItem{Collected: 1, Collector: 2, Count: 3}); !bytes.HasSuffix(raw, []byte{1, 2, 3}) {
		t.Errorf("collect: %x", raw)
	}
}

func TestSounds(t *testing.T) {
	for name, want := range map[string][2]string{ // 1.11, 1.10
		"entity.evoker.ambient":      {"entity.evocation_illager.ambient", "entity.witch.ambient"},
		"entity.evoker_fangs.attack": {"entity.evocation_fangs.attack", "entity.zombie.attack_iron_door"},
		"entity.vindicator.hurt":     {"entity.vindication_illager.hurt", "entity.zombie_villager.hurt"},
		"entity.husk.ambient":        {"entity.husk.ambient", "entity.husk.ambient"},
	} {
		for i, n := range []int32{315, 210} {
			r := &p.Reader{B: encode(t, n, &p.Sound{Name: name})}
			r.VarInt()
			if got := r.String(100); got != want[i] {
				t.Errorf("%d: %s: %s", n, name, got)
			}
		}
	}
}

func TestDecode(t *testing.T) {
	c := codec(316)
	w := &p.Writer{}
	w.VarInt(c.Release().IDs[p.StatePlay].Serverbound["block_place"])
	c.Dialect().WritePosition(w, p.BlockPos{X: -3, Y: 70, Z: -8})
	w.VarInt(1)
	w.VarInt(0)
	for range 3 {
		w.F32(.5)
	}
	pk, err := c.Decode(p.StatePlay, w.B)
	b, ok := pk.(*p.PlayerPlace)
	if err != nil || !ok || b.Pos != (p.BlockPos{X: -3, Y: 70, Z: -8}) || b.Face != p.FaceTop ||
		b.Cursor != (p.Vec3{X: .5, Y: .5, Z: .5}) {
		t.Fatal(err, pk)
	}
}
