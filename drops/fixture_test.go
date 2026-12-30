package drops_test

import (
	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

func item(n string, c int) protocol.ItemStack { return protocol.Stack(mcdata.ItemID(n), c) }
