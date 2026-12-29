package items

import (
	"slices"
	"strings"
	"unicode"

	"github.com/ogudf/guilan/protocol"
)

const maxNameRunes = 32

// Sanitize rebuilds a stack coming from a client, keeping only what vanilla
// survival allows. It reports false for empty stacks and anything outside the
// catalog.
func Sanitize(in protocol.ItemStack) (protocol.ItemStack, bool) {
	info, ok := Get(in.ID)
	if !ok || in.Count <= 0 {
		return protocol.ItemStack{}, false
	}
	out := protocol.Stack(in.ID, min(int(in.Count), info.MaxStack))
	var kept []Enchantment
	for _, e := range in.Enchants {
		rule, ok := enchantment(e.ID)
		if !ok || e.Level <= 0 || !CanEnchant(info.Name, rule) ||
			slices.ContainsFunc(kept, func(o Enchantment) bool { return !Compatible(o, rule) }) {
			continue
		}
		kept = append(kept, rule)
		out.Enchants = append(out.Enchants, protocol.Enchant{ID: rule.Name, Level: min(e.Level, int16(rule.MaxLevel))})
	}
	if m := MaxDurability(info.Name); m > 0 {
		out.Unbreakable = in.Unbreakable
		out.Damage = max(0, min(in.Damage, int32(m-1)))
	}
	if in.Color != nil && strings.HasPrefix(info.Name, "leather_") {
		c := *in.Color & 0xffffff
		out.Color = &c
	}
	if holdsPotion(info.Name) {
		p := PotionName(in)
		if !slices.Contains(Potions(), p) {
			p = "water"
		}
		out.Extra = protocol.Compound{PotionKey: "minecraft:" + p}
	}
	if info.Name == "crossbow" && in.Charged != nil {
		if c, ok := Sanitize(*in.Charged); ok {
			if i, _ := Get(c.ID); i.Kind == Ammo {
				c.Count = 1
				out.Charged = &c
			}
		}
	}
	if in.Name != nil {
		clean := []rune(strings.Map(func(r rune) rune {
			if r == '§' || !unicode.IsPrint(r) {
				return -1
			}
			return r
		}, in.Name.Text))
		if len(clean) > 0 {
			t := protocol.C("white", string(clean[:min(len(clean), maxNameRunes)]))
			out.Name = &t
		}
	}
	return out, true
}

// SanitizeInventory sanitizes each slot, keeping positions.
func SanitizeInventory(inv []protocol.ItemStack) []protocol.ItemStack {
	out := make([]protocol.ItemStack, len(inv))
	for i, it := range inv {
		out[i], _ = Sanitize(it)
	}
	return out
}
