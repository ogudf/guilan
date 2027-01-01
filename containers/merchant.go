package containers

import (
	"encoding/binary"
	"reflect"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

// Merchant window slots.
const (
	slotPay  = 0
	slotPay2 = 1
	slotSold = 2
	shopSize = 3
)

// autoFill is the first release whose client expects the costs of the chosen
// offer to move into the window (1.14).
const autoFill = 477

// shop is the merchant side of a window.
type shop struct {
	m        *server.Merchant // shown
	source   *server.Merchant // opened
	entity   *server.Entity   // nil if none
	items    [2]protocol.ItemStack
	selected int    // of the offers sent
	offers   []int  // index in m.Trades of each offer sent
	version  uint32 // of the merchant when sent
}

// OpenMerchant shows the trading window of mc to p. entity is the one the
// window closes with and may be nil. It reports whether it opened. World
// goroutine of p.
func (m *Manager) OpenMerchant(p *server.Player, mc *server.Merchant, entity *server.Entity) bool {
	w := p.World()
	if w == nil || mc == nil || p.Restricted() || p.GameMode() == protocol.Spectator {
		return false
	}
	ev := &server.MerchantEvent{Player: p, Merchant: mc, Shop: mc, Entity: entity}
	call := func(f func(*server.MerchantEvent) bool) bool { return f(ev) }
	ok := m.hooks.MerchantOpen.Run(call) && mc.OnOpen.Run(call)
	s := &shop{m: ev.Merchant, source: mc, entity: entity}
	if !ok || ev.Cancelled || s.m == nil || !s.near(p, w) {
		return false
	}
	r := m.room(w)
	win := &window{p: p, name: "merchant", shop: s}
	m.close(p, w)
	last, _ := p.Value(lastIDKey{}).(byte)
	win.id = last%100 + 1
	p.SetValue(lastIDKey{}, win.id)
	r.open[p.ID()] = win
	p.SetValue(windowKey{}, win)
	p.Send(&protocol.OpenWindow{WindowID: win.id, Type: protocol.WindowMerchant, Title: s.m.Title})
	r.show(win, nil)
	s.send(win)
	return true
}

// BindMerchant makes a right click on e, of any type, open mc. It replaces e.OnInteract.
// World goroutine of e.
func (m *Manager) BindMerchant(e *server.Entity, mc *server.Merchant) {
	e.OnInteract = func(ev *server.InteractEvent) {
		if ev.Hand == protocol.MainHand {
			m.OpenMerchant(ev.Player, mc, e)
		}
	}
}

// CloseMerchant closes the trading window of p, if open.
func (m *Manager) CloseMerchant(p *server.Player) {
	if win := shopWindow(p); win != nil {
		p.Send(&protocol.CloseWindow{WindowID: win.id})
		m.close(p, p.World())
	}
}

func shopWindow(p *server.Player) *window {
	if win, _ := p.Value(windowKey{}).(*window); win != nil && win.shop != nil {
		return win
	}
	return nil
}

// near reports whether the entity, if any, is still there.
func (s *shop) near(p *server.Player, w *server.World) bool {
	e := s.entity
	return e == nil || e.Alive() && e.World() == w && p.Eye().Distance(e.Location().Vec3) <= maxDistance
}

// leave gives the costs back and tells the game.
func (m *Manager) leave(p *server.Player, s *shop) {
	p.SetValue(windowKey{}, nil) // first: a hook may open another window
	for i, it := range s.items {
		if !it.Empty() {
			s.items[i] = protocol.ItemStack{}
			m.give(p, it)
		}
	}
	call := func(f func(*server.Player, *server.Merchant) bool) bool { return f(p, s.m) }
	if m.hooks.MerchantClose.Run(call) {
		s.source.OnClose.Run(call)
	}
}

func (m *Manager) shopTick(r *room, w *server.World, win *window) {
	if !win.shop.near(win.p, w) {
		m.CloseMerchant(win.p)
		return
	}
	if win.shop.version != win.shop.m.Version() {
		m.refresh(r, win)
	}
}

// refresh redraws every window on the merchant of win.
func (m *Manager) refresh(r *room, win *window) {
	stale := win.shop.version != win.shop.m.Version()
	for _, o := range r.open {
		if o.shop == nil || o.shop.m != win.shop.m || o != win && !stale {
			continue
		}
		if o.shop.version != o.shop.m.Version() {
			o.shop.send(o)
		}
		r.show(o, nil)
	}
}

// send sends the offers; those without a cost or a product are left out.
func (s *shop) send(win *window) {
	client := win.p.Protocol()
	list := &protocol.TradeList{WindowID: win.id, Level: int32(s.m.Level), XP: int32(s.m.XP),
		ShowProgress: s.m.ShowProgress, CanRestock: true}
	s.offers = s.offers[:0]
	for i, t := range s.m.Trades {
		if t.Buy.Empty() || t.Sell.Empty() || len(s.offers) == 255 {
			continue
		}
		s.offers = append(s.offers, i)
		maxUses := t.MaxUses
		if maxUses <= 0 {
			maxUses = 1<<31 - 1
		}
		o := protocol.TradeOffer{Buy: label(client, t.Buy), Sell: label(client, t.Sell), Disabled: t.SoldOut(),
			Uses: int32(t.Uses), MaxUses: int32(maxUses), XP: int32(t.XP)}
		if !t.Buy2.Empty() {
			o.Buy2 = label(client, t.Buy2)
		}
		list.Trades = append(list.Trades, o)
	}
	s.version = s.m.Version()
	win.p.Send(list)
}

// pays reports whether have is of the kind cost asks for.
func pays(have, cost protocol.ItemStack) bool {
	if have.Empty() || have.ID != cost.ID {
		return false
	}
	plain := protocol.ItemStack{ID: cost.ID, Count: cost.Count, Tag: cost.Tag}
	if reflect.DeepEqual(plain, cost) {
		return have.Tag == cost.Tag
	}
	return same(have, cost)
}

// covers reports whether the inputs pay for t and how much of each is spent.
func (s *shop) covers(t server.Trade) (cost [2]int8, ok bool) {
	if t.Buy.Empty() || t.Sell.Empty() || t.SoldOut() {
		return cost, false
	}
	a, b := 0, 1
	if s.items[a].Empty() { // the only cost may be in either slot
		a, b = b, a
	}
	if !pays(s.items[a], t.Buy) || s.items[a].Count < t.Buy.Count {
		return cost, false
	}
	cost[a] = t.Buy.Count
	if t.Buy2.Empty() {
		return cost, s.items[b].Empty()
	}
	cost[b] = t.Buy2.Count
	return cost, pays(s.items[b], t.Buy2) && s.items[b].Count >= t.Buy2.Count
}

// match is the offer the inputs buy, as in vanilla: the selected one, or any
// while the first is selected.
func (s *shop) match() (index int, cost [2]int8, ok bool) {
	try := s.offers
	if s.selected > 0 && s.selected < len(s.offers) {
		try = s.offers[s.selected : s.selected+1]
	}
	for _, i := range try {
		if i < len(s.m.Trades) {
			if cost, ok = s.covers(s.m.Trades[i]); ok {
				return i, cost, true
			}
		}
	}
	return 0, cost, false
}

// view lists the window's slots; the product points at a copy.
func (s *shop) view() []*protocol.ItemStack {
	var sold protocol.ItemStack
	if i, _, ok := s.match(); ok {
		sold = s.m.Trades[i].Sell
	}
	return []*protocol.ItemStack{&s.items[slotPay], &s.items[slotPay2], &sold}
}

func (s *shop) render() []protocol.ItemStack {
	out := make([]protocol.ItemStack, 0, shopSize)
	for _, it := range s.view() {
		out = append(out, *it)
	}
	return out
}

// room reports how many of it fit in the slots.
func room36(it protocol.ItemStack, slots []protocol.ItemStack) (n int) {
	for _, have := range slots {
		switch {
		case have.Empty():
			n += mcdata.MaxStack(it.ID)
		case same(have, it):
			n += max(0, mcdata.MaxStack(it.ID)-int(have.Count))
		}
	}
	return
}

// sell handles a click on the product.
func (m *Manager) sell(sc *screen, p *server.Player, c *protocol.ClickWindow, inv []protocol.ItemStack,
	throw func(*protocol.ItemStack, int), flush func()) {
	s := sc.shop
	// buy makes one exchange. fits says whether the product of the offer has
	// where to go, and place puts the final one there, returning what is left.
	buy := func(place func(protocol.ItemStack) protocol.ItemStack, fits func(protocol.ItemStack) bool) bool {
		i, cost, ok := s.match()
		if !ok || !fits(s.m.Trades[i].Sell) {
			return false
		}
		t := s.m.Trades[i]
		ev := &server.TradeEvent{Player: p, Merchant: s.m, Shop: s.source, Index: i, Result: t.Sell,
			XP: t.XP, Reward: t.Reward}
		a := slotPay // the slot that pays Buy
		if s.items[a].Empty() {
			a = slotPay2
		}
		slots := [2]int{a, 1 - a}
		for k, j := range slots {
			if cost[j] > 0 {
				ev.Paid[k] = s.items[j]
				ev.Paid[k].Count = cost[j]
			}
		}
		call := func(f func(*server.TradeEvent) bool) bool { return f(ev) }
		flush() // hooks see the inventory as it is, and may change it
		ok = m.hooks.Trade.Run(call) && s.source.OnTrade.Run(call)
		flush()
		// A hook may have closed the window or changed the offers.
		if w := shopWindow(p); !ok || ev.Cancelled || ev.Result.Empty() || w == nil || w.shop != s || i >= len(s.m.Trades) {
			return false
		}
		for k, j := range slots {
			if s.items[j].Count -= max(0, min(ev.Paid[k].Count, s.items[j].Count)); s.items[j].Count <= 0 {
				s.items[j] = protocol.ItemStack{}
			}
		}
		left := place(ev.Result)
		s.m.Trades[i].Uses++
		s.m.XP += ev.XP
		s.m.Changed()
		flush()
		if !left.Empty() {
			m.give(p, left)
		}
		if ev.Reward > 0 {
			p.AddExperience(ev.Reward)
		}
		m.hooks.Traded.Run(call)
		flush()
		return true
	}
	switch c.Mode {
	case modeClick:
		buy(func(out protocol.ItemStack) protocol.ItemStack {
			move(&out, &sc.cursor, int(out.Count))
			return out
		}, func(out protocol.ItemStack) bool {
			return sc.cursor.Empty() || same(sc.cursor, out) && int(sc.cursor.Count)+int(out.Count) <= mcdata.MaxStack(out.ID)
		})
	case modeShift:
		storage := inv[server.SlotMain : server.SlotHotbar+9]
		var slots []*protocol.ItemStack
		for i := len(storage) - 1; i >= 0; i-- { // hotbar first, from the right
			slots = append(slots, &storage[i])
		}
		first, _, _ := s.match()
		for n := 0; n < 64*36; n++ {
			if i, _, ok := s.match(); !ok || i != first {
				return
			}
			if !buy(func(out protocol.ItemStack) protocol.ItemStack {
				insert(&out, slots, int(out.Count))
				return out
			}, func(out protocol.ItemStack) bool { return room36(out, storage) >= int(out.Count) }) {
				return
			}
		}
	case modeNumber:
		slot := server.SlotHotbar + int(c.Button)
		if c.Button == 40 {
			slot = server.SlotOffhand
		} else if c.Button < 0 || c.Button > 8 {
			return
		}
		buy(func(out protocol.ItemStack) protocol.ItemStack {
			if !inv[slot].Empty() { // a hook filled it
				return out
			}
			inv[slot] = out
			return protocol.ItemStack{}
		}, func(protocol.ItemStack) bool { return inv[slot].Empty() })
	case modeDrop:
		if m.Drop != nil && sc.cursor.Empty() {
			buy(func(out protocol.ItemStack) protocol.ItemStack {
				throw(&out, int(out.Count))
				return out
			}, func(protocol.ItemStack) bool { return true })
		}
	}
}

// packet takes the choice of an offer.
func (m *Manager) packet(p *server.Player, pk protocol.Packet) bool {
	switch v := pk.(type) {
	case *protocol.SelectTrade:
		m.selectTrade(p, int(v.Index))
	case *protocol.PluginMessage:
		if v.Channel == "MC|TrSel" && len(v.Data) == 4 {
			m.selectTrade(p, int(int32(binary.BigEndian.Uint32(v.Data))))
		}
	}
	return true
}

func (m *Manager) selectTrade(p *server.Player, n int) {
	win, w := shopWindow(p), p.World()
	if win == nil || w == nil || n < 0 || n >= len(win.shop.offers) {
		return
	}
	s := win.shop
	s.selected = n
	i := s.offers[n]
	if i >= len(s.m.Trades) {
		return
	}
	ok := m.hooks.TradeSelect.Run(func(f func(*server.Player, *server.Merchant, int) bool) bool { return f(p, s.m, i) })
	if !ok || shopWindow(p) != win || i >= len(s.m.Trades) {
		return
	}
	if p.Protocol() >= autoFill {
		s.fill(p, s.m.Trades[i])
	}
	m.room(w).show(win, nil)
}

// fill returns the inputs to the inventory and takes the costs of t from it.
func (s *shop) fill(p *server.Player, t server.Trade) {
	inv := p.Inventory()
	for j, it := range s.items {
		if !it.Empty() {
			s.items[j] = inv.Add(it)
		}
	}
	for j, cost := range [2]protocol.ItemStack{t.Buy, t.Buy2} {
		if cost.Empty() {
			continue
		}
		for slot := server.SlotMain; slot < server.SlotHotbar+9; slot++ {
			it := inv.Get(slot)
			if !pays(it, cost) {
				continue
			}
			if move(&it, &s.items[j], mcdata.MaxStack(it.ID)) > 0 {
				inv.Set(slot, it)
			}
		}
	}
}
