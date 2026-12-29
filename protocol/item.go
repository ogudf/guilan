package protocol

// Enchant is an enchantment on an item (guilan name, e.g. "sharpness").
type Enchant struct {
	ID    string
	Level int16
}

// ItemStack is a version independent item. ID is an guilan item ID
// (see mcdata.ItemID). The zero value is an empty slot.
type ItemStack struct {
	ID          int32
	Count       int8
	Name        *Text
	Lore        []Text
	Enchants    []Enchant
	Damage      int32
	Unbreakable bool
	Instrument  string     // goat horn instrument ("ponder_goat_horn"), 1.19+
	Color       *int32     // leather dye, 0xRRGGBB
	HideFlags   int32      // 1 enchants, 2 modifiers, 4 unbreakable, 64 dye
	Charged     *ItemStack // loaded crossbow projectile
	Glint       bool       // enchant glint without a real enchantment
	Tag         string     // opaque server side tag set by the game, kept in NBT (TagKey)
	Extra       Compound   // additional raw 1.17 tags
}

// TagKey is the NBT key that carries ItemStack.Tag.
const TagKey = "guilan:tag"

// Empty reports whether the slot holds nothing.
func (s ItemStack) Empty() bool { return s.ID == 0 || s.Count <= 0 }

// Stack is a shorthand constructor.
func Stack(id int32, count int) ItemStack { return ItemStack{ID: id, Count: int8(count)} }

// Equipment slots.
const (
	EquipMainHand = iota
	EquipOffHand
	EquipFeet
	EquipLegs
	EquipChest
	EquipHead
	EquipBody // wolf armor etc.; not in 1.17
	EquipCount
)
