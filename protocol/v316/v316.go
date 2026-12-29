// Package v316 implements the codec for Java Edition 1.11 - 1.11.2 (protocols
// 315 and 316), the link of the chain after v210. The packet numbers are those
// of 1.9.4; the action bar became a title action, Collect Item got a count, the
// type of Spawn Mob a VarInt, the cursor of Block Place floats, and the mobs
// that were variants of older ones types of their own. Import for side effects.
package v316

import (
	"strings"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
	"github.com/ogudf/guilan/protocol/v210"
)

// New returns the dialect of 1.11.
func New() *v110.Dialect {
	d := v210.New()
	const s = p.StatePlay

	v110.On(d, s, func(c *v110.Codec, v *p.ActionBar) ([][]byte, error) { return c.Title(2, &v.Message) })
	d.Titles = v110.TitleActions{Times: 3, Hide: 4, Reset: 5}
	v110.On(d, s, func(c *v110.Codec, v *p.CollectItem) ([][]byte, error) {
		w := c.Packet("collect")
		w.VarInt(v.Collected)
		w.VarInt(v.Collector)
		w.VarInt(int32(v.Count))
		return v110.One(w)
	})
	d.WriteMobType = (*p.Writer).VarInt
	d.ReadCursor = func(r *p.Reader) p.Vec3 {
		return p.Vec3{X: float64(v110.F32(r)), Y: float64(v110.F32(r)), Z: float64(v110.F32(r))}
	}
	for _, mob := range []string{"husk", "stray", "wither_skeleton", "elder_guardian", "zombie_villager",
		"donkey", "mule", "zombie_horse", "skeleton_horse"} {
		delete(d.Variants, mob)
	}
	old := d.SoundName
	d.SoundName = func(name string) string { return old(soundNames.Replace(name)) }
	d.BlockEntityIDs = map[string]string{"banner": "minecraft:banner", "skull": "minecraft:skull"}
	return d
}

// soundNames renames the mobs that 1.11 calls otherwise.
var soundNames = strings.NewReplacer("entity.evoker.", "entity.evocation_illager.",
	"entity.evoker_fangs.", "entity.evocation_fangs.", "entity.vindicator.", "entity.vindication_illager.")

// introduced is what 1.11 added, shown to 1.10 as something it has.
func introduced() mcdata.Step {
	s := mcdata.Step{
		Blocks: map[string]string{"observer": "dispenser", "shulker_box": "purple_terracotta"},
		Items:  map[string]string{"totem_of_undying": "golden_apple", "shulker_shell": "flint"},
		// The nine variants of older mobs became types of their own.
		Entities: map[string]string{"elder_guardian": "guardian", "wither_skeleton": "skeleton",
			"zombie_villager": "zombie", "skeleton_horse": "horse", "zombie_horse": "horse", "donkey": "horse",
			"mule": "horse", "llama": "horse", "llama_spit": "snowball", "evoker": "villager",
			"vindicator": "villager", "vex": "bat", "evoker_fangs": "area_effect_cloud"},
		Enchants:  map[string]string{"binding_curse": "", "vanishing_curse": ""},
		Particles: map[string]string{"totem_of_undying": "happy_villager", "spit": "cloud"},
		Sounds:    sounds(),
	}
	for _, c := range []string{"white", "orange", "magenta", "light_blue", "yellow", "lime", "pink", "gray",
		"light_gray", "cyan", "purple", "blue", "brown", "green", "red", "black"} {
		s.Blocks[c+"_shulker_box"] = c + "_terracotta"
	}
	return s
}

// introduced1111 is what 1.11.1 added: 1.11.1 and 1.11.2 are protocol 316.
var introduced1111 = mcdata.Step{
	Items:    map[string]string{"iron_nugget": "gold_nugget"},
	Enchants: map[string]string{"sweeping": ""},
}

func sounds() map[string]string {
	m := map[string]string{
		"block.shulker_box.open":       "block.chest.open",
		"block.shulker_box.close":      "block.chest.close",
		"entity.elder_guardian.flop":   "entity.guardian.flop",
		"entity.evoker_fangs.attack":   "entity.zombie.attack_iron_door",
		"entity.llama.ambient":         "entity.donkey.ambient",
		"entity.llama.angry":           "entity.donkey.angry",
		"entity.llama.chest":           "entity.donkey.chest",
		"entity.llama.death":           "entity.donkey.death",
		"entity.llama.eat":             "entity.horse.eat",
		"entity.llama.hurt":            "entity.donkey.hurt",
		"entity.llama.spit":            "entity.snowball.throw",
		"entity.llama.step":            "entity.horse.step",
		"entity.llama.swag":            "entity.horse.saddle",
		"entity.mule.chest":            "entity.donkey.chest",
		"entity.vex.charge":            "entity.bat.takeoff",
		"item.armor.equip_elytra":      "item.armor.equip_leather",
		"item.bottle.empty":            "item.bucket.empty",
		"item.totem.use":               "entity.player.levelup",
		"entity.evoker.cast_spell":     "entity.witch.drink",
		"entity.evoker.prepare_attack": "entity.witch.drink",
		"entity.evoker.prepare_summon": "entity.witch.drink",
		"entity.evoker.prepare_wololo": "entity.witch.drink",
	}
	for mob, as := range map[string]string{"evoker": "witch", "vindicator": "zombie_villager", "vex": "bat"} {
		for _, sound := range []string{"ambient", "hurt", "death"} {
			m["entity."+mob+"."+sound] = "entity." + as + "." + sound
		}
	}
	return m
}

func init() {
	mcdata.Introduce(315, introduced())
	mcdata.Introduce(316, introduced1111)
	ids := v110.IDs("1.9.4")
	New().Register(v110.Release{Protocol: 315, Name: "1.11", IDs: ids},
		v110.Release{Protocol: 316, Name: "1.11.2", IDs: ids})
}
