package world

import "github.com/ogudf/guilan/protocol"

// Section returns the 16x16x16 section at section coordinates (y 0..15) as an
// immutable view, nil if it is all air and was never written. Later writes copy
// it first, so it may be read from other goroutines.
func (w *World) Section(x, y, z int32) *protocol.ChunkSection {
	c := w.chunks[ChunkPos{x, z}]
	if c == nil || y < 0 || y >= 16 {
		return nil
	}
	s := c.sections[y]
	if s != nil && !s.Shared {
		s.Shared = true
	}
	return s
}

// PutSection replaces a whole section (nil = air), which the world now owns.
// Unlike SetBlock it records no changes: the caller tells the players.
func (w *World) PutSection(x, y, z int32, s *protocol.ChunkSection) {
	if y < 0 || y >= 16 {
		return
	}
	p := ChunkPos{x, z}
	c := w.chunks[p]
	if c == nil {
		if s == nil {
			return
		}
		c = &chunk{}
		w.chunks[p] = c
	}
	c.sections[y] = s
	w.forgetLight(p)
}

// Sections lists the section coordinates that hold data.
func (w *World) Sections() (out []protocol.BlockPos) {
	for p, c := range w.chunks {
		for y, s := range c.sections {
			if s != nil {
				out = append(out, protocol.BlockPos{X: p.X, Y: int32(y), Z: p.Z})
			}
		}
	}
	return out
}
