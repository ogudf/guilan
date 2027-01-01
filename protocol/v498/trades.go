package v498

import (
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
)

// Releases that changed the trade list.
const (
	restockList = 490 // 1.14.3: can restock
	demandList  = 498 // 1.14.4: demand
	solidList   = 759 // 1.19: the second cost is always a slot
	countedList = 760 // 1.19.1: the number of offers is a VarInt
	costList    = 766 // 1.20.5: costs are not slots
)

// tradeList is the trade_list packet of every release from 1.14.
func tradeList(c *v110.Codec, v *p.TradeList) ([][]byte, error) {
	w, version, d := c.Packet("trade_list"), c.Protocol(), c.Dialect()
	w.VarInt(int32(v.WindowID))
	trades := v.Trades[:min(len(v.Trades), 255)]
	if version >= countedList {
		w.VarInt(int32(len(trades)))
	} else {
		w.Byte(byte(len(trades)))
	}
	cost := func(it p.ItemStack) {
		if version < costList {
			d.WriteSlot(c, w, it)
			return
		}
		id, _ := c.Item(it.ID)
		w.VarInt(id)
		w.VarInt(int32(it.Count))
		w.VarInt(0) // no components required
	}
	for _, t := range trades {
		cost(t.Buy)
		d.WriteSlot(c, w, t.Sell)
		switch {
		case version >= solidList && version < costList:
			cost(t.Buy2)
		default:
			w.Bool(!t.Buy2.Empty())
			if !t.Buy2.Empty() {
				cost(t.Buy2)
			}
		}
		w.Bool(t.Disabled)
		w.I32(t.Uses)
		w.I32(t.MaxUses)
		w.I32(t.XP)
		w.I32(0)   // special price
		w.F32(0.0) // price multiplier
		if version >= demandList {
			w.I32(0)
		}
	}
	w.VarInt(v.Level)
	w.VarInt(v.XP)
	w.Bool(v.ShowProgress)
	if version >= restockList {
		w.Bool(v.CanRestock)
	}
	return v110.One(w)
}
