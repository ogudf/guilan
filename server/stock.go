package server

import "github.com/ogudf/guilan/protocol"

// Count adds up the items that match, the cursor included.
func (i *Inventory) Count(match func(protocol.ItemStack) bool) (n int) {
	for _, it := range i.slots {
		if !it.Empty() && match(it) {
			n += int(it.Count)
		}
	}
	if !i.cursor.Empty() && match(i.cursor) {
		n += int(i.cursor.Count)
	}
	return n
}

// Take removes n matching items, or none and reports false if there are fewer.
func (i *Inventory) Take(n int, match func(protocol.ItemStack) bool) bool {
	if i.Count(match) < n {
		return false
	}
	less := func(it protocol.ItemStack) (protocol.ItemStack, bool) {
		if n <= 0 || it.Empty() || !match(it) {
			return it, false
		}
		t := min(n, int(it.Count))
		n -= t
		if it.Count -= int8(t); it.Count <= 0 {
			it = protocol.ItemStack{}
		}
		return it, true
	}
	for slot := InventorySize - 1; slot >= 0; slot-- {
		if it, ok := less(i.slots[slot]); ok {
			i.Set(slot, it)
		}
	}
	if it, ok := less(i.cursor); ok {
		i.SetCursor(it)
	}
	return true
}
