package items

import (
	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

func stack(n string, count int) protocol.ItemStack { return protocol.Stack(mcdata.ItemID(n), count) }

func ench(it protocol.ItemStack, n string, l int) protocol.ItemStack {
	it.Enchants = append(it.Enchants, protocol.Enchant{ID: n, Level: int16(l)})
	return it
}
