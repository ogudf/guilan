package v210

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

func TestSchema(t *testing.T) { v110test.Schema(t, map[int32]string{210: "1.10"}) }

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

// 1.10 has its blocks, 1.9 is shown others.
func TestBlocks(t *testing.T) {
	for name, want := range map[string][2]int32{
		"magma_block": {213 << 4, 87 << 4}, "nether_wart_block": {214 << 4, 35<<4 | 14},
		"red_nether_bricks": {215 << 4, 112 << 4}, "bone_block": {216 << 4, 155<<4 | 2},
		"structure_void": {217 << 4, 132 << 4},
	} {
		s := mcdata.State(name)
		if got := [2]int32{codec(210).State(s), codec(110).State(s)}; got != want {
			t.Errorf("%s: %d:%d and %d:%d", name, got[0]>>4, got[0]&15, got[1]>>4, got[1]&15)
		}
	}
}

// No block or item gets a number the version lacks, and none that 1.10 has
// disappears on 1.9.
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
	for _, id := range append(ids.Blocks, 213, 214, 215, 216, 217) {
		blocks[id], items[id] = true, true
	}
	for _, id := range ids.Items {
		items[id] = true
	}
	c, old := codec(210), codec(107)
	for s := range mcdata.States() {
		if id := c.State(uint16(s)) >> 4; !blocks[id] {
			t.Errorf("%s: block %d", mcdata.Spec(uint16(s)), id)
		}
	}
	for id := int32(1); id < mcdata.ExtBase*2; id++ {
		n, _ := c.Item(id)
		if n != 0 && !items[n] {
			t.Errorf("%s: item %d", mcdata.ItemName(id), n)
		}
		if m, _ := old.Item(id); m == 0 && (n != 0 || mcdata.Origin(mcdata.ItemContent, mcdata.ItemName(id)) == 210) {
			t.Errorf("%s: empty on 1.9", mcdata.ItemName(id))
		}
	}
}

// Items of 1.10 come back as themselves from both versions.
func TestSlotRoundTrip(t *testing.T) {
	for _, n := range []int32{107, 210} {
		c := codec(n)
		for _, name := range []string{"magma_block", "nether_wart_block", "red_nether_bricks", "bone_block", "structure_void"} {
			s := p.Stack(mcdata.ItemID(name), 1)
			w := &p.Writer{}
			c.Dialect().WriteSlot(c, w, s)
			if got := c.Dialect().ReadSlot(c, &p.Reader{B: w.B}); got.ID != s.ID || got.Name != nil {
				t.Errorf("%d: %s: %s", n, name, mcdata.ItemName(got.ID))
			}
		}
	}
}

func TestMobs(t *testing.T) {
	for name, want := range map[string]struct {
		as   byte
		meta []byte
	}{
		"husk":            {54, []byte{13, v110.MetaVarInt, 6}},
		"stray":           {51, []byte{12, v110.MetaVarInt, 2}},
		"wither_skeleton": {51, []byte{12, v110.MetaVarInt, 1}},
		"polar_bear":      {102, nil},
	} {
		raw := encode(t, 210, &p.SpawnLiving{EntityID: 9, Type: mcdata.EntityID(name)})
		// id, entity, uuid, type; the metadata ends the packet.
		if raw[18] != want.as || !bytes.HasSuffix(raw, append(want.meta, 0xff)) {
			t.Errorf("%s: %x", name, raw)
		}
	}
	for name, want := range map[string]byte{"husk": 54, "stray": 51, "polar_bear": 92} {
		raw := encode(t, 110, &p.SpawnLiving{EntityID: 9, Type: mcdata.EntityID(name)})
		if raw[18] != want || raw[len(raw)-1] != 0xff || len(raw) != 53 {
			t.Errorf("1.9 %s: %x", name, raw)
		}
	}
}

func TestMetadata(t *testing.T) {
	pk := &p.EntityMetadata{EntityID: 9, Kind: p.KindTNT, Meta: p.Metadata{NoGravity: true, Fuse: 10}}
	if raw := encode(t, 210, pk); !bytes.HasSuffix(raw, []byte{5, v110.MetaBool, 1, 6, v110.MetaVarInt, 10, 0xff}) {
		t.Errorf("1.10: %x", raw)
	}
	if raw := encode(t, 110, pk); !bytes.HasSuffix(raw, []byte{4, v110.MetaBool, 0, 5, v110.MetaVarInt, 10, 0xff}) {
		t.Errorf("1.9: %x", raw)
	}
}

func TestSounds(t *testing.T) {
	sound := &p.Sound{Name: "entity.husk.ambient", Pitch: 1.5}
	for n, want := range map[int32]struct {
		name  string
		pitch int
	}{210: {"entity.husk.ambient", 4}, 110: {"entity.zombie.ambient", 1}} {
		r := &p.Reader{B: encode(t, n, sound)}
		r.VarInt()
		name := r.String(100)
		r.VarInt()
		r.Bytes(16) // position, volume
		if name != want.name || len(r.B) != want.pitch {
			t.Errorf("%d: %s, %x", n, name, r.B)
		}
	}
}

// The particle data of falling dust is absent from minecraft-data.
func TestFallingDust(t *testing.T) {
	pk := &p.Particles{Name: "falling_dust", Block: mcdata.State("stone"), Count: 1}
	for n, want := range map[int32]byte{210: 46, 110: 37} {
		raw := encode(t, n, pk)
		if raw[4] != want || raw[len(raw)-1] != 1 { // stone is block 1, meta 0
			t.Errorf("%d: %x", n, raw)
		}
	}
}
