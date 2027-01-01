package plugin_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ogudf/guilan/plugin"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

func TestTakenWithoutNamespace(t *testing.T) {
	s, m := start(t)
	api := say("x", "plugins", "x")
	api.NoNamespace = true
	api.OnEnable = func(c *plugin.Context) error {
		c.OnUnload(func() {})
		return c.Command(server.Command{Name: "plugins", Run: func(*server.CommandContext) {}})
	}
	if err := m.Load(api); err == nil || len(s.Plugins()) != 0 {
		t.Fatal("loaded over a taken command", err)
	}
}

func TestTimersAndEvents(t *testing.T) {
	s, m := start(t)
	fired := make(chan struct{}, 100)
	var ctx *plugin.Context
	err := m.Load(plugin.Api{Name: "t", OnEnable: func(c *plugin.Context) error {
		ctx = c
		c.Every(1, func() {
			select {
			case fired <- struct{}{}:
			default:
			}
		})
		c.OnCommand(func(e *server.CommandEvent) bool { panic("isolado") })
		c.OnCommand(func(e *server.CommandEvent) bool { return e.Command != "version" })
		return nil
	}})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-fired:
	case <-time.After(5 * time.Second):
		t.Fatal("timer")
	}
	if console(s, "ver") != "" || console(s, "plugins") == "" {
		t.Fatal("cancel")
	}
	if err := m.Unload("t"); err != nil {
		t.Fatal(err)
	}
	console(s, "plugins") // lets the coordinator drop the timer
	for len(fired) > 0 {
		<-fired
	}
	time.Sleep(200 * time.Millisecond)
	if len(fired) > 0 || ctx.Context().Err() == nil || console(s, "ver") == "" {
		t.Fatal("still active after unload")
	}
}

func TestGameWithoutPlugin(t *testing.T) {
	s, m := start(t)
	g := m.Game()
	heard := ""
	g.OnCommand(func(e *server.CommandEvent) bool { heard += e.Name; return true })
	if err := g.Command(server.Command{Name: "oi", Run: func(x *server.CommandContext) { x.Reply(protocol.T("oi")) }}); err != nil {
		t.Fatal(err)
	}
	if console(s, "oi") != "oi" || heard != "oi" || len(s.Plugins()) != 0 {
		t.Fatal(heard)
	}
	if g.Command(server.Command{Name: "oi", Run: func(*server.CommandContext) {}}) == nil {
		t.Fatal("taken name accepted")
	}
	m.Close()
	if !strings.Contains(console(s, "oi"), "desconhecido") {
		t.Fatal("still there after Close")
	}
}

func TestAsync(t *testing.T) {
	_, m := start(t)
	g := m.Game()
	done := make(chan struct{})
	if !g.Async(func(context.Context) { close(done) }) {
		t.Fatal("refused")
	}
	<-done
	m.Close()
	if g.Async(func(context.Context) {}) {
		t.Fatal("ran after Close")
	}
}
