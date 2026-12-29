package server

import (
	"reflect"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

// Player inventory slot numbers (window 0).
const (
	SlotHelmet     = 5
	SlotChestplate = 6
	SlotLeggings   = 7
	SlotBoots      = 8
	SlotMain       = 9  // 9..35
	SlotHotbar     = 36 // 36..44
	SlotOffhand    = 45
	InventorySize  = 46
)

// Inventory is the server authoritative inventory of a player. Chest menus
// belong to the UI layer (Hooks.Click and Hooks.Closed).
type Inventory struct {
	p      *Player
	slots  [InventorySize]protocol.ItemStack
	cursor protocol.ItemStack
	held   int // 0..8
}

// Inventory of the player.
func (p *Player) Inventory() *Inventory { return &p.inv }

// Get returns a slot.
func (i *Inventory) Get(slot int) protocol.ItemStack {
	if slot < 0 || slot >= InventorySize {
		return protocol.ItemStack{}
	}
	return i.slots[slot]
}

// Set changes a slot and tells the client.
func (i *Inventory) Set(slot int, it protocol.ItemStack) {
	if slot < 0 || slot >= InventorySize {
		return
	}
	if it.Empty() {
		it = protocol.ItemStack{}
	}
	i.slots[slot] = it
	i.p.sendSlot(slot)
}

// Clear empties everything.
func (i *Inventory) Clear() {
	i.slots = [InventorySize]protocol.ItemStack{}
	i.cursor = protocol.ItemStack{}
	i.p.SyncInventory()
}

// Held is the selected hotbar index (0-8).
func (i *Inventory) Held() int { return i.held }

// HeldItem is the main hand item.
func (i *Inventory) HeldItem() protocol.ItemStack { return i.slots[SlotHotbar+i.held] }

// SetHeld selects a hotbar slot.
func (i *Inventory) SetHeld(n int) {
	if n >= 0 && n < 9 {
		i.held = n
		i.p.Send(&protocol.HeldItemChange{Slot: int8(n)})
	}
}

// Hand returns the item of a hand and its slot.
func (i *Inventory) Hand(h protocol.Hand) (protocol.ItemStack, int) {
	slot := SlotHotbar + i.held
	if h == protocol.OffHand {
		slot = SlotOffhand
	}
	return i.slots[slot], slot
}

func (i *Inventory) equipment() (e [protocol.EquipCount]protocol.ItemStack) {
	e[protocol.EquipMainHand] = i.HeldItem()
	e[protocol.EquipOffHand] = i.slots[SlotOffhand]
	e[protocol.EquipHead] = i.slots[SlotHelmet]
	e[protocol.EquipChest] = i.slots[SlotChestplate]
	e[protocol.EquipLegs] = i.slots[SlotLeggings]
	e[protocol.EquipFeet] = i.slots[SlotBoots]
	return
}

// shownEquipment is what other players receive of an inventory: the main hand,
// as the first slot, and the armor. The off hand is never sent.
func (i *Inventory) shownEquipment() (e [protocol.EquipCount]protocol.ItemStack) {
	all := i.equipment()
	for _, slot := range [...]int{protocol.EquipMainHand, protocol.EquipFeet, protocol.EquipLegs, protocol.EquipChest, protocol.EquipHead} {
		e[slot] = disguise(all[slot])
	}
	return
}

// Raw tags that change how an item looks.
var visibleTags = []string{"Potion", "CustomPotionColor", "CustomModelData", "SkullOwner", "Trim"}

// disguise keeps only what is needed to draw an item. It is built from nothing
// so that a new ItemStack field is hidden until listed here. Enchantments become
// a bare glint and damage, name, lore and server tags are left out.
func disguise(it protocol.ItemStack) protocol.ItemStack {
	if it.Empty() {
		return protocol.ItemStack{}
	}
	out := protocol.ItemStack{ID: it.ID, Count: it.Count, Color: it.Color, Glint: it.Glint || len(it.Enchants) > 0}
	if it.Charged != nil {
		c := disguise(*it.Charged)
		out.Charged = &c
	}
	for _, k := range visibleTags {
		if v, ok := it.Extra[k]; ok {
			if out.Extra == nil {
				out.Extra = protocol.Compound{}
			}
			out.Extra[k] = v
		}
	}
	return out
}

// SyncInventory resends the player's own inventory.
func (p *Player) SyncInventory() {
	p.Send(&protocol.WindowItems{WindowID: 0, Items: append([]protocol.ItemStack(nil), p.inv.slots[:]...), Cursor: p.inv.cursor})
	p.Send(&protocol.SetSlot{WindowID: -1, Slot: -1, Item: p.inv.cursor})
}

func (p *Player) sendSlot(slot int) {
	p.Send(&protocol.SetSlot{WindowID: 0, Slot: int16(slot), Item: p.inv.slots[slot]})
}

// Cursor is the stack held by the mouse in an open window.
func (i *Inventory) Cursor() protocol.ItemStack { return i.cursor }

// SetCursor changes it and tells the client.
func (i *Inventory) SetCursor(it protocol.ItemStack) {
	if it.Empty() {
		it = protocol.ItemStack{}
	}
	i.cursor = it
	i.p.Send(&protocol.SetSlot{WindowID: -1, Slot: -1, Item: it})
}

// SameItem reports stacks that can merge.
func SameItem(a, b protocol.ItemStack) bool {
	a.Count, b.Count = 0, 0
	return reflect.DeepEqual(a, b)
}

// Add stores a stack in the hotbar and then the main inventory, merging with
// equal stacks first. It returns what did not fit.
func (i *Inventory) Add(it protocol.ItemStack) protocol.ItemStack {
	var order [36]int
	for n := range order {
		order[n] = SlotHotbar + n
		if n >= 9 {
			order[n] = SlotMain + n - 9
		}
	}
	for _, empty := range [2]bool{false, true} {
		for _, slot := range order {
			have := i.slots[slot]
			if it.Empty() || have.Empty() != empty || !empty && !SameItem(have, it) {
				continue
			}
			used := 0
			if !empty {
				used = int(have.Count)
			}
			n := min(int(it.Count), mcdata.MaxStack(it.ID)-used)
			if n <= 0 {
				continue
			}
			next := it
			next.Count = int8(used + n)
			i.Set(slot, next)
			it.Count -= int8(n)
		}
	}
	if it.Empty() {
		return protocol.ItemStack{}
	}
	return it
}
