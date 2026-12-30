package server

import (
	"testing"

	"github.com/ogudf/guilan/protocol"
)

func TestVirtualPlayer(t *testing.T) {
	s, w := stopped(t, Options{ReservedNames: []string{"Bot"}})
	p, err := s.AddVirtualPlayer("Bot", nil, w, protocol.Location{}, protocol.Creative)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"Bot", "no spaces"} {
		if _, err := s.AddVirtualPlayer(n, nil, w, protocol.Location{}, protocol.Creative); err == nil {
			t.Error("accepted", n)
		}
	}
	drain(s.coord)
	drain(w.actor)
	if !p.Virtual() || p.World() != w || p.GameMode() != protocol.Creative || s.joined != 0 || p.IP() == "10.0.0.1" {
		t.Fatal("not joined")
	}
	if !p.Input(&protocol.ArmSwing{}) || s.Status().Online != 0 {
		t.Fatal("input and status")
	}
	p.Kick(protocol.T("fim"))
	p.Kick(protocol.T("fim"))
	if !p.closed.Load() {
		t.Fatal("not closed")
	}
}
