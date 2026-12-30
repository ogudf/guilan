package v110test

import (
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"

	p "github.com/ogudf/guilan/protocol"
)

const protocolJSON = `{
  "types": {"varint": "native", "string": ["pstring", {"countType": "varint"}]},
  "play": {"toServer": {"types": {"packet_sample": ["container", [
    {"name": "kind", "type": ["mapper", {"type": "varint", "mappings": {"0": "a", "1": "b"}}]},
    {"name": "text", "type": "string"},
    {"name": "list", "type": ["array", {"countType": "varint", "type": "i16"}]},
    {"name": "opt", "type": ["option", "bool"]},
    {"name": "extra", "type": ["switch", {"compareTo": "kind", "fields": {"a": "i64"}, "default": "void"}]}
  ]]}}}
}`

// What Random writes is what the reader of the same schema consumes.
func TestServerboundRandom(t *testing.T) {
	path := filepath.Join(t.TempDir(), "protocol.json")
	os.WriteFile(path, []byte(protocolJSON), 0o644)
	s := LoadServerbound(t, path)
	rng := rand.New(rand.NewPCG(1, 2))
	for range 50 {
		body, ok := s.Random(t, "sample", rng)
		if !ok {
			t.Fatal("packet not found")
		}
		r := &p.Reader{B: body}
		s.s.read(r, s.s.types["packet_sample"], nil, nil)
		if r.Err != nil || len(r.B) != 0 {
			t.Fatalf("%x: %v, %d left", body, r.Err, len(r.B))
		}
	}
	if _, ok := s.Random(t, "other", rng); ok {
		t.Fatal("unknown packet")
	}
}

func TestPrefix(t *testing.T) {
	s := Serverbound{&schema{types: map[string]any{"SlotComponent": []any{"container", []any{
		map[string]any{"name": "type", "type": "varint"},
		map[string]any{"name": "data", "type": "i32"},
	}}}}}
	slot := []byte{1, 5, 1, 0, 3, 0, 0, 0, 9}
	want := []byte{1, 5, 1, 0, 3, 4, 0, 0, 0, 9} // the component gains its length
	if got := s.Prefix(t, slot); string(got) != string(want) {
		t.Fatalf("%x", got)
	}
}

func TestToString(t *testing.T) {
	for want, v := range map[string]any{"a": "a", "-2": int64(-2), "true": true, "": nil} {
		if got := toString(v); got != want {
			t.Error(v, got)
		}
	}
}
