package server

import (
	"slices"
	"strings"
	"testing"

	"github.com/ogudf/guilan/protocol"
)

func TestCommandDispatch(t *testing.T) {
	s, w := stopped(t, Options{IsOp: func(n string) bool { return n == "Op" }})
	p, _ := add(w, "Ana")
	op, _ := add(w, "Op")
	var got *CommandContext
	s.Commands.Register(Command{Name: "Voar", Aliases: []string{"fly"}, OpOnly: true, Run: func(c *CommandContext) { got = c }})
	s.Commands.Register(Command{Name: "eu", PlayerOnly: true, Run: func(c *CommandContext) { got = c }})
	var replies []string
	reply := func(m protocol.Text) { replies = append(replies, m.Plain()) }
	run := func(p *Player, line string) bool {
		got = nil
		s.Commands.dispatch(p, line, reply)
		return got != nil
	}
	if run(p, "voar") || !run(op, "/FLY a  b ") || got.Name != "fly" || got.Line != "a  b" || !slices.Equal(got.Args, []string{"a", "b"}) {
		t.Fatalf("permissions and parsing: %+v", got)
	}
	if !run(nil, "voar") || run(nil, "eu") || run(p, "nada") {
		t.Fatal("console and unknown")
	}
	if len(replies) != 3 {
		t.Fatal(replies)
	}
	replies = nil
	run(p, "ajuda")
	if all := strings.Join(replies, "\n"); strings.Contains(all, "Voar") || !strings.Contains(all, "/eu") {
		t.Fatal(all)
	}
	if d := s.Commands.declaration(p).Commands; slices.Contains(d, "fly") || !slices.IsSorted(d) {
		t.Fatal(d)
	}
}

func TestCommandComplete(t *testing.T) {
	s, w := stopped(t, Options{})
	p, l := add(w, "Ana")
	add(w, "Beto")
	hidden, _ := add(w, "Bia")
	s.Hooks.Listed = append(s.Hooks.Listed, func(_, o *Player) bool { return o != hidden })
	s.Commands.Register(Command{Name: "tell", Run: func(*CommandContext) {}})
	s.Commands.Register(Command{Name: "login", Secret: true, Run: func(*CommandContext) {}})
	ask := func(text string) *protocol.TabCompleteResponse {
		l.got = nil
		s.Commands.complete(p, &protocol.TabCompleteRequest{Transaction: 4, Text: text})
		if r := sent[*protocol.TabCompleteResponse](l); len(r) == 1 {
			return r[0]
		}
		return nil
	}
	if r := ask("/tell b"); r == nil || r.Transaction != 4 || r.Start != 6 || r.Length != 1 || !slices.Equal(r.Matches, []string{"Beto"}) {
		t.Fatalf("%+v", r)
	}
	if r := ask("/login "); r == nil || r.Matches != nil {
		t.Fatal("secret command suggested names", r)
	}
	if ask("plain") != nil || ask("/te") != nil || ask("/nada x") != nil {
		t.Fatal("answered what it should not")
	}
	l.protocol = 340 // before the command tree
	if r := ask("/te"); r == nil || !slices.Equal(r.Matches, []string{"tell"}) {
		t.Fatalf("%+v", r)
	}
}

func TestCleanChat(t *testing.T) {
	if got := cleanChat("  §ca\x00b\n "); got != "cab" {
		t.Fatalf("%q", got)
	}
	if utf16Len("a😀") != 3 {
		t.Fatal("surrogate pair")
	}
}

func TestCommandAddAndEvent(t *testing.T) {
	s, _ := stopped(t, Options{})
	ran := ""
	run := func(c *CommandContext) { ran = c.Name }
	s.Commands.Register(Command{Name: "casa", Run: run})
	added, remove := s.Commands.Add(Command{Name: "casa", Secret: true, Run: run}, "casa", "Lar:casa")
	if !slices.Equal(added, []string{"lar:casa"}) || s.Commands.lookup("lar:casa").Name != "lar:casa" {
		t.Fatal(added)
	}
	var seen CommandEvent
	s.Hooks.Command = append(s.Hooks.Command, func(e *CommandEvent) { seen, e.Cancelled = *e, e.Name == "casa" })
	dispatch := func(line string) { ran = ""; s.Commands.dispatch(nil, line, func(protocol.Text) {}) }
	if dispatch("casa x"); ran != "" || seen.Line != "x" {
		t.Fatal("not cancelled", ran, seen)
	}
	if dispatch("lar:casa senha"); ran != "lar:casa" || seen.Line != "" {
		t.Fatal("secret arguments in the event", ran, seen)
	}
	remove()
	if s.Commands.lookup("lar:casa") != nil || s.Commands.lookup("casa") == nil {
		t.Fatal("remove")
	}
}
