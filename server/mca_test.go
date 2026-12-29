package server

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/world"
)

func TestSaveLoadWorld(t *testing.T) {
	s := New(Options{})
	w, err := s.NewWorld("a", world.NewFlat(4, 64))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	defer s.Stop(protocol.Text{}, time.Second)
	path := filepath.Join(t.TempDir(), "a")
	done := make(chan error, 1)
	if !w.SaveMCA(path, func(err error) { done <- err }) {
		t.Fatal("não enfileirou")
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timeout")
	}
	c, err := s.LoadWorld("b", path)
	if err != nil {
		t.Fatal(err)
	}
	if c.Blocks.Block(protocol.BlockPos{Y: 64}) == 0 || c.Blocks.Spawn != w.Blocks.Spawn {
		t.Fatal("mundo diferente")
	}
}
