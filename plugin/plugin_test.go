package plugin_test

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ogudf/guilan/plugin"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/world"
)

func start(t *testing.T) (*server.Server, *plugin.Manager) {
	s := server.New(server.Options{})
	if _, err := s.NewWorld("spawn", world.NewFlat(8, 64)); err != nil {
		t.Fatal(err)
	}
	m := plugin.New(plugin.Env{Server: s})
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { m.Close(); s.Stop(protocol.T("fim"), time.Second) })
	return s, m
}

func console(s *server.Server, line string) string {
	ch := make(chan string, 16)
	s.Execute(line, func(t protocol.Text) { ch <- t.Plain() })
	done := make(chan struct{})
	s.Post(func() { close(done) })
	<-done
	var out []string
	for len(ch) > 0 {
		out = append(out, <-ch)
	}
	return strings.Join(out, "\n")
}

func say(name, cmd, answer string) plugin.Api {
	return plugin.Api{Name: name, Version: "1.0", OnEnable: func(c *plugin.Context) error {
		return c.Command(server.Command{Name: cmd, Aliases: []string{cmd + "2"},
			Run: func(x *server.CommandContext) { x.Reply(protocol.T(answer)) }})
	}}
}

func TestCommandsAndList(t *testing.T) {
	s, m := start(t)
	s.Commands.Register(server.Command{Name: "casa", Run: func(x *server.CommandContext) { x.Reply(protocol.T("jogo")) }})
	only := say("Curto", "curto", "c")
	only.NoNamespace = true
	if err := m.Load(say("Lar", "casa", "plugin"), only); err != nil {
		t.Fatal(err)
	}
	for line, want := range map[string]string{
		"casa": "jogo", "lar:casa": "plugin", "casa2": "plugin", "lar:casa2": "plugin",
		"curto": "c", "curto2": "c", "version lar": "Lar versão 1.0",
		"plugins": "Plugins (2): Curto, Lar",
	} {
		if got := console(s, line); got != want {
			t.Errorf("%s: %q, want %q", line, got, want)
		}
	}
	if got := console(s, "curto:curto"); !strings.Contains(got, "desconhecido") {
		t.Error("namespace not disabled:", got)
	}
	if err := m.Unload("lar"); err != nil {
		t.Fatal(err)
	}
	if console(s, "casa") != "jogo" || !strings.Contains(console(s, "casa2"), "desconhecido") || len(s.Plugins()) != 1 {
		t.Error("unload")
	}
}

func TestLifecycle(t *testing.T) {
	s, m := start(t)
	var order []string
	mk := func(name string, deps ...string) plugin.Api {
		return plugin.Api{Name: name, Depends: deps, OnEnable: func(c *plugin.Context) error {
			order = append(order, "+"+name)
			c.OnUnload(func() { order = append(order, "-"+name) })
			return nil
		}}
	}
	if m.Load(mk("a", "nada")) == nil || m.Load(mk("a", "b"), mk("b", "a")) == nil || m.Load(mk("a b")) == nil {
		t.Fatal("bad batch accepted")
	}
	if err := m.Load(mk("a", "B"), mk("b")); err != nil {
		t.Fatal(err)
	}
	if m.Load(mk("A")) == nil || m.Unload("b") == nil {
		t.Fatal("duplicate or dependency unload accepted")
	}
	failing := plugin.Api{Name: "f", OnEnable: func(c *plugin.Context) error {
		c.OnUnload(func() { order = append(order, "-f") })
		return errors.New("não")
	}}
	panics := plugin.Api{Name: "p", OnEnable: func(*plugin.Context) error { panic("ai") }}
	if m.Load(failing) == nil || m.Load(panics) == nil {
		t.Fatal("failure accepted")
	}
	m.Close()
	if want := []string{"+b", "+a", "-f", "-a", "-b"}; !slices.Equal(order, want) {
		t.Fatal(order)
	}
	if m.Load(mk("c")) == nil || len(s.Plugins()) != 0 {
		t.Fatal("loaded after Close")
	}
}
