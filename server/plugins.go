package server

import (
	"slices"
	"strconv"
	"strings"

	"github.com/ogudf/guilan/protocol"
)

// PluginInfo is what /plugins and /version tell about a loaded plugin.
type PluginInfo struct {
	Name, Version, Description string
	Authors                    []string
}

// SetPlugins replaces the list shown by /plugins (any goroutine). Package
// plugin keeps it; a game does not need to call it.
func (s *Server) SetPlugins(list []PluginInfo) {
	list = slices.Clone(list)
	slices.SortFunc(list, func(a, b PluginInfo) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	s.plugins.Store(&list)
}

// Plugins is the loaded plugins sorted by name. Do not change the slice.
func (s *Server) Plugins() []PluginInfo {
	if list := s.plugins.Load(); list != nil {
		return *list
	}
	return nil
}

func pluginList(list []PluginInfo) protocol.Text {
	if len(list) == 0 {
		return protocol.C("white", "Nenhum plugin carregado.")
	}
	parts := []protocol.Text{protocol.C("white", "Plugins ("+strconv.Itoa(len(list))+"): ")}
	for i, p := range list {
		if i > 0 {
			parts = append(parts, protocol.C("white", ", "))
		}
		parts = append(parts, protocol.C("green", p.Name))
	}
	return protocol.Join(parts...)
}

func (s *Server) pluginVersion(name string) []protocol.Text {
	for _, p := range s.Plugins() {
		if !strings.EqualFold(p.Name, name) {
			continue
		}
		title := p.Name
		if p.Version != "" {
			title += " versão " + p.Version
		}
		out := []protocol.Text{protocol.C("green", title)}
		if p.Description != "" {
			out = append(out, protocol.C("white", p.Description))
		}
		if len(p.Authors) > 0 {
			out = append(out, protocol.C("gray", "Autores: "+strings.Join(p.Authors, ", ")))
		}
		return out
	}
	return []protocol.Text{protocol.C("red", "Plugin não encontrado.")}
}

func (c *Commands) registerPlugins() {
	s := c.s
	c.Register(Command{Name: "plugins", Aliases: []string{"pl"}, Help: "/plugins",
		Run: func(c *CommandContext) { c.Reply(pluginList(c.Server.Plugins())) }})
	c.Register(Command{Name: "version", Aliases: []string{"ver", "about"}, Help: "/version [plugin]",
		Run: func(c *CommandContext) {
			if len(c.Args) == 0 {
				c.Reply(protocol.T("This server is running Guilan version 0"))
				return
			}
			for _, line := range c.Server.pluginVersion(c.Args[0]) {
				c.Reply(line)
			}
		},
		Complete: func(c *CommandContext) []string {
			if len(c.Args) != 1 {
				return nil
			}
			names := []string{}
			for _, p := range s.Plugins() {
				names = append(names, p.Name)
			}
			return names
		}})
}
