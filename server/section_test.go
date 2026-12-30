package server

import (
	"testing"

	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/world"
)

func TestSendChanges(t *testing.T) {
	_, w := stopped(t, Options{})
	_, l := add(w, "Ana")
	near, far := world.Of(w.Blocks.Spawn.Block()), world.Of(protocol.BlockPos{X: 1000})
	one := []protocol.BlockChange{{State: 1}}
	if w.SendChanges(near, nil) || w.SendChanges(far, one) || !w.SendChanges(near, one) {
		t.Fatal("who was told")
	}
	if !w.SendChanges(near, []protocol.BlockChange{{State: 1}, {State: 2}}) {
		t.Fatal("many")
	}
	if len(sent[*protocol.BlockChange](l)) != 1 || len(sent[*protocol.MultiBlockChange](l)) != 1 {
		t.Fatal(l.got)
	}
	w.Manual = true
	if w.SendChanges(near, one) {
		t.Fatal("manual worlds send for themselves")
	}
}
