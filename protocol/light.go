package protocol

// LightSections counts the light layers of a column: its 16 sections plus one
// below and one above the world.
const LightSections = 18

// LightArray holds one 4 bit level per block of a section, index y<<8|z<<4|x
// with the even index in the low nibble.
type LightArray [2048]byte

// ChunkLight is the light of a chunk column; index 0 is below the world, so
// section i is at i+1. A nil array is all dark. It is read only once sent.
type ChunkLight struct {
	Sky, Block [LightSections]*LightArray
}

// FullSky and Dark are the arrays of one level throughout, to be shared.
var (
	FullSky = func() *LightArray {
		var a LightArray
		for i := range a {
			a[i] = 0xff
		}
		return &a
	}()
	Dark = &LightArray{}
)

var fullBright = func() *ChunkLight {
	l := &ChunkLight{}
	for i := range l.Sky {
		l.Sky[i] = FullSky
	}
	return l
}()

// Lighting is the light to send with the chunk: full sky light when it has none.
func (d *ChunkData) Lighting() *ChunkLight {
	if d.Light != nil {
		return d.Light
	}
	return fullBright
}

// Section returns the sky and block light of section i (0 to 15).
func (l *ChunkLight) Section(i int) (sky, block *LightArray) {
	sky, block = l.Sky[i+1], l.Block[i+1]
	if sky == nil {
		sky = Dark
	}
	if block == nil {
		block = Dark
	}
	return sky, block
}

// Masks have bit i set when layer i has a sky or block array.
func (l *ChunkLight) Masks() (sky, block uint32) {
	for i := range LightSections {
		if l.Sky[i] != nil {
			sky |= 1 << i
		}
		if l.Block[i] != nil {
			block |= 1 << i
		}
	}
	return sky, block
}

// UpdateLight replaces the light of a chunk the client has; without Light it is
// full sky light. Before 1.14 there is no such packet: the client computes it.
type UpdateLight struct {
	X, Z  int32
	Light *ChunkLight
}

// Lighting is the light to send, as in ChunkData.
func (u *UpdateLight) Lighting() *ChunkLight { return (&ChunkData{Light: u.Light}).Lighting() }

// Equal reports whether two chunks look the same.
func (l *ChunkLight) Equal(o *ChunkLight) bool {
	same := func(a, b *LightArray) bool { return a == b || a != nil && b != nil && *a == *b }
	for i := range LightSections {
		if !same(l.Sky[i], o.Sky[i]) || !same(l.Block[i], o.Block[i]) {
			return false
		}
	}
	return true
}

// WriteArrays writes the arrays of one kind, each after its length.
func WriteArrays(w *Writer, arrays *[LightSections]*LightArray) {
	for _, a := range arrays {
		if a != nil {
			w.VarInt(int32(len(a)))
			w.Bytes(a[:])
		}
	}
}
