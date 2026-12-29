package all_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
)

func banner(color int32) p.Compound {
	return p.Compound{"Patterns": []any{p.Compound{"Pattern": "bs", "Color": color}}}
}

// What the containers keep in item tags survives the creative inventory on
// every release of the chain.
func TestCreativeKeepsTags(t *testing.T) {
	box := p.Compound{"BlockEntityTag": p.Compound{"Items": []any{
		p.Compound{"Slot": int8(3), "id": "minecraft:white_banner", "Count": int8(2), "tag": p.Compound{
			"BlockEntityTag": banner(1), "display": p.Compound{"Name": `{"text":"a","italic":false}`}}},
		p.Compound{"Slot": int8(4), "id": "minecraft:diamond_sword", "Count": int8(1), "tag": p.Compound{
			"Damage": int32(7), "Enchantments": []any{p.Compound{"id": "sharpness", "lvl": int16(2)}}}},
	}}}
	for name, extra := range map[string]p.Compound{
		"shulker_box":        box,
		"white_banner":       {"BlockEntityTag": banner(14)},
		"diamond_chestplate": {"Trim": p.Compound{"material": "minecraft:gold", "pattern": "minecraft:eye"}},
		"filled_map": {"map": int32(5), "map_scale": int8(2), "map_scale_direction": int32(1),
			"map_locked": int8(1)},
	} {
		for _, n := range chainProtocols() {
			c := chain(t, n)
			item := p.Stack(mcdata.ItemID(name), 1)
			item.Extra = extra
			r := &p.Reader{B: sent(t, c, item)}
			back := c.Dialect().ReadSlot(c, r)
			if r.Err != nil || back.ID != item.ID || !reflect.DeepEqual(back.Extra, extra) {
				t.Error(n, name, back.ID, back.Extra, r.Err)
			}
		}
	}
}

// Before 1.13 the colors of banner patterns count the other way.
func TestLegacyBannerColors(t *testing.T) {
	item := p.Stack(mcdata.ItemID("white_banner"), 1)
	item.Extra = p.Compound{"BlockEntityTag": banner(1)}
	for n, want := range map[int32]int32{107: 14, 340: 14, 393: 1, 762: 1} {
		c := chain(t, n)
		be, _ := c.Dialect().ItemTag(c, item)["BlockEntityTag"].(p.Compound)
		if !reflect.DeepEqual(be, banner(want)) {
			t.Error(n, be)
		}
	}
	if !reflect.DeepEqual(item.Extra, p.Compound{"BlockEntityTag": banner(1)}) {
		t.Error("the stack changed", item.Extra)
	}
}

func TestClientTagsAreHostile(t *testing.T) {
	inner := p.Compound{"id": "minecraft:shulker_box", "Count": int8(1), "Slot": int8(0), "tag": p.Compound{
		"BlockEntityTag": p.Compound{"Items": []any{p.Compound{"id": "minecraft:stone", "Count": int8(1)}}},
		"display":        p.Compound{"Name": `{"text":"x","click\u0045vent":{"action":"run_command","value":"/op a"}}`},
		"junk":           strings.Repeat("a", 100)}}
	got := p.ClientTags(p.Compound{"junk": int8(1), "Trim": "x", "map": "x",
		"BlockEntityTag": p.Compound{"Command": "/op a", "Items": []any{inner, "x", p.Compound{"id": int8(1)}}}})
	want := p.Compound{"BlockEntityTag": p.Compound{"Items": []any{p.Compound{"id": "minecraft:shulker_box",
		"Count": int8(1), "Slot": int8(0), "tag": p.Compound{"display": p.Compound{"Name": `{"text":"x"}`}}}}}}
	if !reflect.DeepEqual(got, want) {
		t.Error(got)
	}
	var huge []any
	for range 27 {
		lore := make([]any, 32)
		for i := range lore {
			lore[i] = strings.Repeat("a", 2000)
		}
		huge = append(huge, p.Compound{"id": "minecraft:stone", "Count": int8(1),
			"tag": p.Compound{"display": p.Compound{"Lore": lore}}})
	}
	if got := p.ClientTags(p.Compound{"BlockEntityTag": p.Compound{"Items": huge}}); got != nil {
		t.Error("kept a huge box")
	}
}

func TestClientTagsKeepModelAndOwner(t *testing.T) {
	owner := p.Compound{"Name": "Notch", "Id": []int32{1, 2, 3, 4},
		"Properties": p.Compound{"textures": []any{p.Compound{"Value": "v", "Signature": "s"}}}}
	want := p.Compound{"CustomModelData": int32(7), "SkullOwner": owner}
	if got := p.ClientTags(want); !reflect.DeepEqual(got, want) {
		t.Error(got)
	}
	bad := p.Compound{"CustomModelData": "7", "SkullOwner": p.Compound{"Name": strings.Repeat("a", 17), "Id": []int32{1}}}
	if got := p.ClientTags(bad); got != nil {
		t.Error("kept", got)
	}
}
