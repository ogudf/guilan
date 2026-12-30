package v775

import (
	"slices"
	"testing"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	v110 "github.com/ogudf/guilan/protocol/v110"
)

// releases are the schemas of testdata: minecraft-data has none after 26.1.
var releases = map[int32]string{775: "protocol775"}

func codec(t testing.TB, protocol int32) *v110.Codec {
	t.Helper()
	c, ok := p.NewCodec(protocol)
	if !ok {
		t.Fatal(protocol, "not registered")
	}
	return c.(*v110.Codec)
}

// packet is the number of a play packet of one direction, -1 if it has none.
func packet(c *v110.Codec, name string) int32 {
	if id, ok := c.Release().IDs[p.StatePlay].Serverbound[name]; ok {
		return id
	}
	return -1
}

// number is the ID of name in a built-in registry of a release.
func number(t *testing.T, protocol int32, registry, name string) int32 {
	t.Helper()
	i := slices.Index(load()[protocol].Names[registry], name)
	if i < 0 {
		t.Fatal(protocol, "unknown", registry, name)
	}
	return int32(i)
}

// full is an item with everything the raw tags carry.
func full(name string) p.ItemStack {
	s := p.Stack(mcdata.ItemID(name), 1)
	title, color := p.C("red", "nome"), int32(0x102030)
	s.Name, s.Lore, s.Color = &title, []p.Text{title}, &color
	s.Damage, s.Unbreakable = 3, true
	s.Enchants = []p.Enchant{{ID: "sharpness", Level: 2}}
	s.Instrument, s.Tag = "ponder_goat_horn", "k"
	s.HideFlags = 1 | 2 | 4 | 64
	s.Extra = p.Compound{
		"Potion": "minecraft:healing", "CustomPotionColor": int32(5), "CustomModelData": int32(7), "map": int32(2),
		"Trim":       p.Compound{"material": "minecraft:gold", "pattern": "minecraft:coast"},
		"SkullOwner": "Steve",
		"BlockEntityTag": p.Compound{"Base": int32(1),
			"Patterns": []any{p.Compound{"Pattern": "bs", "Color": int32(14)}},
			"Items": []any{p.Compound{"Slot": int8(3), "id": "minecraft:diamond_sword", "Count": int8(1),
				"tag": p.Compound{"Damage": int32(9)}}}},
	}
	return s
}
