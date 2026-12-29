package v110

import (
	"maps"
	"strings"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
)

// Before the flattening there is one spawn egg item, and its tag names the mob:
// as written here up to 1.10, in the registry's form from 1.11 on.
const eggItemID = 383

type egg struct {
	old, id string
	since   int32
}

var eggs = func() map[string]egg {
	m := map[string]egg{}
	for name, old := range map[string]string{"creeper": "Creeper", "skeleton": "Skeleton", "spider": "Spider",
		"zombie": "Zombie", "slime": "Slime", "ghast": "Ghast", "enderman": "Enderman", "cave_spider": "CaveSpider",
		"silverfish": "Silverfish", "blaze": "Blaze", "magma_cube": "LavaSlime", "bat": "Bat", "witch": "Witch",
		"endermite": "Endermite", "guardian": "Guardian", "shulker": "Shulker", "pig": "Pig", "sheep": "Sheep",
		"cow": "Cow", "chicken": "Chicken", "squid": "Squid", "wolf": "Wolf", "mooshroom": "MushroomCow",
		"ocelot": "Ozelot", "horse": "EntityHorse", "rabbit": "Rabbit", "villager": "Villager"} {
		m[name] = egg{old: old, id: name, since: 107}
	}
	m["zombified_piglin"] = egg{old: "PigZombie", id: "zombie_pigman", since: 107}
	m["polar_bear"] = egg{old: "PolarBear", id: "polar_bear", since: 210}
	for _, name := range []string{"wither_skeleton", "stray", "husk", "zombie_villager", "donkey", "mule",
		"skeleton_horse", "zombie_horse", "elder_guardian", "llama", "vex"} {
		m[name] = egg{id: name, since: 315}
	}
	m["evoker"] = egg{id: "evocation_illager", since: 315}
	m["vindicator"] = egg{id: "vindication_illager", since: 315}
	m["parrot"] = egg{id: "parrot", since: 335}
	return m
}()

// wire is the EntityTag id of an egg.
func (e egg) wire(protocol int32) string {
	if protocol < 315 {
		return e.old
	}
	return "minecraft:" + e.id
}

// writeEgg writes s if it is a spawn egg the client can show: its own, or the
// one of the mob standing in for it, named and marked.
func writeEgg(c *Codec, w *p.Writer, s p.ItemStack) bool {
	mob, ok := strings.CutSuffix(mcdata.ItemName(s.ID), "_spawn_egg")
	if !ok {
		return false
	}
	shown := mob
	e, ok := eggs[shown]
	if !ok || e.since > c.rel.Protocol {
		shown = mcdata.Show(mcdata.EntityContent, c.rel.Protocol, mob)
		if e, ok = eggs[shown]; !ok || e.since > c.rel.Protocol {
			return false
		}
	}
	var mark p.Compound
	if shown != mob {
		s, mark = Disguise(s, eggItemID)
	}
	w.I16(eggItemID)
	w.I8(s.Count)
	w.I16(0)
	tag := c.rel.d.ItemTag(c, s)
	if tag == nil {
		tag = p.Compound{}
	}
	maps.Copy(tag, mark)
	tag["EntityTag"] = p.Compound{"id": e.wire(c.rel.Protocol)}
	w.NBT(tag)
	return true
}

// eggItem is the guilan item of a spawn egg the client sends.
func eggItem(c *Codec, id int16, tag p.Compound) (int32, bool) {
	entity, _ := tag["EntityTag"].(p.Compound)
	name, _ := entity["id"].(string)
	if id != eggItemID || name == "" {
		return 0, false
	}
	for mob, e := range eggs {
		if e.since <= c.rel.Protocol && e.wire(c.rel.Protocol) == name {
			item := itemIDs()[mob+"_spawn_egg"]
			return item, item != 0
		}
	}
	return 0, false
}
