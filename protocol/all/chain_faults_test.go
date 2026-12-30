package all_test

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	v110 "github.com/ogudf/guilan/protocol/v110"
)

// sent is the slot a codec writes for item, as the client would send it back.
func sent(t *testing.T, c *v110.Codec, item p.ItemStack) []byte {
	out, err := c.Encode(p.StatePlay, &p.SetSlot{Slot: 36, Item: item})
	if err != nil {
		t.Fatal(err)
	}
	r := &p.Reader{B: out[0]}
	r.VarInt()
	r.I8()
	if c.Protocol() >= 756 {
		r.VarInt()
	}
	r.I16()
	return r.B
}

func chain(t *testing.T, n int32) *v110.Codec {
	c, ok := p.NewCodec(n)
	if !ok {
		t.Fatal(n)
	}
	return c.(*v110.Codec)
}

func TestCreativeItemsComeBack(t *testing.T) {
	for _, n := range []int32{107, 110, 210, 315, 316, 340, 393, 404, 498, 578, 754, 755, 756} {
		c := chain(t, n)
		for _, name := range []string{"red_dye", "green_dye", "yellow_dye", "creeper_spawn_egg",
			"zombified_piglin_spawn_egg", "parrot_spawn_egg", "hoglin_spawn_egg", "husk_spawn_egg"} {
			id := mcdata.ItemID(name)
			r := &p.Reader{B: sent(t, c, p.Stack(id, 1))}
			if back := c.Dialect().ReadSlot(c, r); r.Err != nil || back.ID != id || back.Name != nil {
				t.Error(n, name, "came back as", mcdata.ItemName(back.ID), back.Name, r.Err)
			}
		}
	}
}

func TestEggsNameTheirMob(t *testing.T) {
	for n, want := range map[int32]string{107: "PigZombie", 340: "minecraft:zombie_pigman"} {
		c := chain(t, n)
		r := &p.Reader{B: sent(t, c, p.Stack(mcdata.ItemID("zombified_piglin_spawn_egg"), 1))}
		id, _, damage := r.I16(), r.I8(), r.I16()
		entity, _ := r.NBT()["EntityTag"].(p.Compound)
		if id != 383 || damage != 0 || entity["id"] != want {
			t.Error(n, id, damage, entity)
		}
	}
}

func TestSoundsBefore112(t *testing.T) {
	for _, n := range []int32{107, 210, 316, 340} {
		c := chain(t, n)
		for name, want := range map[string]string{"block.ender_chest.open": "block.enderchest.open",
			"block.slime_block.step": "block.slime.step", "music_disc.cat": "record.cat"} {
			if got := c.Dialect().SoundName(name); got != want {
				t.Error(n, name, got)
			}
		}
	}
}

func TestJukeboxAndDryCoral(t *testing.T) {
	disc := mcdata.ItemID("music_disc_cat")
	dry, _ := mcdata.LookupState("dead_tube_coral_fan")
	dry = mcdata.With(dry, "waterlogged", "false")
	bush, _ := mcdata.LookupState("dead_bush")
	for _, n := range []int32{107, 340, 404, 754, 755} {
		c := chain(t, n)
		out, err := c.Encode(p.StatePlay, &p.WorldEvent{Event: 1010, Data: disc})
		if err != nil {
			t.Fatal(err)
		}
		r := &p.Reader{B: out[0]}
		r.VarInt()
		r.I32()
		r.I64()
		want, _ := c.Item(disc)
		if got := r.I32(); got != want || n < 393 && got != 2257 {
			t.Error(n, "disc", got, want)
		}
		if n < 393 && c.State(dry) != c.State(bush) {
			t.Error(n, "dry coral", c.State(dry))
		}
	}
}
