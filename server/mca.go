package server

import (
	"fmt"

	"github.com/ogudf/guilan/world"
)

// LoadWorld creates a world from a region file or a world folder (Anvil, see
// DOC/MCA.md), logging what could not be kept. It reads the disk: call it at
// setup or outside the world goroutines.
func (s *Server) LoadWorld(name, path string) (*World, error) {
	blocks, info, err := world.LoadMCA(path)
	if err != nil {
		return nil, err
	}
	if info.Unknown > 0 || info.Clipped > 0 || info.Partial > 0 {
		s.log.Warn("world loaded with losses", "path", path, "unknownBlocks", info.Unknown,
			"names", info.UnknownNames, "outsideHeight", info.Clipped, "unfinishedChunks", info.Partial)
	}
	return s.NewWorld(name, blocks)
}

// SaveMCA saves the blocks and spawn of the world to path (see
// world.World.SaveMCA). The copy is taken on the world goroutine and written on
// another one, which then calls done (may be nil). False, without calling done,
// if the world is gone. Do not save to the same path concurrently.
func (w *World) SaveMCA(path string, done func(error)) bool {
	return w.Post(func() {
		c := w.Blocks.Clone()
		go func() {
			var err error
			defer func() {
				if r := recover(); r != nil {
					err = fmt.Errorf("server: panic saving world: %v", r)
				}
				if err != nil {
					w.s.log.Error("saving world", "world", w.name, "err", err)
				}
				if done != nil {
					done(err)
				}
			}()
			err = c.SaveMCA(path)
		}()
	})
}
