// Flavor commands that imitate Paper's /plugins and /version with a made-up
// plugin list. None of these plugins exist or do anything.
package server

import (
	"github.com/ogudf/guilan/protocol"
)

func pluginList() []protocol.Text {
	out := []protocol.Text{protocol.Join(protocol.C("aqua", "ℹ "),
		protocol.C("white", "Server Plugins list not implemented yet."))}
	return out
}

func (c *Commands) registerPlugins() {
	reply := func(c *CommandContext, lines []protocol.Text) {
		for _, l := range lines {
			c.Reply(l)
		}
	}
	c.Register(Command{Name: "plugins", Aliases: []string{"pl"}, Help: "/plugins",
		Run: func(c *CommandContext) { reply(c, pluginList()) }})
	c.Register(Command{Name: "version", Aliases: []string{"ver", "about"}, Help: "/version [plugin]",
		Run: func(c *CommandContext) {
			reply(c, []protocol.Text{
				protocol.T("This server is running Guilan version 0"),
			})
		},
		Complete: func(c *CommandContext) []string {
			if len(c.Args) != 1 {
				return nil
			}
			return []string{}
		}})
}
