package all_test

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
)

// testdata/gen.py builds it from the game's data.
//
//go:embed testdata/registries.json.gz
var registriesGz []byte

type registryBlock struct {
	Name     string
	Min, Max int32
	Props    []json.RawMessage
}

type entry struct {
	name         string
	id, internal int32
	kind         string
}

func (e *entry) UnmarshalJSON(b []byte) error {
	return json.Unmarshal(b, &[]any{&e.name, &e.id, &e.internal, &e.kind})
}

type release struct {
	Release      string
	Protocols    []int32
	Sounds       []string
	Effects      []int32
	Entities     []entry
	Enchantments map[string]int32
	// Since 1.13.
	Blocks    []registryBlock
	Items     map[string]int32
	Particles map[string]int32
	// Before it.
	BlockIDs              []int32
	ItemIDs               map[int32][]int32
	BlockNames, ItemNames map[string]string
	ParticleIDs           []int32
}

func releases(t *testing.T) []release {
	z, err := gzip.NewReader(bytes.NewReader(registriesGz))
	if err != nil {
		t.Fatal(err)
	}
	var out []release
	if err := json.NewDecoder(z).Decode(&out); err != nil {
		t.Fatal(err)
	}
	return out
}

// report gathers the faults of one kind, so that a broken table does not flood
// the log.
type report struct {
	t     *testing.T
	found map[string][]int32 // fault -> protocols
}

func (r *report) add(protocol int32, format string, args ...any) {
	k := fmt.Sprintf(format, args...)
	if !slices.Contains(r.found[k], protocol) {
		r.found[k] = append(r.found[k], protocol)
	}
}

func newReport(t *testing.T) *report {
	r := &report{t: t, found: map[string][]int32{}}
	t.Cleanup(func() {
		keys := slices.Sorted(maps.Keys(r.found))
		sort.SliceStable(keys, func(i, j int) bool { return r.found[keys[i]][0] < r.found[keys[j]][0] })
		for i, k := range keys {
			if i == 200 {
				t.Errorf("... %d more", len(keys)-i)
				break
			}
			t.Error(k, r.found[k])
		}
	})
	return r
}

// renamed gives what a release calls an guilan name it does not have as such.
func renamed(name string, has func(string) bool) (string, bool) {
	if has(name) {
		return name, true
	}
	for _, old := range map[string][]string{
		"dirt_path": {"grass_path"}, "oak_sign": {"sign"}, "oak_wall_sign": {"wall_sign"},
		"green_dye": {"cactus_green"}, "red_dye": {"rose_red"}, "yellow_dye": {"dandelion_yellow"},
		"smooth_stone_slab": {"stone_slab"}, "zombified_piglin": {"zombie_pigman"},
		"zombified_piglin_spawn_egg": {"zombie_pigman_spawn_egg"},
	}[name] {
		if has(old) {
			return old, true
		}
	}
	return "", false
}

func each(t *testing.T, f func(rel *release, protocol int32)) {
	all := releases(t)
	for i := range all {
		for _, n := range all[i].Protocols {
			f(&all[i], n)
		}
	}
}

func TestBlocksExist(t *testing.T) {
	bad := newReport(t)
	each(t, func(rel *release, n int32) {
		c := chain(t, n)
		if n >= 393 {
			byName := map[string]*registryBlock{}
			for i := range rel.Blocks {
				byName[rel.Blocks[i].Name] = &rel.Blocks[i]
			}
			for s := range mcdata.States() {
				state := uint16(s)
				wire, name := c.State(state), mcdata.BlockName(state)
				i := sort.Search(len(rel.Blocks), func(i int) bool { return rel.Blocks[i].Max >= wire })
				if i == len(rel.Blocks) || wire < rel.Blocks[i].Min {
					bad.add(n, "block %s: state %d does not exist", name, wire)
					continue
				}
				got := rel.Blocks[i]
				if got.Name == "air" && !strings.HasSuffix(name, "air") && name != "light" && name != "structure_void" {
					bad.add(n, "block %s is invisible", name)
				}
				want, ok := renamed(name, func(s string) bool { return byName[s] != nil })
				if !ok || mcdata.Show(mcdata.BlockContent, n, name) != name {
					continue
				}
				if got.Name != want {
					bad.add(n, "block %s shown as %s", name, got.Name)
					continue
				}
				offset := int(wire - got.Min)
				for i := len(got.Props) - 1; i >= 0; i-- {
					var prop string
					var values []string
					if err := json.Unmarshal(got.Props[i], &[]any{&prop, &values}); err != nil {
						t.Fatal(err)
					}
					v := values[offset%len(values)]
					offset /= len(values)
					own := mcdata.Property(state, prop)
					if len(values) == 2 && values[0] == "true" && (own == "none" || own == "low" || own == "tall") {
						own = strconv.FormatBool(own != "none") // walls before 1.16
					}
					if own != "" && own != v && slices.Contains(values, own) {
						bad.add(n, "block %s: %s=%s sent as %s", name, prop, own, v)
					}
				}
			}
			return
		}
		named := map[string]bool{}
		for _, v := range rel.BlockNames {
			name, _, _ := strings.Cut(strings.TrimPrefix(v, "minecraft:"), "[")
			named[name] = true
		}
		for s := range mcdata.States() {
			state := uint16(s)
			wire, name := c.State(state), mcdata.BlockName(state)
			id, meta := wire>>4, wire&15
			if !slices.Contains(rel.BlockIDs, id) {
				bad.add(n, "block %s: id %d does not exist", name, id)
				continue
			}
			if id == 0 {
				if !strings.HasSuffix(name, "air") && name != "light" && name != "structure_void" {
					bad.add(n, "block %s is invisible", name)
				}
				continue
			}
			want, ok := renamed(name, func(s string) bool { return named[s] })
			if !ok || mcdata.Show(mcdata.BlockContent, n, name) != name {
				continue
			}
			got, _, _ := strings.Cut(strings.TrimPrefix(rel.BlockNames[fmt.Sprintf("%d:%d", id, meta)], "minecraft:"), "[")
			if got != want {
				bad.add(n, "block %s sent as %d:%d %q", name, id, meta, got)
			}
		}
	})
}

// guilanItems lists the item IDs of the guilan.
func guilanItems() (ids []int32) {
	for id := int32(1); id < 2*mcdata.ExtBase; id++ {
		if mcdata.ItemName(id) != "" {
			ids = append(ids, id)
		}
	}
	return ids
}

func TestItemsExist(t *testing.T) {
	bad := newReport(t)
	each(t, func(rel *release, n int32) {
		c := chain(t, n)
		numbers := slices.Collect(maps.Values(rel.Items))
		named := map[string]bool{}
		for _, v := range rel.ItemNames {
			named[strings.TrimPrefix(v, "minecraft:")] = true
		}
		for _, id := range guilanItems() {
			name := mcdata.ItemName(id)
			if name == "air" {
				continue
			}
			wire, damage := c.Item(id)
			if strings.HasSuffix(name, "_spawn_egg") && n < 393 {
				wire = 383 // by tag
			}
			if wire == 0 {
				// Of the content after 1.20 whose link does not declare a
				// stand-in there is nothing to show.
				if id >= mcdata.ExtBase && mcdata.Origin(mcdata.ItemContent, name) == 0 {
					continue
				}
				bad.add(n, "item %s cannot be shown", name)
				continue
			}
			if n >= 393 {
				if !slices.Contains(numbers, wire) {
					bad.add(n, "item %s: number %d does not exist", name, wire)
					continue
				}
				want, ok := renamed(name, func(s string) bool { _, ok := rel.Items[s]; return ok })
				if ok && mcdata.Show(mcdata.ItemContent, n, name) == name && rel.Items[want] != wire {
					bad.add(n, "item %s sent as %d, is %d", name, wire, rel.Items[want])
				}
			} else {
				damages, ok := rel.ItemIDs[wire]
				if !ok {
					bad.add(n, "item %s: id %d does not exist", name, wire)
					continue
				}
				if damage != 0 && !slices.Contains(damages, int32(damage)) {
					bad.add(n, "item %s: %d has no damage %d", name, wire, damage)
				}
				want, ok := renamed(name, func(s string) bool { return named[s] })
				if ok && !strings.HasSuffix(name, "_spawn_egg") && mcdata.Show(mcdata.ItemContent, n, name) == name {
					if name == "red_bed" && n < 335 {
						want = "white_bed" // the only bed, named as 1.12 numbers it
					}
					if got := strings.TrimPrefix(rel.ItemNames[fmt.Sprintf("%d:%d", wire, damage)], "minecraft:"); got != want {
						bad.add(n, "item %s sent as %d:%d %q", name, wire, damage, got)
					}
				}
			}
			// What the creative inventory sends back.
			r := &p.Reader{B: sent(t, c, p.Stack(id, 1))}
			if back := c.Dialect().ReadSlot(c, r); r.Err != nil || back.ID != id || back.Name != nil {
				bad.add(n, "item %s comes back as %q (named %v, %v)", name, mcdata.ItemName(back.ID), back.Name != nil, r.Err)
			}
		}
	})
}

// only encodes a packet and returns the body of the first one written, nil if
// the release has nothing for it.
func body(t *testing.T, n int32, pk p.Packet) *p.Reader {
	out, err := chain(t, n).Encode(p.StatePlay, pk)
	if err != nil {
		t.Fatal(n, err)
	}
	if len(out) == 0 {
		return nil
	}
	r := &p.Reader{B: out[0]}
	r.VarInt()
	return r
}

func TestEntitiesExist(t *testing.T) {
	bad := newReport(t)
	all := releases(t)
	// The numbers of the mobs did not change when 1.11 gave them names.
	oldNames := map[int32]string{}
	for _, rel := range all {
		if rel.Release == "1.11" {
			for _, e := range rel.Entities {
				if e.kind == "mob" {
					oldNames[e.internal] = e.name
				}
			}
		}
	}
	each(t, func(rel *release, n int32) {
		c := chain(t, n)
		mobs, names := map[int32]bool{}, map[string]int32{}
		for _, e := range rel.Entities {
			number, name := e.internal, e.name
			if n < 315 {
				if e.kind != "mob" {
					continue
				}
				name = oldNames[e.internal]
			}
			if n < 477 && e.kind == "object" {
				continue
			}
			mobs[number], names[name] = true, number
		}
		for id := int32(0); id < mcdata.ExtBase+100; id++ {
			name := mcdata.EntityName(id)
			if name == "" || name == "player" {
				continue
			}
			wire, ok := c.EntityType(id)
			want, has := renamed(name, func(s string) bool { _, ok := names[s]; return ok })
			// Before 1.14 only mobs share this numbering.
			if ok && !mobs[wire] && (n >= 477 || has) {
				bad.add(n, "entity %s: type %d does not exist", name, wire)
			}
			if has && mcdata.Show(mcdata.EntityContent, n, name) == name && (!ok || wire != names[want]) {
				bad.add(n, "mob %s sent as %d %v, is %d", name, wire, ok, names[want])
			}
		}
	})
}

func TestEffectsExist(t *testing.T) {
	bad := newReport(t)
	each(t, func(rel *release, n int32) {
		for id := range 128 {
			name := mcdata.EffectName(int8(id))
			if name == "" {
				continue
			}
			r := body(t, n, &p.EntityEffect{EntityID: 1, Effect: int8(id)})
			if r == nil {
				if slices.Contains(rel.Effects, int32(id)) {
					bad.add(n, "effect %s is dropped", name)
				}
				continue
			}
			if n < 47 {
				r.I32()
			} else {
				r.VarInt()
			}
			var wire int32
			if n >= 758 {
				wire = r.VarInt()
			} else {
				wire = int32(r.I8())
			}
			if !slices.Contains(rel.Effects, wire) {
				bad.add(n, "effect %s: number %d does not exist", name, wire)
			}
		}
	})
}

// The effects the guilan numbers after those of 1.20 reach the releases that
// have them.
func TestNewEffectsAreSent(t *testing.T) {
	for _, n := range chainProtocols() {
		if n < 767 {
			continue
		}
		for _, name := range []string{"infested", "oozing", "weaving", "wind_charged"} {
			id := mcdata.EffectID(name)
			for _, pk := range []p.Packet{&p.EntityEffect{EntityID: 1, Effect: id}, &p.RemoveEntityEffect{EntityID: 1, Effect: id}} {
				if id == 0 || body(t, n, pk) == nil {
					t.Error(n, name, id, "dropped")
				}
			}
		}
	}
}

func TestEnchantmentsExist(t *testing.T) {
	bad := newReport(t)
	each(t, func(rel *release, n int32) {
		c := chain(t, n)
		for id := range int32(200) {
			name := mcdata.EnchantName(id)
			if name == "" {
				continue
			}
			item := p.Stack(mcdata.ItemID("diamond_sword"), 1)
			item.Enchants = []p.Enchant{{ID: name, Level: 2}}
			r := &p.Reader{B: sent(t, c, item)}
			back := c.Dialect().ReadSlot(c, r)
			want := mcdata.Show(mcdata.EnchantContent, n, name)
			_, has := rel.Enchantments[want]
			has = has && want != ""
			// The client is shown only what it has, and every one comes back.
			var tag p.Compound
			if n < 766 { // components after: see the tests of the links
				tag = c.Dialect().ItemTag(c, item)
			}
			key := "ench"
			if n >= 393 {
				key = "Enchantments"
			}
			l, _ := tag[key].([]any)
			shown := len(l) == 1 && len(l[0].(p.Compound)) > 0
			switch {
			case r.Err != nil:
				bad.add(n, "enchantment %s: %v", name, r.Err)
			case len(back.Enchants) != 1 || back.Enchants[0] != item.Enchants[0]:
				bad.add(n, "enchantment %s comes back as %v", name, back.Enchants)
			case n < 763 && has != shown && !(name == "sweeping" && n == 316):
				bad.add(n, "enchantment %s: shown %v", name, shown)
			}
			if n < 393 && has && shown {
				if int32(l[0].(p.Compound)["id"].(int16)) != rel.Enchantments[want] {
					bad.add(n, "enchantment %s: number %v, is %d", name, l, rel.Enchantments[want])
				}
			}
		}
	})
}

// oldParticles are the particle names of 1.7.
var oldParticles = strings.Fields("explode largeexplode hugeexplosion fireworksSpark bubble splash wake suspended " +
	"depthsuspend crit magicCrit smoke largesmoke spell instantSpell mobSpell mobSpellAmbient witchMagic dripWater " +
	"dripLava angryVillager happyVillager townaura note portal enchantmenttable flame lava footstep cloud reddust " +
	"snowballpoof snowshovel slime heart")

func TestParticlesExist(t *testing.T) {
	bad := newReport(t)
	each(t, func(rel *release, n int32) {
		for _, name := range mcdata.ParticleNames() {
			r := body(t, n, &p.Particles{Name: name, Count: 1, Item: p.Stack(mcdata.ItemID("stone"), 1),
				Block: mcdata.State("stone")})
			if r == nil {
				continue
			}
			if n < 47 { // by name, some with the item or block in it
				got := r.String(64)
				kind, _, _ := strings.Cut(got, "_")
				if !slices.Contains(oldParticles, got) && !slices.Contains([]string{"iconcrack", "blockcrack", "blockdust"}, kind) {
					bad.add(n, "particle %s: %q does not exist", name, got)
				}
				continue
			}
			var wire int32
			if n >= 777 { // first since 26.3
				wire = r.VarInt()
			} else if n >= 766 { // after the position, offset, speed and count
				r.Bool()
				if n >= 769 {
					r.Bool()
				}
				r.Bytes(3*8 + 4*4 + 4)
				wire = r.VarInt()
			} else if n >= 759 {
				wire = r.VarInt()
			} else {
				wire = r.I32()
			}
			if n < 393 {
				if !slices.Contains(rel.ParticleIDs, wire) {
					bad.add(n, "particle %s: number %d does not exist", name, wire)
				}
				continue
			}
			if !slices.Contains(slices.Collect(maps.Values(rel.Particles)), wire) {
				bad.add(n, "particle %s: number %d does not exist", name, wire)
				continue
			}
			want := name
			if n >= 757 && (name == "barrier" || name == "light") {
				want = "block_marker"
			}
			if id, ok := rel.Particles[want]; ok && mcdata.Show(mcdata.ParticleContent, n, name) == name && id != wire {
				bad.add(n, "particle %s sent as %d, is %d", name, wire, id)
			}
		}
	})
}

// removed reports the sounds a release took away: playing one is harmless.
func removed(n int32, name string) bool {
	switch name {
	case "entity.parrot.imitate.enderman", "entity.parrot.imitate.panda", "entity.parrot.imitate.polar_bear",
		"entity.parrot.imitate.wolf", "entity.parrot.imitate.zombie_pigman":
		return n >= 573
	case "music.overworld.jungle_and_forest":
		return n >= 763
	case "entity.generic.wind_burst":
		return n >= 766
	case "block.trial_spawner.ambient_charged", "block.trial_spawner.charge_activate":
		return n >= 767
	case "entity.wolf.howl":
		return n >= 770
	case "entity.leash_knot.break", "entity.leash_knot.place", "entity.puffer_fish.ambient":
		return n >= 771
	}
	return false
}

func TestSoundsExist(t *testing.T) {
	bad := newReport(t)
	each(t, func(rel *release, n int32) {
		for _, name := range mcdata.SoundNames() {
			// The stand-ins of 1.20 and later are their links' own matter.
			if o := mcdata.Origin(mcdata.SoundContent, name); o > 762 && o > n {
				continue
			}
			r := body(t, n, &p.Sound{Name: name, Volume: 1, Pitch: 1})
			if r == nil {
				continue
			}
			if n >= 761 {
				r.VarInt() // inline
			}
			wire := strings.TrimPrefix(r.String(256), "minecraft:")
			if !slices.Contains(rel.Sounds, wire) && !removed(n, name) {
				bad.add(n, "sound %s sent as %s, unknown", name, wire)
			}
		}
	})
}
