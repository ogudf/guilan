package items

import (
	"bytes"
	"encoding/gob"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

// Lookup is a stack of an item by name; unlike mcdata.ItemID it does not panic
// on an unknown one, for names from a database or a configuration.
func Lookup(name string, count int) (protocol.ItemStack, bool) {
	id, ok := mcdata.LookupItem(name)
	if !ok {
		return protocol.ItemStack{}, false
	}
	return protocol.Stack(id, count), true
}

// Builder makes a stack with a name and description; see New.
type Builder struct{ it protocol.ItemStack }

// New starts an item, one of it. Unknown names panic.
func New(name string) Builder { return Builder{protocol.Stack(mcdata.ItemID(name), 1)} }

func upright(t protocol.Text) protocol.Text { t.NoItalic = true; return t }

// Count of the stack.
func (b Builder) Count(n int) Builder { b.it.Count = int8(n); return b }

// Name shown, without the italics the client gives custom names.
func (b Builder) Name(t protocol.Text) Builder { t = upright(t); b.it.Name = &t; return b }

// Lore adds description lines.
func (b Builder) Lore(lines ...protocol.Text) Builder {
	for _, l := range lines {
		b.it.Lore = append(b.it.Lore[:len(b.it.Lore):len(b.it.Lore)], upright(l))
	}
	return b
}

// Enchant adds an enchantment.
func (b Builder) Enchant(id string, level int) Builder {
	b.it.Enchants = append(b.it.Enchants[:len(b.it.Enchants):len(b.it.Enchants)], protocol.Enchant{ID: id, Level: int16(level)})
	return b
}

// Tag is the game's own mark, kept by the server.
func (b Builder) Tag(tag string) Builder { b.it.Tag = tag; return b }

// Glint shines without an enchantment.
func (b Builder) Glint() Builder { b.it.Glint = true; return b }

// Unbreakable never wears out.
func (b Builder) Unbreakable() Builder { b.it.Unbreakable = true; return b }

// Clean hides the enchantment, attribute and unbreakable lines of the tooltip.
func (b Builder) Clean() Builder { b.it.HideFlags |= 1 | 2 | 4; return b }

// Stack is the result.
func (b Builder) Stack() protocol.ItemStack { return b.it }

// Saved is a whole stack as it can be kept in a database: the item by name, so
// that it outlives changes of ids.
type Saved struct {
	Item  string `json:"item"`
	Data  []byte `json:"data,omitempty"`  // the other fields; the JSON of Text loses some
	Extra []byte `json:"extra,omitempty"` // NBT, which keeps the number types
}

// Save turns a stack into what Load reads back.
func Save(it protocol.ItemStack) Saved {
	if it.Empty() {
		return Saved{}
	}
	s := Saved{Item: mcdata.ItemName(it.ID)}
	if len(it.Extra) > 0 {
		var w protocol.Writer
		w.NBT(it.Extra)
		s.Extra = w.B
	}
	it.ID, it.Extra = 0, nil
	if c := it.Charged; c != nil {
		plain := *c
		plain.Extra = nil
		it.Charged = &plain
	}
	var b bytes.Buffer
	if err := gob.NewEncoder(&b).Encode(it); err != nil {
		panic("items: " + err.Error()) // only if ItemStack gains a type gob cannot take
	}
	s.Data = b.Bytes()
	return s
}

// Load restores a saved stack; false for an empty, unknown or damaged one.
func Load(s Saved) (protocol.ItemStack, bool) {
	var it protocol.ItemStack
	id, ok := mcdata.LookupItem(s.Item)
	if !ok || gob.NewDecoder(bytes.NewReader(s.Data)).Decode(&it) != nil {
		return protocol.ItemStack{}, false
	}
	it.ID = id
	if len(s.Extra) > 0 {
		r := protocol.Reader{B: s.Extra}
		if c := r.NBT(); r.Err == nil {
			it.Extra = c
		}
	}
	return it, !it.Empty()
}
