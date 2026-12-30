package v754

import (
	"bytes"
	"testing"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
)

// Netherite and the rest of 1.16 reach 1.16 as themselves and 1.15 as
// something it has, coming back as what they are.
func TestContent(t *testing.T) {
	for _, name := range []string{"netherite_sword", "netherite_ingot", "netherite_block", "crimson_planks",
		"blackstone", "warped_sign"} {
		for _, n := range []int32{578, 735, 754} {
			c := codec(n)
			s := p.Stack(mcdata.ItemID(name), 1)
			own, _ := c.Item(s.ID)
			w := &p.Writer{}
			c.Dialect().WriteSlot(c, w, s)
			got := c.Dialect().ReadSlot(c, &p.Reader{B: w.B})
			if own == 0 || got.ID != s.ID || got.Name != nil {
				t.Error(n, name, own, mcdata.ItemName(got.ID), got.Name)
			}
		}
	}
	if got := mcdata.Show(mcdata.ItemContent, 578, "netherite_sword"); got != "diamond_sword" {
		t.Error(got)
	}
	for _, name := range []string{"netherite_block", "soul_campfire", "crimson_stairs", "polished_blackstone_wall"} {
		s := mcdata.State(name)
		if mcdata.ShowState(735, s) != s || mcdata.ShowState(578, s) == s || codec(578).State(s) == 0 {
			t.Error(name)
		}
	}
	for _, name := range []string{"netherite_block", "chain", "soul_lantern"} {
		if codec(735).State(mcdata.State(name)) == 0 || codec(754).State(mcdata.State(name)) == 0 {
			t.Error(name, "is air")
		}
	}
	for _, name := range []string{"zombified_piglin", "piglin", "hoglin", "strider", "zoglin"} {
		for _, n := range []int32{735, 754} {
			if _, ok := codec(n).EntityType(mcdata.EntityID(name)); !ok {
				t.Error(n, name)
			}
		}
	}
}

func TestSounds(t *testing.T) {
	for _, x := range []struct {
		protocol   int32
		name, want string
	}{
		{754, "entity.zombie_pigman.hurt", "entity.zombified_piglin.hurt"},
		{754, "entity.zombified_piglin.hurt", "entity.zombified_piglin.hurt"},
		{578, "entity.zombified_piglin.hurt", "entity.zombie_pigman.hurt"},
		{754, "music.nether", "music.nether.nether_wastes"},
		{578, "block.netherite_block.step", "block.metal.step"},
	} {
		out, err := codec(x.protocol).Encode(p.StatePlay, &p.Sound{Name: x.name})
		if err != nil || len(out) != 1 || !bytes.Contains(out[0], append([]byte{byte(len(x.want))}, x.want...)) {
			t.Errorf("%d %s: %q %v", x.protocol, x.name, out, err)
		}
	}
}
