package a25

import (
	"bytes"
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

var releases = map[int32]string{number: "a25"}

func codec() *v110.Codec {
	c, _ := p.NewCodec(number)
	return c.(*v110.Codec)
}

// reports is what the reports of the snapshot's jar have, by number.
func reports(t *testing.T) map[string][]string {
	f, err := os.Open("testdata/reports.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string][]string
	if err := json.NewDecoder(z).Decode(&out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestRegistered(t *testing.T) {
	c := codec()
	if c.Protocol() != 770 || c.VersionName() != "25w14craftmine" || !slices.Contains(p.Snapshots(), number) {
		t.Fatal(c.Protocol(), c.VersionName(), p.Snapshots())
	}
}

func TestSchema(t *testing.T) {
	extra := []p.Packet{&p.UpdateTags{}, &p.Respawn{World: "w"},
		&p.OpenWindow{WindowID: 1, Type: 22},
		&p.SetSlot{WindowID: 0, Slot: 9}, &p.WindowItems{Items: make([]p.ItemStack, 46)},
		&p.Particles{Name: "block", Count: 1, Block: 1},
		&p.Advancements{Added: []p.Advancement{{ID: "a:b", Display: p.AdvancementDisplay{Title: p.T("a"), Description: p.T("b")}}}}}
	v110test.Schema(t, releases, extra...)
}

// Every state, item, entity, particle, effect and menu goes out as the jar's
// of the same name, or as the stand-in of what the snapshot removed.
func TestContent(t *testing.T) {
	c, names := codec(), reports(t)
	d, data := build()
	old := data.Lacking
	same := func(kind, want string, got int32) {
		t.Helper()
		if got < 0 || int(got) >= len(names[kind]) || names[kind][got] != want {
			t.Errorf("%s %s: sent %d", kind, want, got)
		}
	}
	renamed := map[string]string{"grass": "short_grass", "chain": "iron_chain", "scute": "turtle_scute",
		"potion": "splash_potion", "boat": "oak_boat", "chest_boat": "oak_chest_boat", "bad_luck": "unluck"}
	name := func(kind, n string) string {
		if slices.Contains(names[kind], n) {
			return n
		}
		if to, ok := renamed[n]; ok {
			return to
		}
		return n
	}
	// Content newer than 1.21.5 is shown by mcdata as something older.
	checked := 0
	for id := range int32(2 * mcdata.ExtBase) {
		n := mcdata.ItemName(id)
		if n == "" || mcdata.Show(mcdata.ItemContent, 770, n) != n {
			continue
		}
		if to, ok := old[n]; ok {
			n = to
		}
		// The guilan's own items are stand-ins already.
		want := name("item", n)
		if !slices.Contains(names["item"], want) {
			continue
		}
		wire, _ := d.Item(c, id)
		same("item", want, wire)
		checked++
	}
	if checked < 1300 {
		t.Error("items checked:", checked)
	}
	for s := range mcdata.States() {
		n := mcdata.BlockName(uint16(s))
		got := d.State(c, uint16(s))
		if got < 0 || int(got) >= len(names["state"]) || names["state"][got] == "" {
			t.Fatal("state", n, got)
		}
		if mcdata.ShowState(770, uint16(s)) != uint16(s) {
			continue
		}
		have, _, _ := strings.Cut(names["state"][got], "[")
		want := name("block", n)
		if n == "end_portal" {
			want = "end_gateway"
		} else if n == "end_portal_frame" {
			want = "end_stone"
		}
		// The guilan's own blocks are stand-ins already.
		if !slices.Contains(names["block"], want) {
			continue
		}
		if have != want {
			t.Errorf("state of %s: %s", n, names["state"][got])
			continue
		}
		for _, kv := range strings.Split(strings.TrimSuffix(strings.SplitN(names["state"][got], "[", 2)[1], "]"), ",") {
			k, v, _ := strings.Cut(kv, "=")
			if old := mcdata.Property(uint16(s), k); old != "" && old != v && want == n {
				t.Errorf("state of %s: %s=%s: %s", n, k, old, names["state"][got])
			}
		}
	}
	for n, id := range data.R.T.Particles {
		same("particle_type", n, id)
	}
	for id, wire := range data.R.T.Entities {
		if n := mcdata.EntityName(id); mcdata.Show(mcdata.EntityContent, 770, n) == n {
			same("entity_type", name("entity_type", n), wire)
		}
	}
	for id, wire := range data.R.T.Effects {
		same("mob_effect", name("mob_effect", mcdata.EffectName(int8(id))), wire)
	}
	if len(data.R.T.Menus) != 24 {
		t.Error("menus", data.R.T.Menus)
	}
}

// The inventory window of the client has five more crafting cells.
func TestInventorySlots(t *testing.T) {
	c := codec()
	items := make([]p.ItemStack, 46)
	for i := range items {
		items[i] = p.Stack(mcdata.ItemID("stone"), i+1)
	}
	out, err := c.Encode(p.StatePlay, &p.WindowItems{Items: items})
	if err != nil {
		t.Fatal(err)
	}
	r := &p.Reader{B: out[0]}
	r.VarInt()
	r.Byte()
	r.VarInt()
	if n := r.VarInt(); n != 51 {
		t.Fatal("slots", n)
	}
	want := map[int]int32{1: 2, 2: 3, 3: 0, 4: 4, 5: 5, 6: 0, 9: 0, 10: 6, 14: 10, 41: 37, 50: 46}
	for i := range 51 {
		count := r.VarInt()
		if count > 0 {
			r.VarInt()
			r.VarInt()
			r.VarInt()
		}
		if w, ok := want[i]; ok && w != count {
			t.Error("slot", i, "count", count, "want", w)
		}
	}
	for _, s := range []int16{-999, 0, 1, 2, 3, 4, 5, 9, 36, 45} {
		if back, ok := fromWire(toWire(s)); !ok || back != s {
			t.Error(s, toWire(s), back, ok)
		}
		w := &p.Writer{}
		w.VarInt(c.Release().IDs[p.StatePlay].Serverbound["set_creative_slot"])
		w.I16(toWire(s))
		w.VarInt(0)
		pk, err := c.Decode(p.StatePlay, w.B)
		if got, ok := pk.(*p.CreativeSlot); err != nil || !ok || got.Slot != s {
			t.Error(s, pk, err)
		}
	}
	for _, s := range []int16{3, 6, 7, 8, 9} {
		if _, ok := fromWire(s); ok {
			t.Error("cell", s)
		}
	}
}

// Login and Respawn end as the snapshot reads them, followed by the unlocks.
func TestSpawnInfo(t *testing.T) {
	c := codec()
	_, data := build()
	for _, pk := range []p.Packet{&p.JoinGame{EntityID: 7, Worlds: []string{"w"}, World: "w"}, &p.Respawn{World: "w"}} {
		out, err := c.Encode(p.StatePlay, pk)
		if err != nil {
			t.Fatal(err)
		}
		last := &p.Reader{B: out[len(out)-1]}
		if last.VarInt() != data.R.T.Play.Clientbound["player_unlocks"] || last.VarInt() != 7 || !last.Bool() ||
			last.VarInt() != 0 || last.VarInt() != 0 || last.VarInt() != 7 {
			t.Errorf("%T: unlocks %x", pk, out[len(out)-1])
		}
		// sea level 63, not in a map, no world effects, then one byte
		if !slices.ContainsFunc(out, func(b []byte) bool { return len(b) > 5 && bytes.Equal(b[len(b)-5:len(b)-1], []byte{63, 0, 0, 0}) }) {
			t.Errorf("%T: %x", pk, out)
		}
	}
}

// Damaged and random serverbound packets, those of the snapshot alone among
// them, do not panic.
func TestHostilePackets(t *testing.T) {
	c, rng := codec(), rand.New(rand.NewPCG(3, 4))
	for _, state := range []p.State{p.StateLogin, p.StateConfig, p.StatePlay} {
		for id := range int32(80) {
			for range 200 {
				w := &p.Writer{}
				w.VarInt(id)
				for range rng.IntN(60) {
					w.Byte(byte(rng.IntN(8)))
				}
				c.Decode(state, w.B)
			}
		}
	}
	for _, id := range []int32{12, 44, 45} { // donate, buy and reactivate unlock
		pk, err := c.Decode(p.StatePlay, []byte{byte(id), 1})
		if pk != nil || err != nil {
			t.Error(id, pk, err)
		}
	}
}

// Every play packet the codec reads is read as the schema lays it out.
func TestServerboundSchema(t *testing.T) {
	s := v110test.LoadServerbound(t, "testdata/a25.json")
	c := codec()
	for name, id := range c.Release().IDs[p.StatePlay].Serverbound {
		read := c.Dialect().Decoder(p.StatePlay, name)
		// Items are components, and the inventory has cells without a slot.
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
			// Actions out of range are refused.
			if r.Err != nil && name != "entity_action" {
				t.Errorf("%s: %x: %v", name, body, r.Err)
				break
			}
		}
	}
}

// A click on a cell 1.21.5 lacks still reaches the server, which answers by
// sending the inventory: dropped, the client would keep a ghost item.
func TestExtraCellClick(t *testing.T) {
	c := codec()
	w := &p.Writer{}
	w.VarInt(c.Release().IDs[play].Serverbound["window_click"])
	w.VarInt(0) // window
	w.VarInt(0) // state
	w.I16(3)
	w.Byte(0)   // button
	w.VarInt(0) // mode
	w.VarInt(0) // changed slots
	w.Bool(false)
	pk, err := c.Decode(play, w.B)
	if k, ok := pk.(*p.ClickWindow); err != nil || !ok || k.Slot != -1 {
		t.Error(pk, err)
	}
}
