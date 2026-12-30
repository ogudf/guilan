package containers

import (
	"reflect"
	"testing"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

func TestShulkerItem(t *testing.T) {
	name := protocol.T("Meu")
	name.NoItalic = true
	lore := protocol.C("gray", "x")
	color := int32(0x123456)
	full := protocol.ItemStack{ID: mcdata.ItemID("crossbow"), Count: 1, Name: &name, Lore: []protocol.Text{lore},
		Enchants: []protocol.Enchant{{ID: "multishot", Level: 1}}, Damage: 3, Unbreakable: true, Color: &color, HideFlags: 5,
		Glint: true, Tag: "k", Instrument: "ponder_goat_horn", Extra: protocol.Compound{"Potion": "minecraft:water"}}
	arrow := item("arrow", 1)
	full.Charged = &arrow
	b := &block{name: "red_shulker_box", items: make([]protocol.ItemStack, 27)}
	b.items[0], b.items[26] = full, item("dirt", 64)
	it := packBox(b)
	var w protocol.Writer
	w.NBT(it.Extra) // must be encodable as it is
	got := &block{name: b.name, items: make([]protocol.ItemStack, 27)}
	unpackBox(it, got)
	if !reflect.DeepEqual(got.items, b.items) {
		t.Fatalf("%+v", got.items[0])
	}
	if got.box.Extra != nil || it.Extra[blockEntityTag] == nil {
		t.Fatal("box", got.box)
	}
	// Hostile contents are ignored.
	bad := item("red_shulker_box", 1)
	bad.Extra = protocol.Compound{blockEntityTag: protocol.Compound{"Items": []any{
		"x", protocol.Compound{"Slot": int8(99), "id": "minecraft:dirt", "Count": int8(1)},
		protocol.Compound{"Slot": int8(-1), "id": "minecraft:dirt", "Count": int8(1)},
		protocol.Compound{"Slot": int8(1), "id": "minecraft:shulker_box", "Count": int8(1)},
	}}}
	empty := &block{name: b.name, items: make([]protocol.ItemStack, 27)}
	unpackBox(bad, empty)
	for _, s := range empty.items {
		if !s.Empty() {
			t.Fatal(s)
		}
	}
}
