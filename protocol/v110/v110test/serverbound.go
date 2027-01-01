package v110test

import (
	"encoding/json"
	"math/rand/v2"
	"strconv"
	"testing"

	p "github.com/ogudf/guilan/protocol"
)

// writer generates random values of the schema's types, small and valid.
type writer struct {
	s   *schema
	rng *rand.Rand
	w   p.Writer
}

func (g *writer) int(typ any, v int64) {
	switch typ {
	case "varint":
		g.w.VarInt(int32(v))
	case "i8", "u8":
		g.w.Byte(byte(v))
	case "i16", "u16":
		g.w.I16(int16(v))
	case "i32", "u32":
		g.w.I32(int32(v))
	case "i64":
		g.w.I64(v)
	default:
		panic("integer of unknown type")
	}
}

// value writes a value of typ and returns what switches compare against.
func (g *writer) value(typ any, sc *scope, arg any) any {
	name, ok := typ.(string)
	if ok {
		switch name {
		case "void":
			return nil
		case "varint", "i8", "u8", "i16", "u16", "i32", "u32", "i64":
			v := int64(g.rng.IntN(3))
			g.int(name, v)
			return v
		case "varlong":
			g.w.VarLong(1)
			return int64(1)
		case "bool":
			v := g.rng.IntN(2) == 1
			g.w.Bool(v)
			return v
		case "f32":
			g.w.F32(g.rng.Float32())
			return nil
		case "f64":
			g.w.F64(g.rng.Float64())
			return nil
		case "UUID":
			g.w.UUID(p.UUID{1})
			return nil
		case "lpVec3": // the zero vector
			g.w.Byte(0)
			return nil
		case "restBuffer":
			g.w.Bytes([]byte{1, 2})
			return nil
		case "compressedNbt": // none
			g.w.I16(-1)
			return nil
		case "nbt", "optionalNbt", "anonymousNbt", "anonOptionalNbt":
			g.w.Byte(0)
			return nil
		}
		def, ok := g.s.types[name]
		if !ok || def == "native" {
			panic("unknown type " + name)
		}
		return g.value(def, sc, arg)
	}
	l := typ.([]any)
	kind, opt := l[0].(string), l[1]
	m, _ := opt.(map[string]any)
	length := func() int {
		if f, ok := m["count"].(float64); ok {
			return int(f)
		}
		n := g.rng.IntN(3)
		g.int(m["countType"], int64(n))
		return n
	}
	switch kind {
	case "pstring":
		n := length()
		for range n {
			g.w.Byte('a' + byte(g.rng.IntN(26)))
		}
		return "x"
	case "buffer":
		g.w.Bytes(make([]byte, length()))
		return nil
	case "option":
		v := g.rng.IntN(2) == 1
		g.w.Bool(v)
		if v {
			g.value(opt, sc, arg)
		}
		return nil
	case "mapper":
		var keys []int
		for k := range m["mappings"].(map[string]any) {
			n, _ := strconv.ParseInt(k, 0, 64)
			keys = append(keys, int(n))
		}
		v := int64(keys[g.rng.IntN(len(keys))])
		g.int(m["type"], v)
		return m["mappings"].(map[string]any)[strconv.FormatInt(v, 10)]
	case "array":
		for range length() {
			g.value(m["type"], sc, arg)
		}
		return nil
	case "container":
		c := &scope{vals: map[string]any{}, parent: sc}
		for _, f := range opt.([]any) {
			field := f.(map[string]any)
			v := g.value(field["type"], c, arg)
			if field["anon"] != true {
				c.vals[field["name"].(string)] = v
			} else if inner, ok := v.(map[string]any); ok {
				for k, x := range inner {
					c.vals[k] = x
				}
			}
		}
		return c.vals
	case "switch":
		key := arg
		if cmp := m["compareTo"].(string); cmp != "$compareTo" {
			key = sc.find(cmp)
		}
		t, ok := m["fields"].(map[string]any)[toString(key)]
		if !ok {
			if t, ok = m["default"]; !ok {
				t = "void"
			}
		}
		return g.value(t, sc, arg)
	case "bitfield":
		bits := 0
		for _, f := range opt.([]any) {
			bits += int(f.(map[string]any)["size"].(float64))
		}
		g.w.Bytes(make([]byte, bits/8))
		return map[string]any{}
	case "bitflags":
		g.int(m["type"], 0)
		flags := map[string]any{}
		for _, f := range m["flags"].([]any) {
			flags[f.(string)] = false
		}
		return flags
	}
	panic("unknown kind " + kind)
}

func toString(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case int64:
		return strconv.FormatInt(x, 10)
	case bool:
		return strconv.FormatBool(x)
	}
	return ""
}

// Schema of the serverbound play packets of a release, read from path.
type Serverbound struct{ s *schema }

// LoadServerbound reads a minecraft-data protocol.json.
func LoadServerbound(t *testing.T, path string) Serverbound {
	t.Helper()
	b, err := readFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Types map[string]any
		Play  struct {
			ToServer struct{ Types map[string]any }
		}
	}
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	s := &schema{types: f.Types}
	for k, v := range f.Play.ToServer.Types {
		s.types[k] = v
	}
	return Serverbound{s}
}

// Random is the body of a random, small and valid packet of a name, false if
// the release has none.
func (s Serverbound) Random(t *testing.T, name string, rng *rand.Rand) (body []byte, ok bool) {
	t.Helper()
	def, ok := s.s.types["packet_"+name]
	if !ok {
		return nil, false
	}
	defer func() {
		if x := recover(); x != nil {
			t.Fatalf("%s: %v", name, x)
		}
	}()
	g := &writer{s: s.s, rng: rng}
	g.value(def, nil, nil)
	return g.w.B, true
}

// Prefix turns a 1.21.5 Slot with items into the Untrusted Slot of the creative
// inventory, whose components carry their length. The schema finds where each
// one ends.
func (s Serverbound) Prefix(t *testing.T, slot []byte) []byte {
	t.Helper()
	r, w := &p.Reader{B: slot}, &p.Writer{}
	w.VarInt(r.VarInt()) // count
	w.VarInt(r.VarInt()) // item
	added, removed := r.VarInt(), r.VarInt()
	w.VarInt(added)
	w.VarInt(removed)
	for range added {
		whole := r.B
		id := r.VarInt()
		at := len(r.B)
		data := r.B
		r.B = whole
		s.s.read(r, "SlotComponent", &scope{vals: map[string]any{}}, nil)
		if r.Err != nil {
			t.Fatalf("component %d of %x: %v", id, slot, r.Err)
		}
		w.VarInt(id)
		w.VarInt(int32(at - len(r.B)))
		w.Bytes(data[:at-len(r.B)])
	}
	w.Bytes(r.B)
	return w.B
}
