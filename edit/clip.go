package edit

import (
	"compress/gzip"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/world"
)

type pos = protocol.BlockPos

// box is an inclusive region, min <= max.
type box struct{ min, max pos }

func newBox(a, b pos) box {
	return box{pos{X: min(a.X, b.X), Y: min(a.Y, b.Y), Z: min(a.Z, b.Z)}, pos{X: max(a.X, b.X), Y: max(a.Y, b.Y), Z: max(a.Z, b.Z)}}
}

func (b box) size() (x, y, z int) {
	return int(b.max.X-b.min.X) + 1, int(b.max.Y-b.min.Y) + 1, int(b.max.Z-b.min.Z) + 1
}

func (b box) volume() int64 {
	x, y, z := b.size()
	return int64(x) * int64(y) * int64(z)
}

// clampY cuts the box to the height of a world.
func (b box) clampY() box {
	b.min.Y, b.max.Y = max(b.min.Y, 0), min(b.max.Y, world.Height-1)
	return b
}

// at is the i-th position, x fastest, then z, then y.
func (b box) at(i int64) pos {
	x, _, z := b.size()
	area := int64(x) * int64(z)
	return pos{X: b.min.X + int32(i%int64(x)), Y: b.min.Y + int32(i/area), Z: b.min.Z + int32(i%area/int64(x))}
}

func (b box) contains(p pos) bool {
	return p.X >= b.min.X && p.X <= b.max.X && p.Y >= b.min.Y && p.Y <= b.max.Y && p.Z >= b.min.Z && p.Z <= b.max.Z
}

// clip is a copied region, placed relative to an origin. Immutable.
type clip struct {
	offset pos // of the min corner, from the origin
	sx, sy int
	sz     int
	states []uint16 // box.at order
}

// fits reports whether a region of n blocks fits in memory (2 bytes each), the
// only limit of a copy.
func fits(n int64) bool { return n >= 0 && n < freeMemory()/4 }

func (c *clip) index(x, y, z int32) int { return (int(y)*c.sz+int(z))*c.sx + int(x) }

// value is the block of the clip at an offset from its min corner.
func (c *clip) value(x, y, z int32) uint16 { return c.states[c.index(x, y, z)] }

// copyClip fills a clip from get, which must be safe for concurrent use.
func copyClip(get func(pos) uint16, b box, origin pos) *clip {
	c := &clip{offset: pos{X: b.min.X - origin.X, Y: b.min.Y - origin.Y, Z: b.min.Z - origin.Z}}
	c.sx, c.sy, c.sz = b.size()
	c.states = make([]uint16, b.volume())
	chunked(len(c.states), func(i int) { c.states[i] = get(b.at(int64(i))) })
	return c
}

// chunked is parallel in ranges, for cheap work on many items.
func chunked(n int, f func(int)) {
	const size = 1 << 14
	parallel((n+size-1)/size, func(k int) {
		for i := k * size; i < min(n, (k+1)*size); i++ {
			f(i)
		}
	})
}

// region is where the clip lands for an origin.
func (c *clip) region(origin pos) box {
	a := pos{X: origin.X + c.offset.X, Y: origin.Y + c.offset.Y, Z: origin.Z + c.offset.Z}
	return box{a, pos{X: a.X + int32(c.sx) - 1, Y: a.Y + int32(c.sy) - 1, Z: a.Z + int32(c.sz) - 1}}
}

// apply returns the clip rotated or mirrored around the origin.
func (c *clip) apply(t transform) *clip {
	src := c.region(pos{})
	ax, ay, az := t.pos(src.min.X, src.min.Y, src.min.Z)
	bx, by, bz := t.pos(src.max.X, src.max.Y, src.max.Z)
	dst := newBox(pos{X: ax, Y: ay, Z: az}, pos{X: bx, Y: by, Z: bz})
	n := &clip{offset: dst.min, states: make([]uint16, len(c.states))}
	n.sx, n.sy, n.sz = dst.size()
	// Turn each kind of block only once.
	table, done := make([]uint16, mcdata.States()), make([]bool, mcdata.States())
	for _, s := range c.states {
		if !done[s] {
			table[s], done[s] = t.state(s), true
		}
	}
	chunked(len(c.states), func(i int) {
		p := src.at(int64(i))
		x, y, z := t.pos(p.X, p.Y, p.Z)
		n.states[n.index(x-dst.min.X, y-dst.min.Y, z-dst.min.Z)] = table[c.states[i]]
	})
	return n
}

// schematic is the file of a clip: gzipped JSON, blocks by name so that it
// survives ID changes.
type schematic struct {
	Offset  [3]int32 `json:"offset"`
	Size    [3]int   `json:"size"`
	Palette []string `json:"palette"`
	Runs    [][2]int `json:"runs"` // count, palette index
}

func (c *clip) save(path string) error {
	s := schematic{Offset: [3]int32{c.offset.X, c.offset.Y, c.offset.Z}, Size: [3]int{c.sx, c.sy, c.sz}}
	index := map[uint16]int{}
	for _, state := range c.states {
		i, ok := index[state]
		if !ok {
			i = len(s.Palette)
			index[state] = i
			s.Palette = append(s.Palette, mcdata.Spec(state))
		}
		if n := len(s.Runs); n > 0 && s.Runs[n-1][1] == i {
			s.Runs[n-1][0]++
		} else {
			s.Runs = append(s.Runs, [2]int{1, i})
		}
	}
	return writeFile(path, func(w io.Writer) error {
		z := gzip.NewWriter(w)
		if err := json.NewEncoder(z).Encode(s); err != nil {
			return err
		}
		return z.Close()
	})
}

var errSchematic = errors.New("esquema corrompido ou maior que a memória")

func loadClip(path string) (*clip, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		return nil, errSchematic
	}
	var s schematic
	if json.NewDecoder(z).Decode(&s) != nil {
		return nil, errSchematic
	}
	c := &clip{offset: pos{X: s.Offset[0], Y: s.Offset[1], Z: s.Offset[2]}, sx: s.Size[0], sy: s.Size[1], sz: s.Size[2]}
	for _, n := range s.Size {
		if n < 1 || n > 1<<26 {
			return nil, errSchematic
		}
	}
	for _, n := range s.Offset {
		if n < -1e6 || n > 1e6 {
			return nil, errSchematic
		}
	}
	if s.Size[1] > 1<<10 {
		return nil, errSchematic
	}
	volume := c.region(pos{}).volume()
	total := int(volume)
	if !fits(volume) {
		return nil, errSchematic
	}
	palette := make([]uint16, len(s.Palette))
	for i, spec := range s.Palette {
		if palette[i], err = parseBlock(spec, ""); err != nil {
			return nil, err
		}
	}
	c.states = make([]uint16, 0, total)
	for _, r := range s.Runs {
		if r[0] < 1 || r[0] > total-len(c.states) || r[1] < 0 || r[1] >= len(palette) {
			return nil, errSchematic
		}
		for range r[0] {
			c.states = append(c.states, palette[r[1]])
		}
	}
	if len(c.states) != total {
		return nil, errSchematic
	}
	return c, nil
}

// writeFile replaces path only after write succeeds.
func writeFile(path string, write func(io.Writer) error) (err error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	defer func() {
		f.Close()
		if err != nil {
			os.Remove(f.Name())
		}
	}()
	if err := write(f); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
