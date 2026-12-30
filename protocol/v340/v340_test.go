package v340

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	v110 "github.com/ogudf/guilan/protocol/v110"
	"github.com/ogudf/guilan/protocol/v110/v110test"
)

func TestSchema(t *testing.T) {
	v110test.Schema(t, map[int32]string{335: "1.12", 338: "1.12.1", 340: "1.12.2"})
}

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

// 1.12 has its blocks and items, 1.11 is shown others.
func TestContent(t *testing.T) {
	for name, want := range map[string][2][2]int32{ // id, damage on 335 and 316
		"white_concrete":         {{251, 0}, {159, 0}},
		"red_concrete_powder":    {{252, 14}, {35, 14}},
		"blue_glazed_terracotta": {{246, 0}, {159, 11}},
		"knowledge_book":         {{453, 0}, {340, 0}},
		"white_bed":              {{355, 0}, {355, 0}},
		"purple_bed":             {{355, 10}, {355, 0}},
		"red_bed":                {{355, 14}, {355, 0}},
	} {
		var got [2][2]int32
		for i, n := range []int32{335, 316} {
			id, damage := codec(n).Item(mcdata.ItemID(name))
			got[i] = [2]int32{id, int32(damage)}
		}
		if got != want {
			t.Errorf("%s: %v", name, got)
		}
	}
}

// Items come back as themselves, colored beds included.
func TestSlotRoundTrip(t *testing.T) {
	for _, n := range []int32{110, 316, 335, 340} {
		c := codec(n)
		for _, name := range []string{"white_bed", "purple_bed", "red_bed", "black_bed", "white_concrete",
			"lime_concrete_powder", "cyan_glazed_terracotta", "knowledge_book"} {
			s := p.Stack(mcdata.ItemID(name), 1)
			w := &p.Writer{}
			c.Dialect().WriteSlot(c, w, s)
			got := c.Dialect().ReadSlot(c, &p.Reader{B: w.B})
			if got.ID != s.ID || got.Damage != 0 || got.Name != nil {
				t.Errorf("%d: %s: %s %d", n, name, mcdata.ItemName(got.ID), got.Damage)
			}
		}
	}
}

func TestBed(t *testing.T) {
	change := &p.BlockChange{State: mcdata.State("purple_bed")}
	for n, want := range map[int32]int{316: 1, 335: 2, 340: 2} {
		out, err := codec(n).Encode(p.StatePlay, change)
		if err != nil || len(out) != want {
			t.Errorf("%d: %d packets, %v", n, len(out), err)
		}
	}
	c := codec(340)
	e, action := c.Dialect().BlockEntity(c, change.State, p.BlockPos{})
	if action != 11 || e["color"] != int32(10) {
		t.Error(action, e)
	}
}

func TestKeepAlive(t *testing.T) {
	const id = 1 << 40
	for n, size := range map[int32]int{335: 2, 338: 2, 340: 9} {
		c := codec(n)
		out, err := c.Encode(p.StatePlay, &p.KeepAlive{ID: id})
		if err != nil || len(out) != 1 || len(out[0]) != size {
			t.Fatalf("%d: %x %v", n, out, err)
		}
		back := append([]byte{byte(c.Release().IDs[p.StatePlay].Serverbound["keep_alive"])}, out[0][1:]...)
		pk, err := c.Decode(p.StatePlay, back)
		if v, ok := pk.(*p.KeepAliveResponse); err != nil || !ok || v.ID != id {
			t.Errorf("%d: %v %v", n, pk, err)
		}
	}
}

func TestSounds(t *testing.T) {
	for name, want := range map[string][2]string{ // 1.12, 1.11; "" is dropped
		"entity.illusioner.hurt":           {"entity.illusion_illager.hurt", "entity.evocation_illager.hurt"},
		"entity.parrot.ambient":            {"entity.parrot.ambient", "entity.chicken.ambient"},
		"entity.parrot.imitate.magma_cube": {"entity.parrot.imitate.magmacube", ""},
		"block.note_block.bell":            {"block.note.bell", "block.note.pling"},
		"block.end_portal_frame.fill":      {"block.end_portal_frame.fill", "entity.endereye.launch"},
	} {
		for i, n := range []int32{335, 316} {
			out, err := codec(n).Encode(p.StatePlay, &p.Sound{Name: name})
			got := ""
			if len(out) == 1 {
				r := &p.Reader{B: out[0]}
				r.VarInt()
				got = r.String(100)
			}
			if err != nil || got != want[i] {
				t.Errorf("%d: %s: %q %v", n, name, got, err)
			}
		}
	}
}

func TestMobs(t *testing.T) {
	for name, want := range map[string][2]byte{"parrot": {105, 93}, "illusioner": {37, 120}} {
		for i, n := range []int32{340, 316} {
			raw := encode(t, n, &p.SpawnLiving{EntityID: 9, Type: mcdata.EntityID(name)})
			if raw[18] != want[i] {
				t.Errorf("%d: %s: type %d", n, name, raw[18])
			}
		}
	}
}
