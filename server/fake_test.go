package server

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/world"
)

func TestFakeBlocks(t *testing.T) {
	_, w := stopped(t, Options{})
	p, l := add(w, "Ana")
	at := w.Blocks.Spawn.Block()
	fake := mcdata.State("glass")
	p.SetFakeBlock(at, fake)
	if w.Block(at) == fake {
		t.Fatal("changed the world")
	}
	c, other := world.Of(at), world.Of(at.Add(64, 0, 0))
	l.got = nil
	p.sendFakes(&other)
	p.sendFakes(&c)
	p.sendFakes(nil)
	if got := sent[*protocol.BlockChange](l); len(got) != 2 || got[0].State != fake {
		t.Fatal(got)
	}
	l.got = nil
	p.ClearFakeBlock(at)
	p.ClearFakeBlock(at)
	if got := sent[*protocol.BlockChange](l); len(got) != 1 || got[0].State != w.Block(at) {
		t.Fatal(got)
	}
}
