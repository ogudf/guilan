package world

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

func equal(t *testing.T, a, b *World) {
	t.Helper()
	if a.Spawn != b.Spawn {
		t.Fatalf("spawn %v != %v", a.Spawn, b.Spawn)
	}
	for _, pair := range [][2]*World{{a, b}, {b, a}} {
		for k, c := range pair[0].chunks {
			for i, s := range c.sections {
				if s == nil {
					continue
				}
				for j, v := range s.Blocks {
					p := protocol.BlockPos{X: k.X*16 + int32(j&15), Y: int32(i*16 + j>>8), Z: k.Z*16 + int32(j>>4&15)}
					if got := pair[1].Block(p); got != v {
						t.Fatalf("%v: %s != %s", p, mcdata.Spec(v), mcdata.Spec(got))
					}
				}
			}
		}
	}
}

func load(t *testing.T, path string) (*World, LoadInfo) {
	t.Helper()
	w, info, err := LoadMCA(path)
	if err != nil {
		t.Fatal(err)
	}
	return w, info
}

// allStates has every state, over four regions; section 0 gets a palette of
// thousands of entries.
func allStates() *World {
	w := New()
	w.Spawn = protocol.Location{Vec3: protocol.Vec3{X: -0.5, Y: 65.25, Z: 3}, Yaw: 90.5, Pitch: -12}
	for s := range mcdata.States() {
		w.SetBlock(protocol.BlockPos{X: int32(s%64) - 32, Y: int32(s / 4096), Z: int32(s/64%64) - 32}, uint16(s))
		w.SetBlock(protocol.BlockPos{X: int32(s % 16), Y: 200 + int32(s/256%16), Z: int32(s / 16 % 16)}, uint16(s))
	}
	return w
}

func TestMCAAllStates(t *testing.T) {
	w := allStates()
	dir := filepath.Join(t.TempDir(), "mundo")
	for range 3 { // overwriting too
		if err := w.SaveMCA(dir); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range []string{dir, filepath.Join(dir, "region")} {
		got, info := load(t, p)
		if info.Unknown != 0 || info.Clipped != 0 || info.Chunks == 0 {
			t.Fatalf("%+v", info)
		}
		equal(t, w, got)
	}
}

func TestMCASingleFile(t *testing.T) {
	w := New()
	w.Spawn = protocol.At(3.5, 11, 3.5)
	w.Fill(protocol.BlockPos{X: 1, Y: 0, Z: 1}, protocol.BlockPos{X: 500, Y: 1, Z: 20}, mcdata.State("grass"))
	for _, name := range []string{"arena.mca", "r.0.0.mca"} {
		p := filepath.Join(t.TempDir(), name)
		if err := w.SaveMCA(p); err != nil {
			t.Fatal(err)
		}
		got, _ := load(t, p)
		equal(t, w, got)
	}
	if err := w.SaveMCA(filepath.Join(t.TempDir(), "r.1.0.mca")); err == nil {
		t.Fatal("aceitou região errada")
	}
	if err := NewFlat(4, 10).SaveMCA(filepath.Join(t.TempDir(), "a.mca")); err == nil {
		t.Fatal("aceitou quatro regiões num arquivo")
	}
}

func TestMCAKeepsForeignFiles(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "region"), 0o755)
	os.WriteFile(filepath.Join(dir, "region", "nota.txt"), []byte("x"), 0o644)
	if err := NewFlat(4, 10).SaveMCA(dir); err == nil {
		t.Fatal("apagaria arquivo alheio")
	}
}

// region builds a region file with one chunk in slot 0.
func region(root protocol.Compound) []byte {
	var w protocol.Writer
	w.NBT(root)
	var z bytes.Buffer
	zw := zlib.NewWriter(&z)
	zw.Write(w.B)
	zw.Close()
	n := (z.Len() + 5 + sector - 1) / sector
	out := make([]byte, (2+n)*sector)
	binary.BigEndian.PutUint32(out, uint32(2<<8|n))
	binary.BigEndian.PutUint32(out[2*sector:], uint32(z.Len()+1))
	out[2*sector+4] = 2
	copy(out[2*sector+5:], z.Bytes())
	return out
}

func entry(name string, kv ...string) protocol.Compound {
	e := protocol.Compound{"Name": "minecraft:" + name}
	if len(kv) > 0 {
		m := protocol.Compound{}
		for i := 0; i < len(kv); i += 2 {
			m[kv[i]] = kv[i+1]
		}
		e["Properties"] = m
	}
	return e
}

func write(t *testing.T, b []byte) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "r.0.0.mca")
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestMCAUnknownAndHeight(t *testing.T) {
	data := make([]int64, 256) // all index 0 but the first two blocks
	data[0] = 1<<4 | 2<<8
	sec := func(y int8) protocol.Compound {
		return protocol.Compound{"Y": y, "block_states": protocol.Compound{"data": data, "palette": []any{
			entry("air"), entry("coisa_nova"), entry("oak_leaves", "waterlogged", "true", "persistent", "true"),
		}}}
	}
	w, info := load(t, write(t, region(protocol.Compound{"DataVersion": int32(5023), "xPos": int32(0), "zPos": int32(0),
		"Status": "minecraft:full", "sections": []any{sec(-4), sec(0)}})))
	if info.Unknown != 1 || info.Clipped != 2 || len(info.UnknownNames) != 1 {
		t.Fatalf("%+v", info)
	}
	if w.Block(protocol.BlockPos{X: 1}) != mcdata.State("stone") ||
		w.Block(protocol.BlockPos{X: 2}) != mcdata.StateWith("oak_leaves", "persistent", "true") {
		t.Fatal("blocos errados")
	}
}

// 26.x palettes: strings, {id, properties} and the {"": x} wrapping.
func TestMCAPalette26(t *testing.T) {
	stairs := protocol.Compound{"id": "minecraft:oak_stairs", "properties": protocol.Compound{"facing": "east"}}
	for _, palette := range [][]any{
		{"minecraft:stone"},
		{stairs},
		{protocol.Compound{"": "minecraft:stone"}, stairs},
	} {
		data := make([]int64, 256)
		c := valid()
		c["DataVersion"] = int32(5023)
		c["sections"] = []any{protocol.Compound{"Y": int8(0), "block_states": protocol.Compound{"palette": palette, "data": data}}}
		w, info := load(t, write(t, region(c)))
		if s := w.Block(protocol.BlockPos{}); info.Unknown != 0 || s != mcdata.State("stone") && s != mcdata.StateWith("oak_stairs", "facing", "east") {
			t.Fatal(mcdata.Spec(s), info)
		}
	}
}

func TestMCADefaults26(t *testing.T) {
	for entry, want := range map[any]uint16{
		"minecraft:oak_sign":         mcdata.StateWith("oak_sign", "rotation", "8"),
		"minecraft:red_banner":       mcdata.StateWith("red_banner", "rotation", "8"),
		"minecraft:oak_wall_sign":    mcdata.State("oak_wall_sign"),
		"minecraft:oak_hanging_sign": mcdata.State("oak_hanging_sign"),
	} {
		if got, _, _ := blockState(entry, 5023); got != want {
			t.Error(entry, mcdata.Spec(got))
		}
	}
}

// 1.13 to 1.15: Level, indices spanning longs, old wall values.
func TestMCAOld(t *testing.T) {
	palette := []any{entry("air"), entry("cobblestone_wall", "east", "true", "up", "true"), entry("grass_path"), entry("sign")}
	for len(palette) < 17 { // 5 bits
		palette = append(palette, entry("stone"))
	}
	data := make([]int64, 4096*5/64)
	set := func(i, v int) {
		data[i*5/64] |= int64(uint64(v) << (i * 5 % 64))
		if i*5%64 > 59 {
			data[i*5/64+1] |= int64(v >> (64 - i*5%64))
		}
	}
	set(12, 1) // spans the first two longs
	set(13, 2)
	set(14, 3)
	w, info := load(t, write(t, region(protocol.Compound{"DataVersion": int32(1631), "Level": protocol.Compound{
		"xPos": int32(0), "zPos": int32(0), "Status": "postprocessed",
		"Sections": []any{protocol.Compound{"Y": int8(0), "Palette": palette, "BlockStates": data}},
	}})))
	for x, want := range map[int32]uint16{12: mcdata.StateWith("cobblestone_wall", "east", "low"),
		13: mcdata.State("dirt_path"), 14: mcdata.State("oak_sign")} {
		if got := w.Block(protocol.BlockPos{X: x}); got != want {
			t.Errorf("%d: %s", x, mcdata.Spec(got))
		}
	}
	if info.Unknown != 0 {
		t.Fatal(info)
	}
}

func valid() protocol.Compound {
	return protocol.Compound{"DataVersion": int32(DataVersion), "xPos": int32(0), "zPos": int32(0),
		"sections": []any{protocol.Compound{"Y": int8(0), "block_states": protocol.Compound{"palette": []any{entry("stone")}}}}}
}

func TestMCAInvalid(t *testing.T) {
	good := region(valid())
	load(t, write(t, good))
	mod := func(f func(b []byte) []byte) []byte { return f(bytes.Clone(good)) }
	with := func(k string, v any) []byte { c := valid(); c[k] = v; return region(c) }
	section := func(palette []any, data []int64) []byte {
		return with("sections", []any{protocol.Compound{"Y": int8(0),
			"block_states": protocol.Compound{"palette": palette, "data": data}}})
	}
	two := []any{entry("air"), entry("stone")}
	outOfPalette := make([]int64, 256)
	outOfPalette[0] = 7
	cases := map[string][]byte{
		"vazio":     {},
		"cabeçalho": good[:5000],
		"offset":    mod(func(b []byte) []byte { binary.BigEndian.PutUint32(b, 900<<8|1); return b }),
		"no header": mod(func(b []byte) []byte { binary.BigEndian.PutUint32(b, 1<<8|1); return b }),
		"tamanho":   mod(func(b []byte) []byte { binary.BigEndian.PutUint32(b[8192:], 1<<30); return b }),
		"sobrepostos": mod(func(b []byte) []byte {
			copy(b[4:8], b[:4])
			return b
		}),
		"compressão": mod(func(b []byte) []byte { b[8196] = 9; return b }),
		"zlib":       mod(func(b []byte) []byte { b[8197] = 0; return b }),
		"bomba":      region(protocol.Compound{"x": make([]byte, mcaMaxChunk+1)}),
		"posição":    with("xPos", int32(1)),
		"antigo":     with("DataVersion", int32(1343)),
		"sem dados":  section(two, nil),
		"índice":     section(two, outOfPalette),
		"paleta":     section([]any{protocol.Compound{}}, nil),
	}
	for name, b := range cases {
		if _, _, err := LoadMCA(write(t, b)); err == nil {
			t.Error("aceitou", name)
		}
	}
	// Every truncation that loses data fails.
	length := 8196 + int(binary.BigEndian.Uint32(good[8192:]))
	for _, n := range []int{1, 4096, 8191, 8192, 8196, length - 1} {
		if _, _, err := LoadMCA(write(t, good[:n])); err == nil {
			t.Error("aceitou truncado em", n)
		}
	}
	if _, _, err := LoadMCA(t.TempDir()); err == nil {
		t.Error("aceitou pasta vazia")
	}
}

func FuzzMCA(f *testing.F) {
	f.Add(region(valid()))
	f.Fuzz(func(t *testing.T, b []byte) { _, _, _ = LoadMCA(write(t, b)) })
}
