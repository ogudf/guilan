package all_test

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"

	p "github.com/ogudf/guilan/protocol"
)

// chainProtocols are the releases served by the chain.
func chainProtocols() (out []int32) {
	out = []int32{776, 777, 778, 779}
	for n := range schemas {
		out = append(out, n)
	}
	slices.Sort(out)
	return out
}

// decode requires that hostile input does not panic and that no number the
// server computes with comes out infinite or undefined.
func decode(t *testing.T, n int32, state p.State, data []byte) {
	t.Helper()
	c, _ := p.NewCodec(n)
	defer func() {
		if x := recover(); x != nil {
			t.Fatalf("%d: state %d: %x: %v", n, state, data, x)
		}
	}()
	pk, err := c.Decode(state, data)
	if err != nil && pk != nil {
		t.Fatalf("%d: %x: packet and error", n, data)
	}
	var values []float64
	switch v := pk.(type) {
	case *p.PlayerMove:
		values = []float64{v.Pos.X, v.Pos.Y, v.Pos.Z, float64(v.Yaw), float64(v.Pitch)}
	case *p.PlayerPlace:
		values = []float64{v.Cursor.X, v.Cursor.Y, v.Cursor.Z}
	case *p.UseEntity:
		values = []float64{v.Point.X, v.Point.Y, v.Point.Z}
	}
	for _, x := range values {
		if math.IsNaN(x) || math.IsInf(x, 0) {
			t.Fatalf("%d: %x: %#v", n, data, pk)
		}
	}
}

// Random bodies for every packet number, biased to the bytes that open large
// lengths and nested NBT.
func TestHostileInput(t *testing.T) {
	rng := rand.New(rand.NewPCG(2, 3))
	bytes := []byte{0, 0, 0, 1, 2, 3, 8, 9, 10, 11, 12, 0x7f, 0x80, 0xff, 0xc0, 0xed}
	for _, n := range chainProtocols() {
		for _, state := range []p.State{p.StateLogin, p.StateConfig, p.StatePlay} {
			if state == p.StateConfig && n < 764 {
				continue
			}
			for id := range 0x70 {
				for range 60 {
					data := []byte{byte(id)}
					for range rng.IntN(48) {
						if rng.IntN(4) == 0 {
							data = append(data, byte(rng.IntN(256)))
						} else {
							data = append(data, bytes[rng.IntN(len(bytes))])
						}
					}
					decode(t, n, state, data)
				}
			}
		}
	}
}

func FuzzDecode(f *testing.F) {
	for i := range chainProtocols() {
		f.Add(uint8(i), false, []byte{0})
		// A creative slot with an item and NBT, under several numbers.
		for _, id := range []byte{0x18, 0x24, 0x26, 0x28, 0x2b} {
			f.Add(uint8(i), false, []byte{id, 0, 36, 1, 1, 1, 10, 0, 0, 9, 0, 1, 'a', 10, 0, 0, 0, 1, 0, 0})
		}
	}
	protocols := chainProtocols()
	f.Fuzz(func(t *testing.T, i uint8, login bool, data []byte) {
		state := p.StatePlay
		if login {
			state = p.StateLogin
		}
		decode(t, protocols[int(i)%len(protocols)], state, data)
	})
}

// A client's item name does not keep what would act on whoever reads it, and
// its server side tag is bounded.
func TestCreativeItemIsInert(t *testing.T) {
	for _, n := range []int32{107, 404, 762, 763, 765} {
		c := chain(t, n)
		name := p.T("x").WithClick("run_command", "/op eu").WithHover(p.T("y"))
		item := p.Stack(1, 1)
		item.Name, item.Tag = &name, string(make([]byte, 40000))
		r := &p.Reader{B: sent(t, c, item)}
		back := c.Dialect().ReadSlot(c, r)
		if r.Err != nil || back.ID != 1 || back.Tag != "" || back.Name != nil && (back.Name.Click != nil || back.Name.Hover != nil) {
			t.Error(n, back.ID, len(back.Tag), back.Name, r.Err)
		}
	}
}
