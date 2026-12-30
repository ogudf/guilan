package protocol

import (
	"reflect"
	"strings"
	"testing"
)

func TestClientTags(t *testing.T) {
	if got := ClientTags(Compound{"unknown": int8(1), "map": "wrong type", "Potion": strings.Repeat("x", 100)}); got != nil {
		t.Fatal("kept", got)
	}
	tex := Compound{"Value": "v", "Signature": "s", "x": "y"}
	got := ClientTags(Compound{
		"SkullOwner": Compound{"Name": "bob", "Id": []int32{1, 2, 3, 4}, "Properties": Compound{"textures": []any{tex, tex}}},
		"Trim":       Compound{"material": "iron", "pattern": "coast"},
		"BlockEntityTag": Compound{
			"Base":     int32(1),
			"Patterns": []any{Compound{"Pattern": "bs", "Color": int32(2)}, Compound{"Pattern": "bs", "Color": int32(99)}},
			"Items": []any{Compound{"id": "stone", "Count": int8(1), "Slot": int8(0), "tag": Compound{
				"BlockEntityTag": Compound{"Items": []any{Compound{"id": "dirt", "Count": int8(1)}}},
				"display":        Compound{"Name": `{"text":"a","clickEvent":{}}`, "Lore": []any{"plain"}},
				"Enchantments":   []any{Compound{"id": "sharpness", "lvl": int16(1)}, Compound{"id": "x"}},
			}}, Compound{"id": "", "Count": int8(1)}},
		},
	})
	want := Compound{
		"SkullOwner": Compound{"Name": "bob", "Id": []int32{1, 2, 3, 4},
			"Properties": Compound{"textures": []any{Compound{"Value": "v", "Signature": "s"}}}},
		"Trim": Compound{"material": "iron", "pattern": "coast"},
		"BlockEntityTag": Compound{
			"Base":     int32(1),
			"Patterns": []any{Compound{"Pattern": "bs", "Color": int32(2)}},
			// A box inside a box loses its contents.
			"Items": []any{Compound{"id": "stone", "Count": int8(1), "Slot": int8(0), "tag": Compound{
				"display":      Compound{"Name": `{"text":"a"}`, "Lore": []any{"plain"}},
				"Enchantments": []any{Compound{"id": "sharpness", "lvl": int16(1)}},
			}}},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got  %#v\nwant %#v", got, want)
	}
}

func TestLegacyBannerColors(t *testing.T) {
	in := Compound{"BlockEntityTag": Compound{
		"Base":     int32(0),
		"Patterns": []any{Compound{"Color": int32(15)}},
		"Items":    []any{Compound{"tag": Compound{"BlockEntityTag": Compound{"Base": int32(1)}}}},
	}}
	out := LegacyBannerColors(in)
	be := out["BlockEntityTag"].(Compound)
	if be["Base"] != int32(15) || be["Patterns"].([]any)[0].(Compound)["Color"] != int32(0) {
		t.Fatal(be)
	}
	if in["BlockEntityTag"].(Compound)["Base"] != int32(0) {
		t.Fatal("input modified")
	}
	if !reflect.DeepEqual(LegacyBannerColors(out), in) {
		t.Fatal("twice is not the original")
	}
}
