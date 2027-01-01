// Package containers gives a server working block containers: chests (also
// double and trapped), barrels, dispensers and droppers as storage, furnaces,
// blast furnaces, smokers, hoppers and shulker boxes, and the smithing table,
// grindstone, stonecutter, loom and cartography table as chest windows (see
// stations.go). It also runs the trading window of villagers (see merchant.go).
//
// A broken shulker box drops as an item that keeps its contents (see
// shulker.go).
//
// Contents live in memory. Without Manager.Drop, what a broken container held
// goes to the player who broke it and what does not fit is lost.
package containers

import (
	"slices"
	"strings"
	"sync"

	"github.com/ogudf/guilan/anticheat"
	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

const (
	maxDistance = 8 // blocks from the eyes before a window closes
	hopperTicks = 8
)

// Furnace slots.
const (
	slotInput = iota
	slotFuel
	slotOutput
)

type kind struct {
	slots  int
	window int32
	title  string
}

var kinds = map[string]kind{
	"chest":         {27, protocol.WindowGeneric9x3, "Baú"},
	"trapped_chest": {27, protocol.WindowGeneric9x3, "Baú com armadilha"},
	"barrel":        {27, protocol.WindowGeneric9x3, "Barril"},
	"dispenser":     {9, protocol.WindowGeneric3x3, "Ejetor"},
	"dropper":       {9, protocol.WindowGeneric3x3, "Liberador"},
	"crafter":       {9, protocol.WindowGeneric3x3, "Fabricador"},
	"furnace":       {3, protocol.WindowFurnace, "Fornalha"},
	"blast_furnace": {3, protocol.WindowBlastFurnace, "Alto-forno"},
	"smoker":        {3, protocol.WindowSmoker, "Defumador"},
	"shulker_box":   {27, protocol.WindowGeneric9x3, "Caixa de shulker"},
	"hopper":        {5, protocol.WindowHopper, "Funil"},
}

// kindOf also covers the copper chests of 1.21.9.
func kindOf(name string) (kind, bool) {
	if strings.HasSuffix(name, "copper_chest") {
		name = "chest"
	}
	if strings.HasSuffix(name, "shulker_box") {
		name = "shulker_box"
	}
	k, ok := kinds[name]
	return k, ok
}

func isFurnace(name string) bool {
	return name == "furnace" || name == "blast_furnace" || name == "smoker"
}

type block struct {
	name  string
	items []protocol.ItemStack
	// furnace
	burn, burnMax, cook, cookMax int
	cooking                      int32 // input item being cooked
	// hopper
	cooldown int
	breaker  *server.Player // last to dig it
	// shulker box: the item it was placed from, without the contents
	box protocol.ItemStack
	// fresh is a block placed and not yet seen in the world: another hook may
	// still refuse the placement.
	fresh bool
	// contents is what comparators last saw of the slots.
	contents uint64
}

// room is the containers of one world; it belongs to the world goroutine.
type room struct {
	blocks map[protocol.BlockPos]*block
	open   map[protocol.UUID]*window
}

type window struct {
	p    *server.Player
	id   byte
	pos  protocol.BlockPos // clicked block
	name string
	st   *station // nil for containers
	shop *shop    // merchant windows have no block
}

// Manager runs the containers of a server.
type Manager struct {
	hooks *server.Hooks
	// Drop, when set, puts a stack in the world (see package drops): the
	// contents of broken containers and what no longer fits a player.
	Drop  func(w *server.World, at protocol.Vec3, it protocol.ItemStack)
	rooms sync.Map // *server.World -> *room
}

type (
	windowKey struct{}
	lastIDKey struct{} // byte, the player's last window ID
)

// Attach adds containers to srv. Call it before the server starts.
func Attach(srv *server.Server) *Manager {
	h := &srv.Hooks
	m := &Manager{hooks: h}
	h.Packet.Default(m.packet)
	h.Use.Default(server.Pass(m.use))
	h.Place.Default(server.Pass(m.place))
	h.Dig.Default(server.Pass(m.dig))
	h.Broken.Default(server.Pass3(m.broken))
	h.Click.Default(func(p *server.Player, c *protocol.ClickWindow) bool { return !m.click(p, c) })
	h.Closed.Always(server.Pass2(func(p *server.Player, _ byte) { m.close(p, p.World()) }))
	// First, so that what a window held is back before the game saves.
	h.LeaveWorld.AlwaysFirst(server.Pass2(m.close))
	h.Tick.Always(server.Pass(m.tick))
	h.ComparatorSignal.Default(server.Pass(m.comparator))
	h.Dispense.Default(server.Pass(m.dispense))
	h.WorldRemoved.Always(server.Pass(func(w *server.World) { m.rooms.Delete(w) }))
	return m
}

func (m *Manager) room(w *server.World) *room {
	r, _ := m.rooms.LoadOrStore(w, &room{blocks: map[protocol.BlockPos]*block{}, open: map[protocol.UUID]*window{}})
	return r.(*room)
}

// get returns the container at pos, creating it from the block there.
func (r *room) get(w *server.World, pos protocol.BlockPos) *block {
	name := mcdata.BlockName(w.Block(pos))
	k, ok := kindOf(name)
	if !ok {
		return nil
	}
	b := r.blocks[pos]
	if b == nil || b.name != name {
		b = &block{name: name, items: make([]protocol.ItemStack, k.slots)}
		r.blocks[pos] = b
	}
	return b
}

// Slots returns the contents of the container at pos for the game to read or
// fill; nil if there is none. World goroutine.
func (m *Manager) Slots(w *server.World, pos protocol.BlockPos) []protocol.ItemStack {
	if b := m.room(w).get(w, pos); b != nil {
		return b.items
	}
	return nil
}

// comparator fills in how full the container is, as redstone reads it.
func (m *Manager) comparator(e *server.ComparatorEvent) {
	if e.Found {
		return
	}
	r := m.room(e.World)
	slots := r.view(e.World, e.Pos)
	if slots == nil {
		return
	}
	var full float64
	used := false
	for _, s := range slots {
		if !s.Empty() {
			full += float64(s.Count) / float64(mcdata.MaxStack(s.ID))
			used = true
		}
	}
	e.Found, e.Signal = true, int(full/float64(len(slots))*14)
	if used {
		e.Signal++
	}
}

var clockwise = map[string]protocol.BlockPos{"north": {X: 1}, "east": {Z: 1}, "south": {X: -1}, "west": {Z: -1}}

// partner is the other half of a double chest.
func partner(w *server.World, pos protocol.BlockPos) (protocol.BlockPos, bool) {
	state := w.Block(pos)
	side := mcdata.Property(state, "type")
	name := mcdata.BlockName(state)
	if side != "left" && side != "right" || !strings.HasSuffix(name, "chest") {
		return pos, false
	}
	d := clockwise[mcdata.Property(state, "facing")]
	if side == "right" {
		d.X, d.Z = -d.X, -d.Z
	}
	o := pos.Add(d.X, 0, d.Z)
	other := w.Block(o)
	ok := mcdata.BlockName(other) == name && mcdata.Property(other, "facing") == mcdata.Property(state, "facing") &&
		mcdata.Property(other, "type") != side && mcdata.Property(other, "type") != "single"
	return o, ok
}

// view lists the slots of the container at pos; a double chest has both
// halves, the right one first. nil if there is no container.
func (r *room) view(w *server.World, pos protocol.BlockPos) (slots []*protocol.ItemStack) {
	b := r.get(w, pos)
	if b == nil {
		return nil
	}
	parts := []*block{b}
	if o, ok := partner(w, pos); ok {
		if mcdata.Property(w.Block(pos), "type") == "right" {
			parts = []*block{b, r.get(w, o)}
		} else {
			parts = []*block{r.get(w, o), b}
		}
	}
	for _, part := range parts {
		for i := range part.items {
			slots = append(slots, &part.items[i])
		}
	}
	return
}

// reachable reports whether p may use the block: close and in sight.
func reachable(p *server.Player, w *server.World, pos protocol.BlockPos, face protocol.Face) bool {
	return p.Eye().Distance(pos.Center()) <= maxDistance && anticheat.CanSee(w.Blocks, p.Eye(), pos, face)
}

func (m *Manager) use(e *server.UseEvent) {
	p := e.Player
	if e.Cancelled || e.Block == nil || p.Restricted() || p.GameMode() == protocol.Spectator {
		return
	}
	// Sneaking with something in hand places it against the container.
	if p.Sneaking() && !e.Item.Empty() {
		return
	}
	w, pos := p.World(), e.Block.Pos
	name := mcdata.BlockName(w.Block(pos))
	k, ok := kindOf(name)
	title, isStation := stations[name]
	if !ok && !isStation {
		return
	}
	e.Cancelled = true
	if e.Hand != protocol.MainHand || !reachable(p, w, pos, e.Block.Face) {
		return
	}
	r := m.room(w)
	if isStation {
		st := &station{name: name}
		typ := int32(protocol.WindowGeneric9x3)
		if st.size() == loomSlots {
			typ = protocol.WindowGeneric9x6
		}
		m.open(r, w, &window{p: p, pos: pos, name: name, st: st}, typ, title)
		return
	}
	slots := r.view(w, pos)
	if strings.HasSuffix(name, "chest") {
		other, double := partner(w, pos)
		if solidAbove(w, pos) || double && solidAbove(w, other) {
			return
		}
		if double {
			k.window, k.title = protocol.WindowGeneric9x6, k.title+" grande"
		}
	}
	m.open(r, w, &window{p: p, pos: pos, name: name}, k.window, k.title, slots...)
}

// open closes the player's window and shows win.
func (m *Manager) open(r *room, w *server.World, win *window, typ int32, title string, slots ...*protocol.ItemStack) {
	p := win.p
	m.close(p, w)
	last, _ := p.Value(lastIDKey{}).(byte)
	win.id = last%100 + 1
	p.SetValue(lastIDKey{}, win.id)
	r.open[p.ID()] = win
	r.viewers(w, win.pos)
	p.SetValue(windowKey{}, win)
	p.Send(&protocol.OpenWindow{WindowID: win.id, Type: typ, Title: protocol.T(title)})
	r.show(win, slots)
}

func solidAbove(w *server.World, pos protocol.BlockPos) bool {
	s := w.Block(pos.Add(0, 1, 0))
	boxes := mcdata.Collision(s)
	return len(boxes) == 1 && boxes[0] == mcdata.Box{MaxX: 1, MaxY: 1, MaxZ: 1} && !strings.Contains(mcdata.BlockName(s), "glass")
}

// show sends the whole window.
func (r *room) show(win *window, slots []*protocol.ItemStack) {
	inv := win.p.Inventory()
	items := make([]protocol.ItemStack, 0, len(slots)+36)
	switch {
	case win.shop != nil:
		items = append(items, win.shop.render()...)
	case win.st != nil:
		items = append(items, win.st.render()...)
	default:
		for _, s := range slots {
			items = append(items, *s)
		}
	}
	for i := server.SlotMain; i < server.SlotHotbar+9; i++ {
		items = append(items, inv.Get(i))
	}
	client := win.p.Protocol()
	for i := range items {
		items[i] = label(client, items[i])
	}
	cursor := label(client, inv.Cursor())
	win.p.Send(&protocol.WindowItems{WindowID: win.id, Items: items, Cursor: cursor})
	win.p.Send(&protocol.SetSlot{WindowID: -1, Slot: -1, Item: cursor})
	if b := r.blocks[win.pos]; b != nil && isFurnace(b.name) {
		progress(win, b)
	}
}

func progress(win *window, b *block) {
	for i, v := range [4]int{b.burn, b.burnMax, b.cook, b.cookMax} {
		win.p.Send(&protocol.WindowProperty{WindowID: win.id, Property: int16(i), Value: int16(v)})
	}
}

// close forgets the open window of p, returning what the cursor and the inputs
// of a station held.
func (m *Manager) close(p *server.Player, w *server.World) {
	inv := p.Inventory()
	win, _ := p.Value(windowKey{}).(*window)
	if win != nil && win.shop != nil {
		m.leave(p, win.shop)
	}
	if win != nil && win.st != nil {
		for i, it := range win.st.items {
			if !it.Empty() {
				win.st.items[i] = protocol.ItemStack{}
				m.give(p, it)
			}
		}
	}
	if it := inv.Cursor(); !it.Empty() {
		m.give(p, it)
		inv.SetCursor(protocol.ItemStack{})
	}
	if w == nil {
		return
	}
	// Not m.room: a world being removed must not get a new one.
	if v, ok := m.rooms.Load(w); ok {
		r := v.(*room)
		delete(r.open, p.ID())
		if win != nil {
			r.viewers(w, win.pos)
		}
	}
	p.SetValue(windowKey{}, nil)
}

// same reports stacks that can merge.
func same(a, b protocol.ItemStack) bool { return server.SameItem(a, b) }

// move transfers up to n items from src into dst and returns how many went.
func move(src, dst *protocol.ItemStack, n int) int {
	if src.Empty() || !dst.Empty() && !same(*src, *dst) {
		return 0
	}
	have := 0
	if !dst.Empty() {
		have = int(dst.Count)
	}
	n = min(n, int(src.Count), mcdata.MaxStack(src.ID)-have)
	if n <= 0 {
		return 0
	}
	*dst = *src
	dst.Count = int8(have + n)
	if src.Count -= int8(n); src.Count <= 0 {
		*src = protocol.ItemStack{}
	}
	return n
}

// insert spreads src over the slots: first onto equal stacks, then empty ones.
func insert(src *protocol.ItemStack, slots []*protocol.ItemStack, n int) (moved int) {
	for _, empty := range [2]bool{false, true} {
		for _, dst := range slots {
			if moved < n && dst.Empty() == empty {
				moved += move(src, dst, n-moved)
			}
		}
	}
	return
}

// give puts a stack in the inventory; what does not fit drops or is lost.
func (m *Manager) give(p *server.Player, it protocol.ItemStack) {
	left := p.Inventory().Add(it)
	if w := p.World(); !left.Empty() && m.Drop != nil && w != nil {
		m.Drop(w, p.Location().Vec3, left)
	}
}

func (m *Manager) place(e *server.PlaceEvent) {
	if e.Cancelled {
		return
	}
	w, name := e.Player.World(), mcdata.BlockName(e.State)
	k, ok := kindOf(name)
	if !ok {
		return
	}
	r := m.room(w)
	// A container removed this tick still owes its contents.
	if old := r.blocks[e.Pos]; old != nil && !old.fresh {
		m.destroy(r, w, e.Pos, old)
	}
	b := &block{name: name, items: make([]protocol.ItemStack, k.slots), fresh: true}
	r.blocks[e.Pos] = b
	if isShulker(name) && !e.Item.Empty() && mcdata.ItemName(e.Item.ID) == name {
		unpackBox(e.Item, b)
	}
	if !strings.HasSuffix(name, "chest") || e.Player.Sneaking() {
		return
	}
	facing := mcdata.Property(e.State, "facing")
	for _, side := range [2]string{"left", "right"} {
		d := clockwise[facing]
		if side == "right" {
			d.X, d.Z = -d.X, -d.Z
		}
		o := e.Pos.Add(d.X, 0, d.Z)
		other := w.Block(o)
		if mcdata.BlockName(other) != name || mcdata.Property(other, "facing") != facing || mcdata.Property(other, "type") != "single" {
			continue
		}
		pair := map[string]string{"left": "right", "right": "left"}[side]
		e.State = mcdata.With(e.State, "type", side)
		w.SetBlock(o, mcdata.With(other, "type", pair))
		return
	}
}

func (m *Manager) dig(e *server.DigEvent) {
	if e.Cancelled {
		return
	}
	r := m.room(e.Player.World())
	if b := r.get(e.Player.World(), e.Pos); b != nil {
		b.breaker = e.Player
	}
}

func (m *Manager) tick(w *server.World) {
	v, ok := m.rooms.Load(w)
	if !ok {
		return
	}
	r := v.(*room)
	changed := map[protocol.BlockPos]bool{}
	for pos, b := range r.blocks {
		state := w.Block(pos)
		if mcdata.BlockName(state) != b.name {
			if b.fresh { // never placed
				delete(r.blocks, pos)
			} else {
				m.destroy(r, w, pos, b)
			}
			continue
		}
		b.fresh = false
		if side := mcdata.Property(state, "type"); (side == "left" || side == "right") && strings.HasSuffix(b.name, "chest") {
			if _, ok := partner(w, pos); !ok {
				w.SetBlock(pos, mcdata.With(state, "type", "single"))
			}
		}
		switch {
		case isFurnace(b.name):
			if cookTick(w, pos, b) {
				changed[pos] = true
			}
		case b.name == "hopper" && mcdata.Property(state, "enabled") != "false":
			r.hopper(w, pos, b, changed)
		}
	}
	// Tell the comparators of what changed, however it did.
	for pos, b := range r.blocks {
		var sum uint64
		for i, it := range b.items {
			if !it.Empty() {
				sum += (uint64(i)+1)*1e12 + uint64(it.ID)*1000 + uint64(it.Count)
			}
		}
		if sum != b.contents {
			b.contents = sum
			w.UpdateRedstone(pos)
			if other, ok := partner(w, pos); ok {
				w.UpdateRedstone(other)
			}
		}
	}
	for _, win := range r.open {
		if win.shop != nil {
			m.shopTick(r, w, win)
			continue
		}
		var slots []*protocol.ItemStack
		if win.st == nil {
			slots = r.view(w, win.pos)
		}
		if slots == nil && win.st == nil || mcdata.BlockName(w.Block(win.pos)) != win.name || win.p.Eye().Distance(win.pos.Center()) > maxDistance {
			win.p.Send(&protocol.CloseWindow{WindowID: win.id})
			m.close(win.p, w)
			continue
		}
		if win.st != nil {
			continue
		}
		other, _ := partner(w, win.pos)
		b := r.blocks[win.pos]
		switch {
		case changed[win.pos] || changed[other]:
			r.show(win, slots)
		case isFurnace(win.name) && b.burn > 0:
			progress(win, b)
		}
	}
}

// destroy removes a container whose block is gone.
func (m *Manager) destroy(r *room, w *server.World, pos protocol.BlockPos, b *block) {
	delete(r.blocks, pos)
	drop := func(it protocol.ItemStack) {
		switch {
		case it.Empty():
		case m.Drop != nil:
			m.Drop(w, pos.Center(), it)
		case b.breaker != nil && b.breaker.World() == w:
			m.give(b.breaker, it)
		}
	}
	if isShulker(b.name) {
		if it := packBox(b); it.Extra[blockEntityTag] != nil {
			drop(it)
		}
		return
	}
	for _, it := range b.items {
		drop(it)
	}
}

// broken gives the item of a shulker box a player broke; a survival player
// gets it even when empty. Package drops leaves these to us (DropsItself).
func (m *Manager) broken(p *server.Player, pos protocol.BlockPos, state uint16) {
	name, w := mcdata.BlockName(state), p.World()
	if !isShulker(name) || w == nil {
		return
	}
	r := m.room(w)
	b := r.blocks[pos]
	if b == nil || b.name != name {
		b = &block{name: name}
	}
	b.breaker = p
	if p.GameMode() != protocol.Survival {
		m.destroy(r, w, pos, b)
		return
	}
	delete(r.blocks, pos)
	if m.Drop != nil {
		m.Drop(w, pos.Center(), packBox(b))
	} else {
		m.give(p, packBox(b))
	}
}

// cookTick runs a furnace for one tick and reports a change of its slots.
func cookTick(w *server.World, pos protocol.BlockPos, b *block) (changed bool) {
	in, fuel, out := &b.items[slotInput], &b.items[slotFuel], &b.items[slotOutput]
	result, ticks, ok := smelt(b.name, *in)
	ok = ok && (out.Empty() || same(*out, result) && int(out.Count) < mcdata.MaxStack(out.ID))
	if in.ID != b.cooking || in.Empty() {
		b.cooking, b.cook = in.ID, 0
	}
	b.cookMax = ticks
	lit := b.burn > 0
	if lit {
		b.burn--
	}
	if b.burn == 0 && ok {
		if t := fuelTicks(*fuel); t > 0 {
			if b.name != "furnace" {
				t /= 2
			}
			b.burn, b.burnMax = t, t
			if mcdata.ItemName(fuel.ID) == "lava_bucket" {
				*fuel = protocol.Stack(mcdata.ItemID("bucket"), 1)
			} else if fuel.Count--; fuel.Count <= 0 {
				*fuel = protocol.ItemStack{}
			}
			changed = true
		}
	}
	switch {
	case b.burn > 0 && ok:
		if b.cook++; b.cook >= ticks {
			b.cook = 0
			move(&result, out, 1)
			if in.Count--; in.Count <= 0 {
				*in = protocol.ItemStack{}
			}
			changed = true
		}
	case !ok:
		b.cook = 0
	default:
		b.cook = max(0, b.cook-2)
	}
	if now := b.burn > 0; now != lit {
		value := "false"
		if now {
			value = "true"
		}
		w.SetBlock(pos, mcdata.With(w.Block(pos), "lit", value))
		changed = true // also resends the emptied flame
	}
	return
}

var facings = map[string]protocol.BlockPos{"down": {Y: -1}, "north": {Z: -1}, "south": {Z: 1}, "west": {X: -1}, "east": {X: 1}}

// hopper pulls one item from the container right above and pushes one into the
// container it points to.
func (r *room) hopper(w *server.World, pos protocol.BlockPos, b *block, changed map[protocol.BlockPos]bool) {
	if b.cooldown > 0 {
		b.cooldown--
		return
	}
	own := r.view(w, pos)
	moved := false
	above := pos.Add(0, 1, 0)
	if from := r.view(w, above); from != nil {
		if isFurnace(r.blocks[above].name) { // the product, or the empty bucket
			out := []*protocol.ItemStack{from[slotOutput]}
			if it := *from[slotFuel]; !it.Empty() && mcdata.ItemName(it.ID) == "bucket" {
				out = append(out, from[slotFuel])
			}
			from = out
		}
		for _, src := range from {
			if boxed(r.blocks[pos].name, *src) {
				continue
			}
			if insert(src, own, 1) > 0 {
				changed[above], moved = true, true
				break
			}
		}
	}
	d := facings[mcdata.Property(w.Block(pos), "facing")]
	target := pos.Add(d.X, d.Y, d.Z)
	if to := r.view(w, target); to != nil {
		furnace := isFurnace(r.blocks[target].name)
		for _, src := range own {
			dst := to
			if furnace { // from above into the input, from the side into the fuel
				switch {
				case d.Y < 0:
					dst = to[slotInput : slotInput+1]
				case fuelTicks(*src) > 0:
					dst = to[slotFuel : slotFuel+1]
				default:
					continue
				}
			}
			if !src.Empty() && !boxed(r.blocks[target].name, *src) && insert(src, dst, 1) > 0 {
				changed[target], moved = true, true
				break
			}
		}
	}
	if moved {
		changed[pos] = true
		b.cooldown = hopperTicks - 1
	}
}

// viewers tells a trapped chest, or the pair of them, how many have it open.
func (r *room) viewers(w *server.World, pos protocol.BlockPos) {
	chest := []protocol.BlockPos{pos}
	if other, ok := partner(w, pos); ok {
		chest = append(chest, other)
	}
	n := 0
	for _, win := range r.open {
		if slices.Contains(chest, win.pos) {
			n++
		}
	}
	for _, q := range chest {
		w.SetChestViewers(q, n)
	}
}
