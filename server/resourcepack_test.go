package server

import (
	"testing"
	"time"

	"github.com/ogudf/guilan/protocol"
)

func TestRequirePackAnswers(t *testing.T) {
	_, w := stopped(t, Options{})
	p, l := add(w, "Ana")
	pack := protocol.ResourcePack{ID: protocol.UUID{1}, URL: "u"}
	why := protocol.T("precisa do pacote")
	require := func() { l.kicked = nil; p.RequirePack(pack, why) }
	answer := func(id protocol.UUID, status int32) {
		p.packStatus(&protocol.ResourcePackStatus{ID: id, Status: status})
	}

	require()
	if got := sent[*protocol.ResourcePack](l); len(got) != 1 || !got[0].Required {
		t.Fatal(got)
	}
	answer(protocol.UUID{2}, protocol.PackDeclined) // another pack
	answer(pack.ID, protocol.PackAccepted)
	if l.kicked != nil {
		t.Fatal(l.kicked)
	}
	answer(pack.ID, protocol.PackFailed)
	if len(l.kicked) != 1 {
		t.Fatal("failure after accepting")
	}
	l.protocol = 758 // answers without the ID
	require()
	answer(protocol.UUID{}, protocol.PackDeclined)
	if len(l.kicked) != 1 {
		t.Fatal("old client declined")
	}
	require()
	p.RemovePack(pack.ID)
	answer(pack.ID, protocol.PackDeclined)
	if l.kicked != nil || len(sent[*protocol.ResourcePackRemove](l)) != 1 {
		t.Fatal("removed pack still required")
	}
}

func TestRequirePackTimeout(t *testing.T) {
	_, w := stopped(t, Options{PackTimeout: time.Millisecond})
	p, l := add(w, "Ana")
	kicked := make(chan struct{})
	l.onKick = func() { close(kicked) }
	p.RequirePack(protocol.ResourcePack{}, protocol.T("tarde"))
	select {
	case <-kicked: // from the timer's goroutine
	case <-time.After(10 * time.Second):
		t.Fatal("not kicked")
	}
	if len(l.kicked) != 1 {
		t.Fatal(l.kicked)
	}
}
