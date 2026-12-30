package server

import (
	"testing"

	"github.com/ogudf/guilan/protocol"
)

func TestMoveToRefusals(t *testing.T) {
	_, w := stopped(t, Options{})
	other, _ := stopped(t, Options{Refuse: func(n string) string {
		if n == "Ana" {
			return "banido"
		}
		return ""
	}})
	p, _ := add(w, "Ana")
	if err := p.MoveTo(other); err == nil {
		t.Fatal("a virtual connection cannot move")
	}
}

func TestTrackClientState(t *testing.T) {
	_, w := stopped(t, Options{})
	p, l := add(w, "Ana")
	p.Send(&protocol.Teams{Name: "red", Mode: 0})
	p.Send(&protocol.Teams{Name: "blue", Mode: 0})
	p.Send(&protocol.Teams{Name: "blue", Mode: 1})
	p.Send(&protocol.ScoreboardObjective{Name: "side", Mode: 0})
	l.got = nil
	// Leaving for another server removes what the client still has.
	p.resetClient()
	teams, boards := sent[*protocol.Teams](l), sent[*protocol.ScoreboardObjective](l)
	if len(teams) != 1 || teams[0].Name != "red" || len(boards) != 1 || boards[0].Mode != 1 {
		t.Fatal(teams, boards)
	}
}

func TestForgetAndFree(t *testing.T) {
	s, w := stopped(t, Options{})
	release, _ := s.ReserveName("Bia")
	defer release()
	s.forget("BIA")
	if _, ok := s.names["bia"]; ok {
		t.Fatal("reservation kept")
	}
	p, _ := add(w, "Ana")
	s.forget("Ana") // a registered player stays
	if s.names["ana"] != p || s.joined != 1 {
		t.Fatal("forgot a player")
	}
	s.free(p)
	s.free(p)
	if s.joined != 0 {
		t.Fatal(s.joined)
	}
}
