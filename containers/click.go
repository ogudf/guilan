package containers

import (
	"slices"
	"strings"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

// Click modes of protocol.ClickWindow.
const (
	modeClick = iota
	modeShift
	modeNumber
	modeMiddle
	modeDrop
	modeDrag
	modeDouble
)

// screen is what one click works on: the slots of the window, in its order,
// followed by the player's inventory.
type screen struct {
	slots []*protocol.ItemStack
	n     int // slots of the container, 0 in the player's own inventory
	// name of the container, "" for the own inventory
	name   string
	cursor protocol.ItemStack
	st     *station // the window is a station
	shop   *shop    // the window is a merchant
	// fixedArmor keeps the armor slots out of reach.
	fixedArmor bool
}

// Drag is the state kept between the packets of one drag.
type Drag struct{ d *drag }

// ClickOwn applies a click of the player's own inventory window to inv (indexed
// by window slot) for games that keep their own inventories. Armor stays where it
// is and nothing is thrown away.
func ClickOwn(inv []protocol.ItemStack, cursor *protocol.ItemStack, d *Drag, c *protocol.ClickWindow) {
	s := &screen{cursor: *cursor, fixedArmor: true}
	for i := range inv {
		s.slots = append(s.slots, &inv[i])
	}
	i := int(c.Slot)
	valid := i >= server.SlotMain && i < len(inv)
	hand := func(slot int) int { return slot }
	switch c.Mode {
	case modeClick:
		if valid && (c.Button == 0 || c.Button == 1) {
			s.press(i, c.Button == 1)
		}
	case modeShift:
		if valid {
			s.shift(i, hand)
		}
	case modeNumber:
		slot := server.SlotHotbar + int(c.Button)
		if c.Button == 40 {
			slot = server.SlotOffhand
		} else if c.Button < 0 || c.Button > 8 {
			break
		}
		if valid && slot < len(inv) {
			inv[i], inv[slot] = inv[slot], inv[i]
		}
	case modeDrag:
		d.d = s.dragClick(d.d, c, valid)
	case modeDouble:
		s.gather()
	}
	*cursor = s.cursor
}

// ReturnCursor puts the carried stack back into the main inventory or hotbar.
func ReturnCursor(inv []protocol.ItemStack, cursor *protocol.ItemStack) {
	var slots []*protocol.ItemStack
	for i := server.SlotMain; i < server.SlotHotbar+9; i++ {
		slots = append(slots, &inv[i])
	}
	insert(cursor, slots, int(cursor.Count))
}

// click handles the container windows and the player's own inventory (there is
// no crafting).
func (m *Manager) click(p *server.Player, c *protocol.ClickWindow) bool {
	w := p.World()
	if w == nil || p.GameMode() == protocol.Spectator && c.WindowID != 0 {
		return false
	}
	r := m.room(w)
	inv := p.Inventory()
	s := &screen{cursor: inv.Cursor()}
	win, _ := p.Value(windowKey{}).(*window)
	var mine [server.InventorySize]protocol.ItemStack
	for i := range mine {
		mine[i] = inv.Get(i)
	}
	first := 0
	before, held := mine, s.cursor
	// flush writes what the click changed, leaving alone what hooks did
	// meanwhile, and reads the inventory again.
	flush := func() {
		for j := range mine {
			if !same(mine[j], before[j]) || mine[j].Count != before[j].Count {
				inv.Set(j, mine[j])
			}
			mine[j] = inv.Get(j)
		}
		if !same(s.cursor, held) || s.cursor.Count != held.Count {
			inv.SetCursor(s.cursor)
		}
		before, s.cursor = mine, inv.Cursor()
		held = s.cursor
	}
	switch {
	case c.WindowID == 0:
		win = nil
		for i := range mine {
			s.slots = append(s.slots, &mine[i])
		}
	case win != nil && c.WindowID == win.id:
		var slots []*protocol.ItemStack
		switch {
		case win.shop != nil:
			if win.shop.near(p, w) { // else closed next tick
				slots, s.shop = win.shop.view(), win.shop
			}
		case mcdata.BlockName(w.Block(win.pos)) != win.name: // closed next tick
		case win.st == nil:
			slots = r.view(w, win.pos)
		default:
			slots, s.st = win.st.view(), win.st
		}
		if slots == nil || win.shop == nil && p.Eye().Distance(win.pos.Center()) > maxDistance {
			return false
		}
		s.slots, s.n, s.name, first = slots, len(slots), win.name, server.SlotMain
		for i := server.SlotMain; i < server.SlotHotbar+9; i++ {
			s.slots = append(s.slots, &mine[i])
		}
	default:
		return false
	}
	// hand is the screen slot of an inventory slot.
	hand := func(slot int) int { return s.n + slot - first }

	// throw drops n of a stack in front of the player.
	throw := func(it *protocol.ItemStack, n int) {
		if m.Drop == nil || it.Empty() {
			return
		}
		out := *it
		out.Count = int8(min(n, int(it.Count)))
		if it.Count -= out.Count; it.Count <= 0 {
			*it = protocol.ItemStack{}
		}
		m.Drop(w, p.Eye(), out)
	}

	i := int(c.Slot)
	valid := i >= 0 && i < len(s.slots) && !(s.name == "" && i < server.SlotHelmet) // no crafting grid
	mode := c.Mode
	if s.st != nil && valid && i < s.n && !s.st.input(i) && mode != modeDrag && mode != modeDouble {
		var drop func(*protocol.ItemStack)
		if m.Drop != nil {
			drop = func(it *protocol.ItemStack) { throw(it, int(it.Count)) }
		}
		s.st.press(s, c, mine[:], drop, p.AddExperience)
		mode = -1
	}
	if s.shop != nil && valid && i == slotSold && mode != modeDrag && mode != modeDouble {
		m.sell(s, p, c, mine[:], throw, flush)
		mode = -1
	}
	switch mode {
	case modeClick:
		switch {
		case c.Button != 0 && c.Button != 1:
		case valid:
			s.press(i, c.Button == 1)
		case c.Slot == -999 && c.Button == 0:
			throw(&s.cursor, int(s.cursor.Count))
		case c.Slot == -999:
			throw(&s.cursor, 1)
		}
	case modeDrop:
		if valid && s.cursor.Empty() {
			n := 1
			if c.Button == 1 {
				n = 64
			}
			throw(s.slots[i], n)
		}
	case modeShift:
		if valid {
			s.shift(i, hand)
		}
	case modeNumber:
		slot := server.SlotHotbar + int(c.Button)
		if c.Button == 40 {
			slot = server.SlotOffhand
		} else if c.Button < 0 || c.Button > 8 {
			break
		}
		if !valid {
			break
		}
		other := &mine[slot]
		if (other.Empty() || s.accepts(i, *other)) && (slot != server.SlotOffhand || s.name == "") {
			*s.slots[i], *other = *other, *s.slots[i]
		}
	case modeMiddle:
		if valid && p.GameMode() == protocol.Creative && s.cursor.Empty() && !s.slots[i].Empty() {
			s.cursor = *s.slots[i]
			s.cursor.Count = int8(mcdata.MaxStack(s.cursor.ID))
		}
	case modeDrag:
		if win != nil || c.WindowID == 0 {
			d, _ := p.Value(dragKey{}).(*drag)
			p.SetValue(dragKey{}, s.dragClick(d, c, valid))
		}
	case modeDouble:
		s.gather()
	}
	flush()
	if win == nil {
		p.SyncInventory()
		return true
	}
	if win.shop != nil {
		m.refresh(r, win)
		return true
	}
	// Everyone looking at this container sees the change.
	for _, o := range r.open {
		if o.shop != nil {
			continue
		}
		if o.st != nil {
			r.show(o, nil)
		} else if slots := r.view(w, o.pos); slots != nil {
			r.show(o, slots)
		}
	}
	return true
}

// accepts reports whether screen slot i may receive the item.
func (s *screen) accepts(i int, it protocol.ItemStack) bool {
	if s.fixedArmor && i < server.SlotMain {
		return false
	}
	if i < s.n {
		switch {
		case s.shop != nil:
			return i != slotSold
		case s.st != nil:
			return s.st.takes(i, it)
		case isShulker(s.name):
			return !isShulker(mcdata.ItemName(it.ID)) // no box inside a box
		case !isFurnace(s.name):
			return true
		case i == slotFuel:
			return fuelTicks(it) > 0 || mcdata.ItemName(it.ID) == "bucket"
		}
		return i == slotInput
	}
	if s.name == "" && i >= server.SlotHelmet && i <= server.SlotBoots {
		suffix := [4]string{"_helmet", "_chestplate", "_leggings", "_boots"}[i-server.SlotHelmet]
		name := mcdata.ItemName(it.ID)
		return strings.HasSuffix(name, suffix) || i == server.SlotChestplate && name == "elytra"
	}
	return true
}

func (s *screen) output(i int) bool {
	return isFurnace(s.name) && i == slotOutput || s.shop != nil && i == slotSold
}

// press is a left or right click on a slot.
func (s *screen) press(i int, right bool) {
	slot := s.slots[i]
	switch {
	case s.output(i):
		if s.cursor.Empty() || same(s.cursor, *slot) && int(s.cursor.Count)+int(slot.Count) <= mcdata.MaxStack(slot.ID) {
			move(slot, &s.cursor, int(slot.Count))
		}
	case s.cursor.Empty():
		n := int(slot.Count)
		if right {
			n = (n + 1) / 2
		}
		move(slot, &s.cursor, n)
	case !s.accepts(i, s.cursor):
	case slot.Empty() || same(*slot, s.cursor):
		n := int(s.cursor.Count)
		if right {
			n = 1
		}
		move(&s.cursor, slot, n)
	default:
		*slot, s.cursor = s.cursor, *slot
	}
}

// shift sends a stack to the other side of the screen.
func (s *screen) shift(i int, hand func(int) int) {
	src := s.slots[i]
	span := func(from, to int) []*protocol.ItemStack { // inventory slots
		return s.slots[hand(from):hand(to)]
	}
	main, hotbar := func() []*protocol.ItemStack { return span(server.SlotMain, server.SlotHotbar) },
		func() []*protocol.ItemStack { return span(server.SlotHotbar, server.SlotHotbar+9) }
	n := int(src.Count)
	switch {
	case i < s.n:
		insert(src, hotbar(), n)
		insert(src, main(), int(src.Count))
		return
	case s.st != nil:
		for _, j := range s.st.inputs() {
			if s.accepts(j, *src) {
				insert(src, s.slots[j:j+1], int(src.Count))
			}
		}
		if src.Count < int8(n) {
			return
		}
		// Nothing fit the station: between main and hotbar.
	case s.shop != nil: // between main and hotbar
	case isFurnace(s.name):
		if _, _, ok := smelt(s.name, *src); ok {
			insert(src, s.slots[slotInput:slotInput+1], n)
			return
		}
		if fuelTicks(*src) > 0 {
			insert(src, s.slots[slotFuel:slotFuel+1], n)
			return
		}
	case s.name != "" && s.accepts(0, *src):
		insert(src, s.slots[:s.n], n)
		return
	case s.name != "": // refused: between main and hotbar
	default: // own inventory: armor on, then between main and hotbar
		for a := server.SlotHelmet; a <= server.SlotBoots; a++ {
			if i != a && s.slots[a].Empty() && !src.Empty() && s.accepts(a, *src) {
				move(src, s.slots[a], 1)
				return
			}
		}
		if i < server.SlotMain || i == server.SlotOffhand {
			insert(src, main(), n)
			insert(src, hotbar(), int(src.Count))
			return
		}
	}
	if i < hand(server.SlotHotbar) {
		insert(src, hotbar(), n)
	} else {
		insert(src, main(), n)
	}
}

// gather collects equal items onto the cursor (double click).
func (s *screen) gather() {
	if s.cursor.Empty() {
		return
	}
	for i, slot := range s.slots {
		if s.output(i) || s.name == "" && i < server.SlotHelmet || s.fixedArmor && i < server.SlotMain || !same(*slot, s.cursor) {
			continue
		}
		move(slot, &s.cursor, mcdata.MaxStack(s.cursor.ID))
	}
}

// drag state is kept per player between the packets of one drag.
type dragKey struct{}

type drag struct {
	window byte
	button int8
	slots  []int
}

// dragClick handles painting the cursor over slots: buttons 0/4 start, 1/5
// add a slot and 2/6 finish (left/right).
func (s *screen) dragClick(d *drag, c *protocol.ClickWindow, valid bool) *drag {
	right := c.Button >= 4
	switch c.Button % 4 {
	case 0:
		return &drag{window: c.WindowID, button: c.Button}
	case 1:
		i := int(c.Slot)
		if d != nil && d.window == c.WindowID && valid && !s.output(i) && !slices.Contains(d.slots, i) {
			d.slots = append(d.slots, i)
		}
	case 2:
		if d == nil || d.window != c.WindowID || len(d.slots) == 0 || s.cursor.Empty() || d.button >= 4 != right {
			return nil
		}
		each := max(1, int(s.cursor.Count)/len(d.slots))
		if right {
			each = 1
		}
		for _, i := range d.slots {
			if i < len(s.slots) && s.accepts(i, s.cursor) {
				move(&s.cursor, s.slots[i], each)
			}
		}
		return nil
	}
	return d
}
