package guilan

import (
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

// Link is a command that takes the player to another server of Config.Group.
// The console uses it to run a command there: "/name command".
type Link struct {
	Command string // without the slash
	Help    string
	To      string // the other server's Config.Name
	// Allow, if set, is asked on the player's world goroutine; false keeps the
	// player, and Allow says why.
	Allow func(*server.Player) bool
	// Notice, if set, is told to players as they arrive at this server.
	Notice string
}

type noticedKey struct{ command string }

func (h *Host) linkCommands() {
	for _, l := range h.cfg.Links {
		if l.Notice != "" {
			h.Server.Hooks.EnterWorld = append(h.Server.Hooks.EnterWorld, func(p *server.Player, w *server.World) {
				key := noticedKey{l.Command}
				if w == h.Server.DefaultWorld() && !p.Virtual() && !p.Restricted() && p.Value(key) == nil {
					p.SetValue(key, true)
					p.Message(protocol.C("aqua", l.Notice))
				}
			})
		}
		h.Server.Commands.Register(server.Command{Name: l.Command, Help: l.Help, Run: func(c *server.CommandContext) {
			var to *Host
			if h.cfg.Group != nil {
				to = h.cfg.Group.Host(l.To)
			}
			down := protocol.C("red", "Esse servidor está fora do ar. Tente daqui a pouco.")
			p := c.Player
			switch {
			case to == nil:
				c.Reply(down)
			case p == nil && c.Line == "":
				c.Reply(protocol.T("Uso: " + l.Command + " <comando>"))
			case p == nil:
				to.Server.Execute(c.Line, c.Reply)
			default:
				p.Do(func() {
					if l.Allow != nil && !l.Allow(p) {
						return
					}
					if err := p.MoveTo(to.Server); err != nil {
						p.Message(protocol.C("red", err.Error()))
					}
				})
			}
		}})
	}
}
