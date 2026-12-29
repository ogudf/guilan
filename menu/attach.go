package menu

import (
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

type key struct{ h *Hub }

// Hub opens menus for the players of a server, one manager per player, so that
// worlds do not share state. Its methods run on the player's world goroutine.
type Hub struct{}

// Attach handles window clicks and closes; call it in Setup.
func Attach(s *server.Server) *Hub {
	h := &Hub{}
	s.Hooks.Click = append(s.Hooks.Click, func(p *server.Player, c *protocol.ClickWindow) bool {
		m, _ := p.Value(key{h}).(*Menus)
		return m != nil && m.Click(p, c)
	})
	s.Hooks.Closed = append(s.Hooks.Closed, func(p *server.Player, window byte) {
		if m, _ := p.Value(key{h}).(*Menus); m != nil {
			m.Closed(p, window)
		}
	})
	s.Hooks.LeaveWorld = append(s.Hooks.LeaveWorld, func(p *server.Player, _ *server.World) { h.Close(p) })
	return h
}

// Of is the manager of one player.
func (h *Hub) Of(p *server.Player) *Menus {
	m, _ := p.Value(key{h}).(*Menus)
	if m == nil {
		m = NewMenus()
		m.Inventory = func(protocol.UUID) []protocol.ItemStack {
			out := make([]protocol.ItemStack, 36)
			for i := range out {
				out[i] = p.Inventory().Get(server.SlotMain + i)
			}
			return out
		}
		p.SetValue(key{h}, m)
	}
	return m
}

// Open shows a menu to p.
func (h *Hub) Open(p *server.Player, m Menu) { h.Of(p).Open(p, m) }

// Close closes what p has open.
func (h *Hub) Close(p *server.Player) { h.Of(p).Close(p) }

// Refresh redraws it after outside changes.
func (h *Hub) Refresh(p *server.Player) { h.Of(p).Refresh(p) }
