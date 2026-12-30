package containers

import (
	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

func item(n string, c int) protocol.ItemStack { return protocol.Stack(mcdata.ItemID(n), c) }

// table is a station window as click builds it.
func table(name string) (*station, *screen, []protocol.ItemStack) {
	st := &station{name: name}
	mine := make([]protocol.ItemStack, server.InventorySize)
	s := &screen{st: st, name: name, n: stationSlots, slots: st.view()}
	for i := server.SlotMain; i < server.SlotHotbar+9; i++ {
		s.slots = append(s.slots, &mine[i])
	}
	return st, s, mine
}

func at(slot, mode, button int) *protocol.ClickWindow {
	c := &protocol.ClickWindow{}
	c.Slot, c.Mode, c.Button = int16(slot), int32(mode), int8(button)
	return c
}

func count(name string, mine []protocol.ItemStack, more ...protocol.ItemStack) (n int) {
	for _, it := range append(more, mine...) {
		if !it.Empty() && mcdata.ItemName(it.ID) == name {
			n += int(it.Count)
		}
	}
	return
}
