package v110test

import (
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"

	p "github.com/ogudf/guilan/protocol"
)

func TestReadFile(t *testing.T) {
	dir := t.TempDir()
	plain := filepath.Join(dir, "a.json")
	f, err := os.Create(plain + ".gz")
	if err != nil {
		t.Fatal(err)
	}
	z := gzip.NewWriter(f)
	z.Write([]byte("zipped"))
	z.Close()
	f.Close()
	if b, err := readFile(plain); err != nil || string(b) != "zipped" {
		t.Fatal(string(b), err)
	}
	os.WriteFile(plain, []byte("plain"), 0o644)
	if b, err := readFile(plain); err != nil || string(b) != "plain" {
		t.Fatal("the plain file comes first:", string(b), err)
	}
	if _, err := readFile(filepath.Join(dir, "none")); err == nil {
		t.Fatal("missing file read")
	}
}

func TestFallingDust(t *testing.T) {
	fields := map[string]any{"37": "varint"}
	s := &schema{types: map[string]any{"packet_world_particles": []any{"container", []any{
		map[string]any{"name": "data", "type": []any{"switch", map[string]any{"fields": fields}}},
	}}}}
	s.fallingDust()
	if fields["46"] != "varint" {
		t.Fatal(fields)
	}
	(&schema{types: map[string]any{}}).fallingDust()
}

func TestScopeFind(t *testing.T) {
	top := &scope{vals: map[string]any{"a": 1, "bits": map[string]any{"x": 2}}}
	low := &scope{vals: map[string]any{"a": 3}, parent: top}
	for path, want := range map[string]any{"a": 3, "../a": 1, "bits/x": 2, "none": nil} {
		if got := low.find(path); got != want {
			t.Error(path, got, want)
		}
	}
}

func TestAnonymousNBT(t *testing.T) {
	w := &p.Writer{}
	w.NBT(p.Compound{"k": "v"})
	// Without the name of the root, plus one byte that follows.
	r := &p.Reader{B: append(append([]byte{10}, w.B[3:]...), 7)}
	c, _ := anonymousNBT(r).(p.Compound)
	if r.Err != nil || c["k"] != "v" || r.Byte() != 7 {
		t.Fatal(c, r.Err)
	}
	if got := anonymousNBT(&p.Reader{B: []byte{8, 0, 1, 'a'}}); got != "a" {
		t.Fatal(got)
	}
	empty := &p.Reader{}
	if anonymousNBT(empty); empty.Err == nil {
		t.Fatal("empty input")
	}
}
