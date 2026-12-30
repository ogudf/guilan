// Package v340 implements the codec for Java Edition 1.12 - 1.12.2 (protocols
// 335, 338 and 340), the link of the chain after v316. Packets were renumbered
// in 1.12 and again in 1.12.1, beds got a color and a block entity, a few
// sounds other names, and 1.12.2 made the keep alive ID a long. Import for side
// effects.
package v340

import (
	"slices"
	"strings"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
	"github.com/ogudf/guilan/protocol/v316"
)

// colors are the dye colors, in the numbering of the bed block entity.
var colors = []string{"white", "orange", "magenta", "light_blue", "yellow", "lime", "pink", "gray",
	"light_gray", "cyan", "purple", "blue", "brown", "green", "red", "black"}

// New returns the dialect of 1.12. Keep Alive follows the protocol number of
// the connection: a long from 340 on.
func New() *v110.Dialect {
	d := v316.New()
	const s = p.StatePlay

	varKeepAlive := v110.EncoderOf[p.KeepAlive](d, s)
	v110.On(d, s, func(c *v110.Codec, v *p.KeepAlive) ([][]byte, error) {
		if c.Protocol() < 340 {
			return varKeepAlive(c, v)
		}
		w := c.Packet("keep_alive")
		w.I64(v.ID)
		return v110.One(w)
	})
	varResponse := d.Decoder(s, "keep_alive")
	d.Read(s, "keep_alive", func(c *v110.Codec, r *p.Reader) p.Packet {
		if c.Protocol() < 340 {
			return varResponse(c, r)
		}
		return &p.KeepAliveResponse{ID: r.I64()}
	})

	entity := d.BlockEntity
	d.BlockEntity = func(c *v110.Codec, state uint16, pos p.BlockPos) (p.Compound, byte) {
		name := mcdata.BlockName(mcdata.Legacy(mcdata.ShowState(c.Protocol(), state)))
		if color, ok := strings.CutSuffix(name, "_bed"); ok {
			if i := slices.Index(colors, color); i >= 0 {
				return p.Compound{"id": "minecraft:bed", "x": pos.X, "y": pos.Y, "z": pos.Z, "color": int32(i)}, 11
			}
		}
		return entity(c, state, pos)
	}

	old := d.SoundName
	d.SoundName = func(name string) string { return old(soundNames.Replace(name)) }
	advancements(d)
	return d
}

// soundNames renames what only 1.12 has and calls otherwise; the older renames
// are of every release before the flattening, in v110.
var soundNames = strings.NewReplacer(
	"entity.illusioner.", "entity.illusion_illager.",
	"entity.parrot.imitate.illusioner", "entity.parrot.imitate.illusion_illager",
	"entity.parrot.imitate.evoker", "entity.parrot.imitate.evocation_illager",
	"entity.parrot.imitate.vindicator", "entity.parrot.imitate.vindication_illager",
	"entity.parrot.imitate.ender_dragon", "entity.parrot.imitate.enderdragon",
	"entity.parrot.imitate.magma_cube", "entity.parrot.imitate.magmacube",
)

// introduced is what 1.12 added, shown to 1.11 as something it has.
func introduced() mcdata.Step {
	s := mcdata.Step{
		Blocks:   map[string]string{},
		Items:    map[string]string{"knowledge_book": "book"},
		Entities: map[string]string{"parrot": "chicken", "illusioner": "villager"},
		Sounds:   sounds(),
	}
	for _, c := range colors {
		s.Blocks[c+"_glazed_terracotta"] = c + "_terracotta"
		s.Blocks[c+"_concrete"] = c + "_terracotta"
		s.Blocks[c+"_concrete_powder"] = c + "_wool"
		if c != "red" {
			s.Items[c+"_bed"] = "red_bed"
		}
	}
	return s
}

func sounds() map[string]string {
	m := map[string]string{
		"block.note_block.flute":              "block.note_block.harp",
		"block.note_block.guitar":             "block.note_block.harp",
		"block.note_block.bell":               "block.note_block.pling",
		"block.note_block.chime":              "block.note_block.pling",
		"block.note_block.xylophone":          "block.note_block.pling",
		"block.end_portal.spawn":              "entity.ender_dragon.death",
		"block.end_portal_frame.fill":         "entity.ender_eye.launch",
		"entity.ender_eye.death":              "",
		"entity.boat.paddle_land":             "",
		"entity.boat.paddle_water":            "",
		"entity.fishing_bobber.retrieve":      "entity.fishing_bobber.splash",
		"entity.player.hurt_drown":            "entity.player.hurt",
		"entity.player.hurt_on_fire":          "entity.player.hurt",
		"entity.illusioner.ambient":           "entity.evoker.ambient",
		"entity.illusioner.hurt":              "entity.evoker.hurt",
		"entity.illusioner.death":             "entity.evoker.death",
		"entity.illusioner.cast_spell":        "entity.evoker.cast_spell",
		"entity.illusioner.mirror_move":       "entity.evoker.cast_spell",
		"entity.illusioner.prepare_blindness": "entity.evoker.prepare_summon",
		"entity.illusioner.prepare_mirror":    "entity.evoker.prepare_summon",
		"entity.parrot.ambient":               "entity.chicken.ambient",
		"entity.parrot.hurt":                  "entity.chicken.hurt",
		"entity.parrot.death":                 "entity.chicken.death",
		"entity.parrot.step":                  "entity.chicken.step",
		"entity.parrot.eat":                   "entity.generic.eat",
		"entity.parrot.fly":                   "",
		"ui.toast.in":                         "",
		"ui.toast.out":                        "",
		"ui.toast.challenge_complete":         "",
	}
	for _, mob := range strings.Fields("blaze creeper elder_guardian ender_dragon enderman endermite evoker ghast " +
		"husk illusioner magma_cube polar_bear shulker silverfish skeleton slime spider stray vex vindicator witch " +
		"wither wither_skeleton wolf zombie zombie_pigman zombie_villager") {
		m["entity.parrot.imitate."+mob] = ""
	}
	return m
}

func init() {
	mcdata.Introduce(335, introduced())
	var releases []v110.Release
	for _, r := range []struct {
		protocol     int32
		tables, name string
	}{{335, "1.12", "1.12"}, {338, "1.12.1", "1.12.1"}, {340, "1.12.2", "1.12.2"}} {
		releases = append(releases, v110.Release{Protocol: r.protocol, Name: r.name, IDs: v110.IDs(r.tables)})
	}
	New().Register(releases...)
}
