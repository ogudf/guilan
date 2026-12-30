package v763

import (
	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	v110 "github.com/ogudf/guilan/protocol/v110"
)

var releases = map[int32]string{763: "protocol763", 764: "protocol764", 765: "protocol765", 766: "protocol766"}

func codec(n int32) *v110.Codec {
	c, _ := p.NewCodec(n)
	return c.(*v110.Codec)
}

// full is an item with everything the raw tags carry.
func full(name string) p.ItemStack {
	s := p.Stack(mcdata.ItemID(name), 1)
	title, color := p.C("red", "nome"), int32(0x102030)
	s.Name, s.Lore, s.Color = &title, []p.Text{title}, &color
	s.Damage, s.Unbreakable = 3, true
	s.Enchants = []p.Enchant{{ID: "sharpness", Level: 2}}
	s.Instrument, s.Tag = "ponder_goat_horn", "k"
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
