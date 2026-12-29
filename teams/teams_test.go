package teams_test

import (
	"slices"
	"testing"
	"time"

	"github.com/ogudf/guilan"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/teams"
	"github.com/ogudf/guilan/testbot"
	"github.com/ogudf/guilan/world"
)

func TestTeams(t *testing.T) {
	var m *teams.Manager
	h, err := guilan.Start(guilan.Config{Addr: "127.0.0.1:0", Setup: func(s *server.Server) error {
		m = teams.Attach(s)
		_, err := s.NewWorld("spawn", world.NewFlat(8, 64))
		return err
	}})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Stop(protocol.T("fim"), 3*time.Second)

	for _, bad := range []teams.Options{{Color: "rosa"}, {NameTag: "x"}, {Collision: "x"}} {
		if m.Create("x", bad) == nil {
			t.Errorf("accepted %+v", bad)
		}
	}
	if err := m.Create("red", teams.Options{Color: "red"}); err != nil {
		t.Fatal(err)
	}
	if err := m.Create("blue", teams.Options{Color: "blue", FriendlyFire: true}); err != nil {
		t.Fatal(err)
	}
	if m.Create("red", teams.Options{}) == nil || m.Join("none", "Ana") == nil {
		t.Fatal("accepted a duplicate or missing team")
	}
	if err := m.Join("red", "Ana", "Bia"); err != nil {
		t.Fatal(err)
	}
	if m.CanHurt("Ana", "Bia") || !m.CanHurt("Ana", "Ana") || !m.CanHurt("Ana", "Caio") {
		t.Error("friendly fire off")
	}
	m.Join("blue", "Ana", "Bia")
	if !m.CanHurt("Ana", "Bia") {
		t.Error("friendly fire on")
	}
	if red, _ := m.Get("red"); len(red.Members) != 0 {
		t.Error("members did not move", red.Members)
	}
	m.Leave("Bia", "Caio")
	if b, ok := m.Of("Ana"); !ok || b.Name != "blue" || !slices.Equal(b.Members, []string{"Ana"}) {
		t.Error("of", b)
	}

	// A player joining receives the teams and stays connected.
	b, err := testbot.Dial(h.Addr(), testbot.Options{Name: "Ana"})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	if err := b.Spawned(); err != nil {
		t.Fatal(err)
	}
	if !m.Remove("blue") || m.Remove("blue") {
		t.Error("remove")
	}
	if _, ok := m.Of("Ana"); ok || len(m.All()) != 1 {
		t.Error("removal left state behind")
	}
}
