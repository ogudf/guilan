package containers

import (
	"testing"

	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

func TestShopMatch(t *testing.T) {
	coin := item("emerald", 2)
	coin.Tag = "coin"
	m := server.NewMerchant(protocol.T("m"),
		server.Trade{Buy: item("emerald", 2), Sell: item("bread", 1), MaxUses: 1},
		server.Trade{Buy: item("emerald", 1), Buy2: item("stick", 1), Sell: item("apple", 1)},
		server.Trade{Buy: coin, Sell: item("cake", 1)})
	s := &shop{m: m, offers: []int{0, 1, 2}}
	check := func(what string, want int, ok bool) {
		t.Helper()
		if i, _, got := s.match(); got != ok || got && i != want {
			t.Errorf("%s: %d %v", what, i, got)
		}
	}
	check("empty", 0, false)
	s.items[slotPay2] = item("emerald", 2)
	check("either slot", 0, true)
	m.Trades[0].Uses = 1
	check("sold out", 0, false)
	m.Restock()
	s.items = [2]protocol.ItemStack{item("stick", 1), item("emerald", 1)}
	check("costs do not swap", 0, false)
	s.items = [2]protocol.ItemStack{item("emerald", 1), item("stick", 1)}
	check("two costs", 1, true)
	s.items = [2]protocol.ItemStack{coin}
	check("tagged currency", 2, true)
	s.selected = 1
	check("only the selected", 0, false)
}
