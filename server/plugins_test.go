package server

import (
	"slices"
	"strings"
	"testing"

	"github.com/ogudf/guilan/protocol"
)

func TestPluginCommands(t *testing.T) {
	s, _ := stopped(t, Options{})
	var out []string
	for _, line := range []string{"plugins", "pl", "version", "about"} {
		out = nil
		s.Commands.dispatch(nil, line, func(m protocol.Text) { out = append(out, m.Plain()) })
		if len(out) != 1 || strings.Contains(out[0], "desconhecido") {
			t.Error(line, out)
		}
	}
	v := s.Commands.lookup("version")
	if v.Complete(&CommandContext{Args: []string{""}}) == nil || v.Complete(&CommandContext{Args: []string{"a", "b"}}) != nil {
		t.Error("completion")
	}
}

func TestPluginList(t *testing.T) {
	s, _ := stopped(t, Options{})
	s.SetPlugins([]PluginInfo{{Name: "zeta"}, {Name: "Casa", Version: "2", Description: "lares", Authors: []string{"a", "b"}}})
	run := func(line string) (out []string) {
		s.Commands.dispatch(nil, line, func(m protocol.Text) { out = append(out, m.Plain()) })
		return out
	}
	if got := run("plugins"); !slices.Equal(got, []string{"Plugins (2): Casa, zeta"}) {
		t.Error(got)
	}
	if got := run("version casa"); !slices.Equal(got, []string{"Casa versão 2", "lares", "Autores: a, b"}) {
		t.Error(got)
	}
	if got := run("version nada"); !slices.Equal(got, []string{"Plugin não encontrado."}) {
		t.Error(got)
	}
}
