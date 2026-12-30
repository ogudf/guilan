package guilan_test

import (
	"strings"
	"testing"
	"time"

	"github.com/ogudf/guilan"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/world"
)

// What the console gets from a link: its command runs on the other server.
func TestLinkFromConsole(t *testing.T) {
	g := guilan.NewGroup()
	ran := make(chan string, 1)
	start := func(name string, links ...guilan.Link) *guilan.Host {
		h, err := guilan.Start(guilan.Config{Addr: "127.0.0.1:0", Group: g, Name: name, Links: links,
			Setup: func(s *server.Server) error {
				s.Commands.Register(server.Command{Name: "eco", Run: func(c *server.CommandContext) { ran <- name + " " + c.Line }})
				_, err := s.NewWorld(name, world.NewFlat(8, 64))
				return err
			}})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { h.Stop(protocol.T("fim"), 3*time.Second) })
		return h
	}
	a := start("a", guilan.Link{Command: "b", To: "b"}, guilan.Link{Command: "x", To: "gone"})
	start("b")
	replies := make(chan string, 4)
	run := func(line string) { a.Server.Execute(line, func(m protocol.Text) { replies <- m.Plain() }) }
	answer := func(c chan string, want string) {
		t.Helper()
		select {
		case got := <-c:
			if !strings.Contains(got, want) {
				t.Fatalf("got %q, want %q", got, want)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("no answer with", want)
		}
	}
	run("b eco oi")
	answer(ran, "b oi")
	run("b")
	answer(replies, "Uso: b <comando>")
	run("x eco")
	answer(replies, "fora do ar")
}
