package containers

import (
	"slices"
	"strings"

	"github.com/ogudf/guilan/items"
	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

// label names, on a copy shown in a window, an item the client is too old for:
// it sees only a lookalike.
func label(client int32, it protocol.ItemStack) protocol.ItemStack {
	if t, ok := it.Extra[trimTag].(protocol.Compound); ok && client < trimProtocol {
		m, _ := t["material"].(string)
		p, _ := t["pattern"].(string)
		line := protocol.C("gray", "Enfeite "+strings.TrimPrefix(p, "minecraft:")+" de "+strings.TrimPrefix(m, "minecraft:"))
		line.NoItalic = true
		it.Lore = append(slices.Clone(it.Lore), line)
	}
	if it.Empty() || items.MinVersion(protocol.Stack(it.ID, 1)) <= client {
		return it
	}
	t := protocol.T(items.Title(mcdata.ItemName(it.ID)))
	t.NoItalic = true
	switch {
	case it.Name == nil:
		it.Name = &t
	case it.Name.Plain() != t.Text && it.Name.Plain() != "> "+t.Text:
		it.Lore = append(slices.Clone(it.Lore), t)
	}
	return it
}
