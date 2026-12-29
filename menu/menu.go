// Package menu shows chest windows with clickable buttons. Menus are owned by a
// single goroutine.
package menu

import "github.com/ogudf/guilan/protocol"

// Viewer is a connected client. Send must not block and must be safe to call
// from any goroutine.
type Viewer interface {
	ID() protocol.UUID
	Name() string
	Send(protocol.Packet)
}

// Button is a menu slot. A nil OnClick makes it decorative.
type Button struct {
	Item    protocol.ItemStack
	OnClick func(Click)
}

// Click describes a button press.
type Click struct {
	Viewer Viewer
	Menus  *Menus // to open another menu
	Right  bool
	Shift  bool
}

// Menu is a chest window. Build runs on open and after every click, so the
// buttons always reflect the current state.
type Menu struct {
	Title protocol.Text
	Rows  int // 1..6
	Build func() map[int]Button
}

// Menus tracks the open menu of each client.
type Menus struct {
	// Inventory returns a player's 36 storage and hotbar slots (window
	// order), used to undo client side moves. Optional.
	Inventory func(protocol.UUID) []protocol.ItemStack

	open map[protocol.UUID]*openMenu
	next byte
}

type openMenu struct {
	id      byte
	state   int32
	menu    Menu
	buttons map[int]Button
}

// NewMenus builds an empty manager.
func NewMenus() *Menus { return &Menus{open: map[protocol.UUID]*openMenu{}} }

// Open shows a menu, replacing any other.
func (m *Menus) Open(v Viewer, menu Menu) {
	menu.Rows = min(max(menu.Rows, 1), 6)
	m.next = m.next%100 + 1
	o := &openMenu{id: m.next, menu: menu}
	m.open[v.ID()] = o
	v.Send(&protocol.OpenWindow{WindowID: o.id, Type: int32(protocol.WindowGeneric9x1 + menu.Rows - 1), Title: menu.Title})
	m.send(v, o)
}

// Refresh redraws the open menu after outside changes.
func (m *Menus) Refresh(v Viewer) {
	if o := m.open[v.ID()]; o != nil {
		m.send(v, o)
	}
}

func (m *Menus) send(v Viewer, o *openMenu) {
	o.buttons = o.menu.Build()
	o.state++
	items := make([]protocol.ItemStack, o.menu.Rows*9+36)
	for slot, b := range o.buttons {
		if slot >= 0 && slot < o.menu.Rows*9 {
			items[slot] = b.Item
		}
	}
	if m.Inventory != nil {
		copy(items[o.menu.Rows*9:], m.Inventory(v.ID()))
	}
	v.Send(&protocol.WindowItems{WindowID: o.id, StateID: o.state, Items: items})
	v.Send(&protocol.SetSlot{WindowID: -1, StateID: o.state, Slot: -1})
}

// Click handles a window click and reports whether it belonged to a menu (the
// caller must then ignore it). Items never move.
func (m *Menus) Click(v Viewer, p *protocol.ClickWindow) bool {
	o := m.open[v.ID()]
	if o == nil || p.WindowID != o.id {
		return false
	}
	// Only plain and shift clicks press buttons (not drag, drop, number keys).
	if p.Mode == 0 || p.Mode == 1 {
		if b, ok := o.buttons[int(p.Slot)]; ok && b.OnClick != nil {
			b.OnClick(Click{Viewer: v, Menus: m, Right: p.Button == 1, Shift: p.Mode == 1})
		}
	}
	if m.open[v.ID()] == o { // the handler may have closed or replaced it
		m.send(v, o)
	}
	return true
}

// Close closes the menu from the server side.
func (m *Menus) Close(v Viewer) {
	if o := m.open[v.ID()]; o != nil {
		delete(m.open, v.ID())
		v.Send(&protocol.CloseWindow{WindowID: o.id})
	}
}

// Closed records that the client closed a window.
func (m *Menus) Closed(v Viewer, window byte) {
	if o := m.open[v.ID()]; o != nil && o.id == window {
		delete(m.open, v.ID())
	}
}

// Forget drops a disconnected player.
func (m *Menus) Forget(id protocol.UUID) { delete(m.open, id) }

// Window is the window id of the menu open for a client, 0 if none.
func (m *Menus) Window(id protocol.UUID) byte {
	if o := m.open[id]; o != nil {
		return o.id
	}
	return 0
}

// Shown is the menu open for a client and how many buttons it has.
func (m *Menus) Shown(id protocol.UUID) (Menu, int) {
	if o := m.open[id]; o != nil {
		return o.menu, len(o.buttons)
	}
	return Menu{}, 0
}
