package containers

import (
	"slices"
	"strings"
	"sync"

	"github.com/ogudf/guilan/items"
	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

// Stations are work blocks newer than 1.9, shown to every client as a chest
// (9x3, 9x6 for the loom). Their inputs belong to the open window and go back to the player when
// it closes; the result is only computed, and the inputs are spent when it is
// taken.
const (
	stationSlots = 27
	loomSlots    = 54
	maxSlots     = loomSlots
	slotFirst    = 10 // first input
	slotSecond   = 12 // second input of the two input stations
	slotInfo     = 14
	slotResult   = 16
	slotStone    = 4  // stonecutter input
	slotOptions  = 9  // first of the 9 stonecutter choices
	slotCut      = 22 // stonecutter result

	// loom
	slotBanner  = 0
	slotDye     = 2
	slotPattern = 4 // banner pattern item, never spent
	slotLoomTip = 6
	slotWoven   = 8
	slotWeaves  = 9 // first of the pattern choices
)

var stations = map[string]string{
	"smithing_table":    "Mesa de ferraria",
	"grindstone":        "Rebolo",
	"stonecutter":       "Cortador de pedra",
	"loom":              "Tear",
	"cartography_table": "Mesa de cartografia",
}

type station struct {
	name   string
	items  [maxSlots]protocol.ItemStack // only input slots are ever filled
	choice string                       // stonecutter product, trim or banner pattern
}

func (s *station) size() int {
	if s.name == "loom" {
		return loomSlots
	}
	return stationSlots
}

func (s *station) inputs() []int {
	switch s.name {
	case "stonecutter":
		return []int{slotStone}
	case "loom":
		return []int{slotBanner, slotDye, slotPattern}
	}
	return []int{slotFirst, slotSecond}
}

func (s *station) input(i int) bool { return slices.Contains(s.inputs(), i) }

func (s *station) resultSlot() int {
	switch s.name {
	case "stonecutter":
		return slotCut
	case "loom":
		return slotWoven
	}
	return slotResult
}

// takes reports whether input slot i may receive the item.
func (s *station) takes(i int, it protocol.ItemStack) bool {
	if !s.input(i) {
		return false
	}
	name := mcdata.ItemName(it.ID)
	switch s.name {
	case "smithing_table":
		if i == slotSecond {
			return trimMaterials[name] != ""
		}
		return netherite(name) != 0 || trimmable(name)
	case "loom":
		switch i {
		case slotBanner:
			return isBanner(name)
		case slotDye:
			return dyeColor(name) >= 0
		}
		return bannerItems[name] != ""
	case "cartography_table":
		if i == slotSecond {
			return name == "paper" || name == "map" || name == "glass_pane"
		}
		return name == "filled_map"
	case "grindstone":
		return items.MaxDurability(name) > 0 || len(it.Enchants) > 0
	}
	return len(cuts()[name]) > 0
}

// view lists the window's slots; only the inputs are real, anything else
// points at an empty stack of its own.
func (s *station) view() []*protocol.ItemStack {
	slots := make([]*protocol.ItemStack, s.size())
	for i := range slots {
		if s.input(i) {
			slots[i] = &s.items[i]
		} else {
			slots[i] = &protocol.ItemStack{}
		}
	}
	return slots
}

// result is what the inputs make and how much of each is spent; empty if
// nothing.
func (s *station) result() (out protocol.ItemStack, cost [maxSlots]int8) {
	a, b := s.items[slotFirst], s.items[slotSecond]
	switch s.name {
	case "smithing_table":
		if a.Empty() || b.Empty() {
			return
		}
		material := mcdata.ItemName(b.ID)
		if id := netherite(mcdata.ItemName(a.ID)); id != 0 && material == "netherite_ingot" {
			out, out.ID, out.Count = a, id, 1
		} else if out = trimmed(a, material, s.choice); out.Empty() {
			return
		}
		cost[slotFirst], cost[slotSecond] = 1, 1
	case "loom":
		return s.weave()
	case "cartography_table":
		if out = chart(a, b); !out.Empty() {
			cost[slotFirst], cost[slotSecond] = 1, 1
		}
	case "grindstone":
		out = grind(a, b)
		if !out.Empty() {
			cost[slotFirst], cost[slotSecond] = a.Count, b.Count
		}
	case "stonecutter":
		in := s.items[slotStone]
		for _, c := range cuts()[mcdata.ItemName(in.ID)] {
			if !in.Empty() && c == s.choice {
				cost[slotStone] = 1
				return protocol.Stack(mcdata.ItemID(c), yield(mcdata.ItemName(in.ID), c)), cost
			}
		}
	}
	return
}

// netherite is the upgrade of a diamond item, 0 if it has none.
func netherite(name string) int32 {
	kind, ok := strings.CutPrefix(name, "diamond_")
	if !ok {
		return 0
	}
	return itemNamed()["netherite_"+kind]
}

var itemNamed = sync.OnceValue(func() map[string]int32 {
	m := map[string]int32{}
	for id := int32(1); id < mcdata.ExtBase*2; id++ {
		if n := mcdata.ItemName(id); n != "" {
			m[n] = id
		}
	}
	return m
})

func curse(id string) bool { return strings.HasSuffix(id, "_curse") }

// curses keeps what the grindstone cannot remove.
func curses(its ...protocol.ItemStack) (out []protocol.Enchant) {
	for _, it := range its {
		for _, e := range it.Enchants {
			if curse(e.ID) && !slices.ContainsFunc(out, func(o protocol.Enchant) bool { return o.ID == e.ID }) {
				out = append(out, e)
			}
		}
	}
	return
}

// grind disenchants one item, or repairs two of the same kind into one.
func grind(a, b protocol.ItemStack) protocol.ItemStack {
	if a.Empty() {
		a, b = b, a
	}
	if a.Empty() || a.Count != 1 {
		return protocol.ItemStack{}
	}
	out := a
	out.Enchants, out.Glint = curses(a, b), false
	if b.Empty() {
		if len(out.Enchants) == len(a.Enchants) {
			return protocol.ItemStack{}
		}
		if mcdata.ItemName(a.ID) == "enchanted_book" && len(out.Enchants) == 0 {
			out.ID = mcdata.ItemID("book")
		}
		return out
	}
	full := int32(items.MaxDurability(mcdata.ItemName(a.ID)))
	if a.ID != b.ID || b.Count != 1 || full == 0 {
		return protocol.ItemStack{}
	}
	left := (full - a.Damage) + (full - b.Damage) + full/20
	out.Damage = max(0, full-left)
	return out
}

// cuts is what the stonecutter offers for each block, at most 9 choices.
var cuts = sync.OnceValue(func() map[string][]string {
	m := map[string][]string{}
	add := func(from string, to ...string) {
		for _, n := range to {
			if itemNamed()[from] != 0 && itemNamed()[n] != 0 && len(m[from]) < 9 && !slices.Contains(m[from], n) {
				m[from] = append(m[from], n)
			}
		}
	}
	// family adds the slab, stairs and wall of a block.
	family := func(from, of string) {
		stem := of
		if strings.HasSuffix(of, "bricks") || strings.HasSuffix(of, "tiles") {
			stem = strings.TrimSuffix(of, "s")
		}
		stem = strings.TrimSuffix(stem, "_block")
		add(from, stem+"_slab", stem+"_stairs", stem+"_wall")
	}
	for _, n := range strings.Fields("stone cobblestone mossy_cobblestone stone_bricks mossy_stone_bricks granite " +
		"polished_granite diorite polished_diorite andesite polished_andesite sandstone smooth_sandstone " +
		"red_sandstone smooth_red_sandstone bricks nether_bricks red_nether_bricks quartz_block smooth_quartz " +
		"purpur_block prismarine prismarine_bricks dark_prismarine end_stone_bricks blackstone polished_blackstone " +
		"polished_blackstone_bricks cobbled_deepslate polished_deepslate deepslate_bricks deepslate_tiles") {
		family(n, n)
	}
	add("quartz_block", "quartz_stairs", "quartz_slab", "chiseled_quartz_block", "quartz_pillar", "quartz_bricks")
	add("smooth_quartz", "smooth_quartz_slab", "smooth_quartz_stairs")
	add("sandstone", "cut_sandstone", "chiseled_sandstone", "cut_sandstone_slab")
	add("red_sandstone", "cut_red_sandstone", "chiseled_red_sandstone", "cut_red_sandstone_slab")
	add("stone_bricks", "chiseled_stone_bricks")
	add("nether_bricks", "chiseled_nether_bricks")
	add("purpur_block", "purpur_pillar")
	add("end_stone", "end_stone_bricks")
	family("end_stone", "end_stone_bricks")
	for _, p := range [][2]string{{"stone", "stone_bricks"}, {"granite", "polished_granite"},
		{"diorite", "polished_diorite"}, {"andesite", "polished_andesite"}, {"blackstone", "polished_blackstone"},
		{"cobbled_deepslate", "polished_deepslate"}} {
		add(p[0], p[1])
		family(p[0], p[1])
	}
	add("stone", "chiseled_stone_bricks")
	for _, wax := range []string{"", "waxed_"} {
		for _, age := range []string{"", "exposed_", "weathered_", "oxidized_"} {
			pre := wax + age
			block, cut := pre+"copper", pre+"cut_copper"
			if age == "" {
				block = wax + "copper_block"
			}
			add(block, cut, cut+"_stairs", cut+"_slab", pre+"chiseled_copper", pre+"copper_grate")
			add(cut, cut+"_stairs", cut+"_slab", pre+"chiseled_copper")
		}
	}
	return m
})

// yield is how many of "to" the stonecutter makes from one "from": slabs come
// in pairs and a whole copper block is worth four cut blocks.
func yield(from, to string) int {
	n := 1
	if strings.HasSuffix(to, "_slab") {
		n = 2
	}
	if strings.Contains(from, "copper") && !strings.Contains(from, "cut_copper") {
		n *= 4
	}
	return n
}

// options are the choices offered for what is in the station.
func (s *station) options() []string {
	switch s.name {
	case "stonecutter":
		if !s.items[slotStone].Empty() {
			return cuts()[mcdata.ItemName(s.items[slotStone].ID)]
		}
	case "smithing_table":
		a, b := s.items[slotFirst], s.items[slotSecond]
		if !a.Empty() && !b.Empty() && trimmable(mcdata.ItemName(a.ID)) && trimMaterials[mcdata.ItemName(b.ID)] != "" {
			return trimPatterns
		}
	case "loom":
		return s.weaves()
	}
	return nil
}

// optionSlot is where choice i is shown: the stonecutter and the trims use
// whole rows, the loom everything below its inputs.
func (s *station) optionSlot(i int) int {
	switch s.name {
	case "loom":
		return slotWeaves + i
	case "smithing_table":
		if i < 9 {
			return i
		}
		return 18 + i - 9
	}
	return slotOptions + i
}

// render is what the window shows.
func (s *station) render() []protocol.ItemStack {
	named := func(item, name string, lore ...string) protocol.ItemStack {
		it := protocol.Stack(mcdata.ItemID(item), 1)
		n := protocol.T(name)
		n.NoItalic = true
		it.Name = &n
		for _, l := range lore {
			t := protocol.C("gray", l)
			t.NoItalic = true
			it.Lore = append(it.Lore, t)
		}
		return it
	}
	out := make([]protocol.ItemStack, s.size())
	pane := named("gray_stained_glass_pane", " ")
	for i := range out {
		if s.input(i) {
			out[i] = s.items[i]
		} else {
			out[i] = pane
		}
	}
	res, _ := s.result()
	out[s.resultSlot()] = res
	switch s.name {
	case "smithing_table":
		lore := []string{"Diamante + lingote de netherita: melhora", "Armadura + minério ou gema: enfeite",
			"(escolha o desenho nas linhas de cima e de baixo)"}
		if !res.Empty() {
			lore = append(lore, "Vai virar: "+items.Title(mcdata.ItemName(res.ID)))
		}
		for i, c := range s.options() {
			name := "Enfeite " + c
			if c == s.choice {
				name = "> " + name
			}
			out[s.optionSlot(i)] = named("paper", name, "Clique para escolher")
		}
		out[slotInfo] = named("paper", "Ferraria", lore...)
	case "grindstone":
		lore := []string{"Um item encantado: tira os encantamentos", "Dois iguais: conserta juntando os dois",
			"Maldições ficam. Devolve um pouco de experiência."}
		if !s.items[slotFirst].Empty() && !s.items[slotSecond].Empty() && !res.Empty() {
			lore = append(lore, "Os encantamentos e o nome do segundo se perdem.")
		}
		out[slotInfo] = named("paper", "Rebolo", lore...)
	case "stonecutter":
		for i, c := range s.options() {
			name := items.Title(c)
			if c == s.choice {
				name = "> " + name
			}
			out[slotOptions+i] = named(c, name, "Clique para escolher")
		}
		out[0] = named("paper", "Cortador de pedra", "Ponha o bloco em cima, escolha o corte", "e pegue o resultado embaixo")
	case "cartography_table":
		out[slotInfo] = named("paper", "Mesa de cartografia", "Mapa + papel: aumenta a escala",
			"Mapa + mapa vazio: copia", "Mapa + painel de vidro: trava")
	case "loom":
		for i, c := range s.weaves() {
			it := named(mcdata.ItemName(s.items[slotBanner].ID), "Desenho "+c, "Clique para escolher")
			if c == s.choice {
				it.Name.Text = "> " + it.Name.Text
			}
			it.Extra = withPattern(nil, c, s.previewColor())
			out[s.optionSlot(i)] = it
		}
		out[slotLoomTip] = named("paper", "Tear", "Estandarte, corante e, se quiser,", "um item de desenho. Escolha abaixo.")
	}
	return out
}

// fits reports whether all of it has room in the slots.
func fits(it protocol.ItemStack, slots []*protocol.ItemStack) bool {
	room := 0
	for _, s := range slots {
		switch {
		case s.Empty():
			room += mcdata.MaxStack(it.ID)
		case same(*s, it):
			room += max(0, mcdata.MaxStack(it.ID)-int(s.Count))
		}
	}
	return room >= int(it.Count)
}

func (s *station) spend(cost [maxSlots]int8) {
	for i, n := range cost {
		if s.items[i].Count -= n; s.items[i].Count <= 0 {
			s.items[i] = protocol.ItemStack{}
		}
	}
}

// press handles a click on a station slot that is not an input: a choice or
// the result. mine is the player's inventory, throw puts a stack in the world
// and reward, if set, hands out the experience of a grindstone.
func (s *station) press(sc *screen, c *protocol.ClickWindow, mine []protocol.ItemStack, throw func(*protocol.ItemStack), reward ...func(int)) {
	i := int(c.Slot)
	if c.Mode == modeClick || c.Mode == modeShift {
		for j, o := range s.options() {
			if s.optionSlot(j) == i {
				s.choice = o
				return
			}
		}
	}
	// take spends the inputs of one result.
	take := func(cost [maxSlots]int8) {
		xp := 0
		if s.name == "grindstone" && len(reward) > 0 {
			xp = grindXP(s.items[slotFirst], s.items[slotSecond])
		}
		s.spend(cost)
		if xp > 0 {
			reward[0](xp)
		}
	}
	res, cost := s.result()
	if i != s.resultSlot() || res.Empty() {
		return
	}
	switch c.Mode {
	case modeClick:
		if c.Button != 0 && c.Button != 1 {
			return
		}
		if sc.cursor.Empty() {
			sc.cursor = res
		} else if same(sc.cursor, res) && int(sc.cursor.Count)+int(res.Count) <= mcdata.MaxStack(res.ID) {
			sc.cursor.Count += res.Count
		} else {
			return
		}
		take(cost)
	case modeShift: // as many as the inputs and the inventory allow
		var to []*protocol.ItemStack
		for j := server.SlotHotbar; j < server.SlotHotbar+9; j++ {
			to = append(to, &mine[j])
		}
		for j := server.SlotMain; j < server.SlotHotbar; j++ {
			to = append(to, &mine[j])
		}
		first := res.ID
		for !res.Empty() && res.ID == first && fits(res, to) {
			take(cost)
			insert(&res, to, int(res.Count))
			res, cost = s.result()
		}
	case modeNumber:
		slot := server.SlotHotbar + int(c.Button)
		if c.Button == 40 {
			slot = server.SlotOffhand
		} else if c.Button < 0 || c.Button > 8 {
			return
		}
		if mine[slot].Empty() {
			mine[slot] = res
			take(cost)
		}
	case modeDrop:
		if sc.cursor.Empty() && throw != nil {
			take(cost)
			throw(&res)
		}
	}
}
