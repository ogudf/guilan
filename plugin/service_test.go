package plugin_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/ogudf/guilan/plugin"
)

type greeter interface{ Greet() string }

type hello struct{}

func (hello) Greet() string { return "oi" }

// OnLoad of the whole batch comes before any OnEnable, and what it provides is
// found by the plugins enabled after it.
func TestService(t *testing.T) {
	s, m := start(t)
	var order []string
	note := func(v string) { order = append(order, v) }
	base := plugin.Api{Name: "base",
		OnLoad:   func(c *plugin.Context) error { note("load base"); c.Provide(hello{}); return nil },
		OnEnable: func(*plugin.Context) error { note("enable base"); return nil },
		OnUnload: func(*plugin.Context) { note("unload base") }}
	user := plugin.Api{Name: "user", SoftDepends: []string{"base", "nada"},
		OnLoad: func(*plugin.Context) error { note("load user"); return nil },
		OnEnable: func(c *plugin.Context) error {
			g, ok := plugin.Service[greeter](c)
			if !ok {
				return errors.New("no service")
			}
			note(g.Greet())
			return nil
		}}
	if err := m.Load(user, base); err != nil {
		t.Fatal(err)
	}
	if want := []string{"load base", "load user", "enable base", "oi"}; !slices.Equal(order, want) {
		t.Fatal(order)
	}
	order = nil
	if err := m.Reload("base"); err != nil || !slices.Equal(order, []string{"unload base", "load base", "enable base"}) {
		t.Fatal(err, order)
	}
	if err := m.Unload("base"); err != nil || len(s.Plugins()) != 1 {
		t.Fatal(err)
	}
	if _, ok := plugin.Service[greeter](m.Game()); ok {
		t.Fatal("service left after unload")
	}
}
