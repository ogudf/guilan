package server

import (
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
