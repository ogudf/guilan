package v775

import (
	"bytes"
	"slices"
	"testing"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
)

// releases are the schemas of testdata: minecraft-data has none after 26.1.
var releases = map[int32]string{775: "protocol775"}

func codec(t testing.TB, protocol int32) *v110.Codec {
	t.Helper()
	c, ok := p.NewCodec(protocol)
	if !ok {
		t.Fatal(protocol, "not registered")
	}
	return c.(*v110.Codec)
}

// packet is the number of a play packet of one direction, -1 if it has none.
func packet(c *v110.Codec, name string) int32 {
	if id, ok := c.Release().IDs[p.StatePlay].Serverbound[name]; ok {
		return id
	}
	return -1
}

// number is the ID of name in a built-in registry of a release.
func number(t *testing.T, protocol int32, registry, name string) int32 {
	t.Helper()
	i := slices.Index(load()[protocol].Names[registry], name)
	if i < 0 {
		t.Fatal(protocol, "unknown", registry, name)
	}
	return int32(i)
}

func frame(c *v110.Codec, name string, body func(w *p.Writer)) []byte {
	w := &p.Writer{}
	w.VarInt(packet(c, name))
	if body != nil {
		body(w)
	}
	return w.B
}

func TestData(t *testing.T) {
	for protocol := int32(775); protocol <= 779; protocol++ {
		c, r := codec(t, protocol), load()[protocol]
		d := c.Dialect()
		for s := range mcdata.States() {
			if to := d.State(c, uint16(s)); (to == 0) != (mcdata.BlockName(uint16(s)) == "air") {
				t.Fatalf("%d: state %d (%s) -> %d", protocol, s, mcdata.BlockName(uint16(s)), to)
			}
		}
		if got := d.State(c, mcdata.StateIcicle); r.Icicle == 0 || got != int32(r.Icicle) {
			t.Error(protocol, "icicle", got)
		}
		for _, n := range [][2]string{{"item", "diamond_sword"}, {"item", "short_grass"}, {"item", "mace"},
			{"item", "netherite_spear"}, {"entity_type", "splash_potion"}, {"entity_type", "wind_charge"},
			{"mob_effect", "darkness"}, {"sound_event", "entity.generic.explode"}} {
			number(t, protocol, n[0], n[1])
		}
		for _, n := range [][2]string{{"world_clock", "overworld"}, {"worldgen/biome", "plains"}, {"damage_type", "arrow"}} {
			if !slices.Contains(r.Synced[n[0]], n[1]) {
				t.Error(protocol, "unknown", n)
			}
		}
	}
}

func TestEncodeAll(t *testing.T) {
	section := &p.ChunkSection{NonAir: 2}
	section.Blocks[0], section.Blocks[1] = mcdata.State("water"), mcdata.State("stone")
	for i := 2; i < 600; i++ { // force a large palette
		section.Blocks[i] = uint16(i)
	}
	chunk := &p.ChunkData{}
	chunk.Sections[0] = section
	sword := p.ItemStack{ID: mcdata.ItemID("diamond_sword"), Count: 1}
	packets := []p.Packet{
		&p.JoinGame{Worlds: []string{"minecraft:a"}, World: "minecraft:a"},
		&p.Respawn{World: "minecraft:a", Previous: p.Survival},
		chunk, &p.ChunkData{},
		&p.UpdateTags{}, &p.TimeUpdate{Time: -6000},
		&p.PlayerPosition{TeleportID: 1}, &p.EntityTeleport{EntityID: 1},
		&p.EntityMove{EntityID: 1, To: p.Vec3{X: 1}, HasPos: true, HasRot: true},
		&p.EntityMove{EntityID: 1, To: p.Vec3{X: 1}, HasPos: true},
		&p.Teams{Name: "a", Color: "red", Members: []string{"x"}},
		&p.Particles{Name: "flame", Count: 1}, &p.Particles{Name: "item", Item: sword},
		&p.Explosion{Radius: 2}, &p.Animation{EntityID: 1}, &p.Animation{EntityID: 1, Kind: 4},
		&p.SetSlot{Item: sword},
		&p.EntityMetadata{EntityID: 1, Kind: p.KindPlayer},
	}
	for protocol := int32(775); protocol <= 779; protocol++ {
		c := codec(t, protocol)
		for _, pk := range packets {
			out, err := c.Encode(p.StatePlay, pk)
			if err != nil || len(out) == 0 {
				t.Errorf("%d %T: %v (%d)", protocol, pk, err, len(out))
			}
		}
		if out, err := c.Encode(p.StateConfig, &p.ConfigStart{}); err != nil || len(out) != len(load()[protocol].T.Registries)+3 {
			t.Error(protocol, "config", len(out), err)
		}
		if _, err := c.Encode(p.StateLogin, &p.LoginSuccess{Name: "a"}); err != nil {
			t.Error(protocol, err)
		}
	}
}

func TestLoginSuccessSession(t *testing.T) {
	a, _ := codec(t, 775).Encode(p.StateLogin, &p.LoginSuccess{Name: "a"})
	b, _ := codec(t, 776).Encode(p.StateLogin, &p.LoginSuccess{Name: "a"})
	if len(b[0]) != len(a[0])+16 {
		t.Fatal(len(a[0]), len(b[0]))
	}
}

func TestFluidCount(t *testing.T) {
	section := &p.ChunkSection{NonAir: 2}
	section.Blocks[0], section.Blocks[1] = mcdata.State("water"), mcdata.State("stone")
	chunk := &p.ChunkData{}
	chunk.Sections[0] = section
	out, err := codec(t, 775).Encode(p.StatePlay, chunk)
	if err != nil {
		t.Fatal(err)
	}
	r := &p.Reader{B: out[0]}
	r.VarInt()
	r.I32()
	r.I32()
	for range r.Count(8) {
		r.VarInt()
		r.Bytes(r.Count(64) * 8)
	}
	r.VarInt()
	if blocks, fluids := r.I16(), r.I16(); blocks != 2 || fluids != 1 || r.Err != nil {
		t.Fatal(blocks, fluids, r.Err)
	}
}

func TestMove777(t *testing.T) {
	c := codec(t, 777)
	out, err := c.Encode(p.StatePlay, &p.EntityMove{EntityID: 5, To: p.Vec3{X: 1}, HasPos: true, OnGround: true})
	if err != nil {
		t.Fatal(err)
	}
	r := &p.Reader{B: out[0]}
	r.VarInt()
	if id, props, dx := r.VarInt(), r.VarInt(), r.I16(); id != 5 || props != 1 || dx != 4096 {
		t.Fatal(id, props, dx)
	}
	if r.Bytes(4); r.Err != nil || len(r.B) != 0 {
		t.Fatal(r.Err, len(r.B))
	}
}

func TestDecode(t *testing.T) {
	for protocol := int32(775); protocol <= 779; protocol++ {
		c := codec(t, protocol)
		got, err := c.Decode(p.StatePlay, frame(c, "attack", func(w *p.Writer) { w.VarInt(7) }))
		if u, ok := got.(*p.UseEntity); err != nil || !ok || u.Target != 7 || u.Action != p.UseAttack {
			t.Fatal(protocol, got, err)
		}
		got, err = c.Decode(p.StatePlay, frame(c, "use_entity", func(w *p.Writer) {
			w.VarInt(7)
			w.VarInt(1)
			w.Byte(0)
			w.Bool(true)
		}))
		if u, ok := got.(*p.UseEntity); err != nil || !ok || u.Action != p.UseInteract || u.Hand != p.OffHand || !u.Sneaking {
			t.Fatal(protocol, got, err)
		}
		dig := func(action int32) p.Packet {
			got, err := c.Decode(p.StatePlay, frame(c, "block_dig", func(w *p.Writer) {
				w.VarInt(action)
				w.Position(p.BlockPos{X: 1})
				w.Byte(1)
				w.VarInt(3)
			}))
			if err != nil {
				t.Fatal(protocol, action, err)
			}
			return got
		}
		release := int32(5)
		if protocol >= 777 {
			release = 6
			if got := dig(1); got != nil {
				t.Fatal(got)
			}
		}
		if d, ok := dig(release).(*p.PlayerDig); !ok || d.Status != p.ReleaseUse {
			t.Fatal(protocol, d)
		}
		swap := int32(6)
		switch {
		case protocol >= 778:
			swap = 8
			if got := dig(7); got != nil { // cancel use
				t.Fatal(got)
			}
		case protocol == 777:
			swap = 7
		}
		if d, ok := dig(swap).(*p.PlayerDig); !ok || d.Status != p.SwapHands {
			t.Fatal(protocol, "swap", d)
		}
		// Unknown bodies must never panic.
		for name := range c.Release().IDs[p.StatePlay].Serverbound {
			c.Decode(p.StatePlay, frame(c, name, nil))
		}
	}
	c := codec(t, 777)
	got, err := c.Decode(p.StatePlay, frame(c, "teleport_confirm", func(w *p.Writer) {
		w.VarInt(9)
		w.Bytes(make([]byte, 32))
	}))
	if v, ok := got.(*p.TeleportConfirm); err != nil || !ok || v.ID != 9 {
		t.Fatal(got, err)
	}
	got, err = c.Decode(p.StatePlay, frame(c, "punch", nil))
	if _, ok := got.(*p.ArmSwing); err != nil || !ok {
		t.Fatal(got, err)
	}
}

func FuzzDecode(f *testing.F) {
	f.Add([]byte{0})
	c := codec(f, 777)
	f.Fuzz(func(_ *testing.T, b []byte) { c.Decode(p.StatePlay, b) })
}

// 26.3 moved the ground flag of a look only move before the angles; sent the
// old way the body does not turn with the head.
func TestLook26(t *testing.T) {
	for protocol := int32(775); protocol <= 779; protocol++ {
		out, err := codec(t, protocol).Encode(p.StatePlay, &p.EntityMove{EntityID: 5, Yaw: 90, Pitch: 45, HasRot: true, OnGround: true})
		if err != nil {
			t.Fatal(protocol, err)
		}
		want := []byte{5, 64, 32, 1}
		if protocol >= 777 {
			want = []byte{5, 1, 64, 32}
		}
		if !bytes.HasSuffix(out[0], want) || len(out[0]) != len(want)+1 {
			t.Errorf("%d: %x, want id + %x", protocol, out[0], want)
		}
	}
}

// 26.4 renumbered the argument parsers; 26.1-26.3 keep the old layout.
func TestCommandParser(t *testing.T) {
	modern := []byte("\x04args\x14\x00\x00") // name, parser 20, ask_server, root index
	for protocol := range names {
		out, err := codec(t, protocol).Encode(p.StatePlay, &p.DeclareCommands{Commands: []string{"spawn"}})
		if err != nil {
			t.Fatal(protocol, err)
		}
		if got, want := bytes.HasSuffix(out[0], modern), protocol >= 778; got != want {
			t.Errorf("%d: 26.4 layout = %v, want %v: %x", protocol, got, want, out[0])
		}
	}
}
