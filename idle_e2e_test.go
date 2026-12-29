package guilan_test

import (
	"testing"
	"time"

	"github.com/ogudf/guilan"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/testbot"
	"github.com/ogudf/guilan/world"
)

func TestIdleKick(t *testing.T) {
	h, err := guilan.Start(guilan.Config{Addr: "127.0.0.1:0", Server: server.Options{IdleKick: time.Second},
		Setup: func(s *server.Server) error {
			// At join: exempting after the spawn would race the idle time,
			// which a slow (-race) spawn outlasts.
			s.Hooks.Join = append(s.Hooks.Join, func(p *server.Player) { p.SetIdleExempt(p.Name() == "Protegido") })
			_, err := s.NewWorld("spawn", world.NewFlat(4, 64))
			return err
		}})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Stop(protocol.T("fim"), 2*time.Second)
	for _, name := range []string{"Parado", "Protegido"} {
		b, err := testbot.Dial(h.Addr(), testbot.Options{Name: name})
		if err != nil {
			t.Fatal(err)
		}
		defer b.Close()
		if err := b.Spawned(); err != nil {
			t.Fatal(err)
		}
	}
	time.Sleep(3 * time.Second)
	players := h.Server.Players()
	if len(players) != 1 || players[0].Name() != "Protegido" {
		var names []string
		for _, p := range players {
			names = append(names, p.Name())
		}
		t.Fatalf("online: %v, want only Protegido", names)
	}
}
