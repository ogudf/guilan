package plugin_test

import (
	"slices"
	"testing"

	"github.com/ogudf/guilan/plugin"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

// Higher priorities run first and, within one, the last registered.
func TestPriority(t *testing.T) {
	s, m := start(t)
	var order []string
	stopAt := ""
	g := m.Game()
	add := func(name string, at ...plugin.Priority) {
		g.OnCommand(func(*server.CommandEvent) bool {
			order = append(order, name)
			return name != stopAt
		}, at...)
	}
	add("none 1")
	add("max", plugin.Max)
	add("normal 1", plugin.Normal)
	add("none 2", plugin.Lowest)
	add("normal 2", plugin.Normal)
	console(s, "plugins")
	if want := []string{"max", "normal 2", "normal 1", "none 2", "none 1"}; !slices.Equal(order, want) {
		t.Fatal(order)
	}
	order, stopAt = nil, "normal 2"
	e := plugin.Call(g, &server.CommandEvent{})
	if want := []string{"max", "normal 2"}; !slices.Equal(order, want) || !e.Cancelled {
		t.Fatal(order, e.Cancelled)
	}
	g.OnClick(func(*server.Player, *protocol.ClickWindow) bool { return false })
	if !plugin.Call(g, &plugin.ClickEvent{}).Handled {
		t.Fatal("click not handled")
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
		plugin.Listen(c, func(e *SellEvent) bool { e.Cancelled = e.Price > 100; return true })
		plugin.Listen(c, func(e *SellEvent) bool { e.Price *= 2; return true })
		plugin.Listen(c, func(e *SellEvent) bool { e.Price++; return true }, plugin.High)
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
	plugin.Listen(m.Game(), func(e *plugin.PluginDisableEvent) bool { gone = e.Name; return true })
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
	g.OnChat(func(e *server.ChatEvent) bool { got = append(got, "on "+e.Message); return true })
	plugin.Listen(g, func(e *server.ChatEvent) bool { got = append(got, "listen "+e.Message); return true })
	g.OnAttack(func(*server.InteractEvent) bool { got = append(got, "attack"); return true })
	g.OnInteract(func(*server.InteractEvent) bool { got = append(got, "interact"); return true })
	plugin.Call(g, &server.ChatEvent{Message: "oi"})
	plugin.Call(g, &plugin.AttackEvent{})
	if want := []string{"listen oi", "on oi", "attack"}; !slices.Equal(got, want) {
		t.Fatal(got)
	}
}
