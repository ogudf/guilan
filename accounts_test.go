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

// With accounts, a player waits in the login room, even with the database down.
func TestLoginRoom(t *testing.T) {
	h, err := guilan.Start(guilan.Config{Addr: "127.0.0.1:0", Accounts: &guilan.Accounts{DB: noDatabase},
		Setup: func(s *server.Server) error {
			_, err := s.NewWorld("spawn", world.NewFlat(8, 64))
			return err
		}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { h.Stop(protocol.T("fim"), 3*time.Second) })
	select {
	case <-h.AccountsReady():
		t.Fatal("ready without a database")
	default:
	}
	if h.DB() != nil {
		t.Fatal("database from nowhere")
	}
	bot, err := testbot.Dial(h.Addr(), testbot.Options{Name: "Ana"})
	if err != nil {
		t.Fatal(err)
	}
	defer bot.Close()
	if err := bot.Spawned(); err != nil {
		t.Fatal(err)
	}
	type state struct {
		login, verify, pending, restricted bool
	}
	got := make(chan state, 1)
	p := h.Server.Player("Ana")
	p.Do(func() {
		pending, _, left := guilan.LoginState(p)
		got <- state{guilan.InLogin(p.World()), guilan.InVerify(p.World()), pending && left > 0, p.Restricted()}
	})
	select {
	case s := <-got:
		if s != (state{login: true, pending: true, restricted: true}) {
			t.Fatalf("%+v", s)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("no answer")
	}
}

func TestRoomsAbsent(t *testing.T) {
	if guilan.InLogin(nil) || guilan.InVerify(nil) {
		t.Fatal("no world is no room")
	}
}
