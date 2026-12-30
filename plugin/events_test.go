package plugin_test

import (
	"slices"
	"testing"

	"github.com/ogudf/guilan/plugin"
	"github.com/ogudf/guilan/server"
)

// Handlers run by priority, not by the order they were added.
func TestPriority(t *testing.T) {
	s, m := start(t)
	var order []string
	g := m.Game()
	for name, at := range map[string]plugin.Priority{"monitor": plugin.Monitor, "normal": plugin.Normal,
		"lowest": plugin.Lowest, "highest": plugin.Highest} {
		g.OnCommand(func(*server.CommandEvent) { order = append(order, name) }, at)
	}
	console(s, "plugins")
	if want := []string{"lowest", "normal", "highest", "monitor"}; !slices.Equal(order, want) {
		t.Fatal(order)
	}
}

// SellEvent is a custom event, as a plugin would declare.
type SellEvent struct {
	server.Cancel
	Price int
}

func TestCustomEvent(t *testing.T) {
	_, m := start(t)
	var shop *plugin.Context
	if err := m.Load(plugin.Api{Name: "loja", OnEnable: func(c *plugin.Context) error {
		shop = c
		return nil
	}}, plugin.Api{Name: "taxa", OnEnable: func(c *plugin.Context) error {
		plugin.Listen(c, func(e *SellEvent) { e.Price *= 2 }, plugin.High)
		plugin.Listen(c, func(e *SellEvent) { e.Price++ })
		plugin.Listen(c, func(e *SellEvent) { e.Cancelled = e.Price > 100 }, plugin.Monitor)
		return nil
	}}); err != nil {
		t.Fatal(err)
	}
	if e := plugin.Call(shop, &SellEvent{Price: 10}); e.Price != 22 || e.Cancelled {
		t.Fatal(e)
	}
	if !plugin.Call(m.Game(), &SellEvent{Price: 90}).Cancelled {
		t.Fatal("not cancelled")
	}
	gone := ""
	plugin.Listen(m.Game(), func(e *plugin.PluginDisableEvent) { gone = e.Name })
	if err := m.Unload("taxa"); err != nil {
		t.Fatal(err)
	}
	if e := plugin.Call(shop, &SellEvent{Price: 10}); e.Price != 10 || gone != "taxa" {
		t.Fatal(e, gone)
	}
}

// The server's events can be called too, and On is the same as Listen.
func TestCallServerEvent(t *testing.T) {
	_, m := start(t)
	g := m.Game()
	var got []string
	g.OnChat(func(e *server.ChatEvent) { got = append(got, "on "+e.Message) })
	plugin.Listen(g, func(e *server.ChatEvent) { got = append(got, "listen "+e.Message) })
	g.OnAttack(func(*server.InteractEvent) { got = append(got, "attack") })
	g.OnInteract(func(*server.InteractEvent) { got = append(got, "interact") })
	plugin.Call(g, &server.ChatEvent{Message: "oi"})
	plugin.Call(g, &plugin.AttackEvent{})
	if want := []string{"on oi", "listen oi", "attack"}; !slices.Equal(got, want) {
		t.Fatal(got)
	}
}
