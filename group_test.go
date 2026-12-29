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

// A player moves to another server and back on the same connection.
func TestGroupMove(t *testing.T) {
	g := guilan.NewGroup()
	quits := make(chan string, 8)
	start := func(name, other string) *guilan.Host {
		h, err := guilan.Start(guilan.Config{Addr: "127.0.0.1:0", Group: g, Name: name,
			Links: []guilan.Link{{Command: other, To: other}},
			Setup: func(s *server.Server) error {
				s.Hooks.Quit = append(s.Hooks.Quit, func(*server.Player) { quits <- name })
				_, err := s.NewWorld(name, world.NewFlat(32, 64))
				return err
			}})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { h.Stop(protocol.T("fim"), 3*time.Second) })
		return h
	}
	a, b := start("a", "b"), start("b", "a")
	bot, err := testbot.Dial(a.Addr(), testbot.Options{Name: "Ana"})
	if err != nil {
		t.Fatal(err)
	}
	defer bot.Close()
	if err := bot.Spawned(); err != nil {
		t.Fatal(err)
	}
	eventually := func(what string, ok func() bool) {
		t.Helper()
		for end := time.Now().Add(10 * time.Second); !ok(); {
			if time.Now().After(end) {
				t.Fatal(what, "never happened; kicked:", bot.Kicked)
			}
			// Keeps reading, so that teleports are confirmed.
			bot.Wait(20*time.Millisecond, func() bool { return false })
		}
	}
	on := func(h *guilan.Host, world string) func() bool {
		return func() bool {
			p := h.Server.Player("Ana")
			return p != nil && p.World() != nil && p.World().Name() == "guilan:"+world
		}
	}
	eventually("arrival", on(a, "a"))
	id := a.Server.Player("Ana").EntityID()
	for range 2 {
		bot.Chat("/b")
		eventually("move to b", on(b, "b"))
		if a.Server.Player("Ana") != nil || <-quits != "a" || b.Server.Player("Ana").EntityID() != id {
			t.Fatal("not handed over")
		}
		// The nick is taken on every server while the connection lasts.
		for _, h := range []*guilan.Host{a, b} {
			if o, err := testbot.Dial(h.Addr(), testbot.Options{Name: "Ana"}); err == nil {
				o.Close()
				t.Fatal("same nick joined twice")
			}
		}
		bot.Chat("/a")
		eventually("move back", on(a, "a"))
		if b.Server.Player("Ana") != nil || <-quits != "b" {
			t.Fatal("not handed back")
		}
	}
	bot.Chat("/b")
	eventually("move to b", on(b, "b"))
	<-quits
	bot.Close()
	eventually("disconnect", func() bool { return b.Server.Player("Ana") == nil })
	again, err := testbot.Dial(a.Addr(), testbot.Options{Name: "Ana"})
	if err != nil {
		t.Fatal("nick still taken:", err)
	}
	again.Close()
}
