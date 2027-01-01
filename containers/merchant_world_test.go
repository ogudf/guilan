package containers_test

import (
	"testing"
	"time"

	"github.com/ogudf/guilan"
	"github.com/ogudf/guilan/containers"
	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/world"
)

func TestTrading(t *testing.T) {
	var (
		m        *containers.Manager
		w        *server.World
		traded   int
		closed   int
		refuse   bool
		stack    = func(n string, c int) protocol.ItemStack { return protocol.Stack(mcdata.ItemID(n), c) }
		merchant = server.NewMerchant(protocol.T("Padeiro"),
			server.Trade{Buy: stack("emerald", 2), Sell: stack("bread", 3), MaxUses: 4, XP: 5})
	)
	h, err := guilan.Start(guilan.Config{Addr: "127.0.0.1:0", Setup: func(s *server.Server) (err error) {
		m = containers.Attach(s)
		s.Hooks.Trade.Add(func(*server.TradeEvent) bool { return !refuse })
		s.Hooks.Traded.Add(server.Pass(func(*server.TradeEvent) { traded++ }))
		s.Hooks.MerchantClose.Add(server.Pass2(func(*server.Player, *server.Merchant) { closed++ }))
		w, err = s.NewWorld("spawn", world.NewFlat(32, 64))
		return err
	}})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Stop(protocol.T("fim"), 3*time.Second)
	p, err := h.Server.AddVirtualPlayer("bot", nil, w, protocol.At(0, 64, 0), protocol.Survival)
	if err != nil {
		t.Fatal(err)
	}
	do := func(fn func()) {
		done := make(chan struct{})
		w.Post(func() { defer close(done); fn() })
		<-done
	}
	time.Sleep(200 * time.Millisecond)
	do(func() {
		inv := p.Inventory()
		inv.Set(server.SlotMain, stack("emerald", 11))
		if !m.OpenMerchant(p, merchant, nil) {
			t.Fatal("did not open")
		}
		click := func(slot, mode int) {
			c := &protocol.ClickWindow{WindowID: 1, Slot: int16(slot), Mode: int32(mode)}
			for _, h := range h.Server.Hooks.Click.All() {
				h(p, c)
			}
		}
		pick := func() {
			for _, h := range h.Server.Hooks.Packet.All() {
				h(p, &protocol.PluginMessage{Channel: "MC|TrSel", Data: []byte{0, 0, 0, 0}})
			}
		}
		// The client's inventory starts after the 3 slots: move the emeralds in.
		click(3, 0)
		click(0, 0)
		refuse = true
		click(2, 0)
		if !inv.Cursor().Empty() || traded != 0 {
			t.Error("refused trade happened")
		}
		refuse = false
		click(2, 0)
		if got := inv.Cursor(); got.Count != 3 || traded != 1 || merchant.XP != 5 {
			t.Errorf("one trade: %+v %d %d", got, traded, merchant.XP)
		}
		click(20, 0) // put the bread down
		click(2, 1)  // shift: until the limit of 4
		bread := inv.Count(func(it protocol.ItemStack) bool { return it.ID == mcdata.ItemID("bread") })
		if traded != 4 || bread != 12 || !merchant.Trades[0].SoldOut() {
			t.Errorf("shift: %d trades, %d bread", traded, bread)
		}
		pick()
		m.CloseMerchant(p)
		emeralds := inv.Count(func(it protocol.ItemStack) bool { return it.ID == mcdata.ItemID("emerald") })
		if emeralds != 3 || closed != 1 {
			t.Errorf("after closing: %d emeralds, %d closes", emeralds, closed)
		}
	})
	do(func() {
		inv := p.Inventory()
		inv.Clear()
		inv.Set(server.SlotMain, stack("emerald", 5))
		shop := server.NewMerchant(protocol.T("Loja"), server.Trade{Buy: stack("emerald", 5), Sell: stack("bread", 1)})
		var opened, closedShop int
		shop.OnOpen.Add(func(e *server.MerchantEvent) bool {
			opened++
			e.Merchant = e.Merchant.Clone()
			e.Merchant.Trades[0].Buy = stack("emerald", 4)
			return true
		})
		shop.OnClose.Add(server.Pass2(func(*server.Player, *server.Merchant) { closedShop++ }))
		shop.OnTrade.Add(func(e *server.TradeEvent) bool {
			if e.Paid[0].Count != 4 || e.Shop != shop {
				t.Errorf("event: %+v", e)
			}
			e.Paid[0].Count = 1
			e.Result = stack("cake", 1)
			e.Player.Inventory().Set(server.SlotHotbar, stack("stick", 2))
			return true
		})
		if !m.OpenMerchant(p, shop, nil) {
			t.Fatal("did not open")
		}
		id := byte(2)
		for _, slot := range []int{3, 0, 2} {
			for _, h := range h.Server.Hooks.Click.All() {
				h(p, &protocol.ClickWindow{WindowID: id, Slot: int16(slot)})
			}
		}
		if got := inv.Cursor(); got.ID != mcdata.ItemID("cake") {
			t.Errorf("result: %+v", got)
		}
		if got := inv.Get(server.SlotHotbar); got.Count != 2 {
			t.Errorf("item given by the hook: %+v", got)
		}
		m.CloseMerchant(p)
		left := inv.Count(func(it protocol.ItemStack) bool { return it.ID == mcdata.ItemID("emerald") })
		if left != 4 || opened != 1 || closedShop != 1 || shop.Trades[0].Buy.Count != 5 {
			t.Errorf("%d emeralds, %d %d", left, opened, closedShop)
		}
	})
}
