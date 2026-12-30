package plugin_test

import (
	"testing"

	"github.com/ogudf/guilan/plugin"
	"github.com/ogudf/guilan/server"
)

func TestConfig(t *testing.T) {
	s := server.New(server.Options{})
	g := plugin.New(plugin.Env{Server: s, DataDir: t.TempDir()}).Game()
	type cfg struct{ A, B int }
	if err := g.Config(&cfg{1, 2}); err != nil { // writes the defaults
		t.Fatal(err)
	}
	written := cfg{}
	if err := g.Config(&written); err != nil || written != (cfg{1, 2}) {
		t.Fatal(err, written)
	}
	if err := g.SaveConfig(map[string]int{"A": 5}); err != nil {
		t.Fatal(err)
	}
	partial := cfg{1, 2}
	if err := g.Config(&partial); err != nil || partial != (cfg{5, 2}) {
		t.Fatal(err, partial)
	}
}
