package server

import (
	"encoding/json"
	"hash/maphash"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

// AdvancementProgress is one criterion a player has done. It is all there is
// to save: it works as a GORM model (db.AutoMigrate, db.Save) and as a row of
// any other store. Save what Hooks.Criterion gives and hand the rows back with
// Player.LoadAdvancements.
type AdvancementProgress struct {
	Player      string    `gorm:"primaryKey;type:uuid" json:"player"`
	Advancement string    `gorm:"primaryKey" json:"advancement"` // "minecraft:story/root"
	Criterion   string    `gorm:"primaryKey" json:"criterion"`
	DoneAt      time.Time `gorm:"not null" json:"done_at"`
}

const (
	firstAdvancements  = 335 // 1.12
	inventoryCheckTime = 10  // ticks
)

type advancementState struct {
	done  map[string]map[string]time.Time
	shown bool // the client has the screen filled
	seed  maphash.Seed
	inv   uint64 // of the inventory last checked
}

// visible are the advancements that can be earned, by ID and in order.
var visible = sync.OnceValue(func() (v struct {
	list []mcdata.Advancement
	byID map[string]mcdata.Advancement
}) {
	v.byID = map[string]mcdata.Advancement{}
	for _, a := range mcdata.Advancements() {
		if a.Display != nil {
			v.list = append(v.list, a)
			v.byID[a.ID] = a
		}
	}
	return v
})

func (p *Player) advancing() bool {
	w := p.Entity.world
	return w != nil && !p.s.opt.NoAdvancements && !w.NoAdvancements
}

// HasAdvancement reports whether the player has done the advancement. On the
// goroutine of the player's world, as the other advancement methods.
func (p *Player) HasAdvancement(id string) bool {
	a, ok := visible().byID[id]
	return ok && p.completed(a)
}

func (p *Player) completed(a mcdata.Advancement) bool {
	done := p.adv.done[a.ID]
	for _, group := range a.Requirements {
		if !slices.ContainsFunc(group, func(k string) bool { _, ok := done[k]; return ok }) {
			return false
		}
	}
	return true
}

// Grant marks a criterion of an advancement as done, as a game does for what
// the server cannot see. It reports whether that was news.
func (p *Player) Grant(advancement, criterion string) bool {
	a, ok := visible().byID[advancement]
	if _, known := a.Criteria[criterion]; !ok || !known || !p.advancing() {
		return false
	}
	if _, done := p.adv.done[a.ID][criterion]; done {
		return false
	}
	had := p.completed(a)
	p.setCriterion(a.ID, criterion, time.Now())
	row := AdvancementProgress{Player: p.uuid.String(), Advancement: a.ID, Criterion: criterion,
		DoneAt: p.adv.done[a.ID][criterion]}
	for _, h := range p.s.Hooks.Criterion {
		h(p, row)
	}
	just := !had && p.completed(a)
	if p.adv.shown {
		pk := &protocol.Advancements{Progress: []protocol.CriteriaProgress{p.criteria(a)}}
		if a.Display.Hidden && just { // hidden ones are only sent once done
			for _, n := range advancementTree(p.Protocol()) {
				if n.ID == a.ID {
					pk.Added = []protocol.Advancement{n}
				}
			}
		}
		p.Send(pk)
	}
	if just {
		p.earned(a)
	}
	return true
}

// GrantAdvancement does every criterion of the advancement still missing.
func (p *Player) GrantAdvancement(id string) {
	for _, group := range visible().byID[id].Requirements {
		if len(group) > 0 && !p.HasAdvancement(id) {
			p.Grant(id, group[0])
		}
	}
}

func (p *Player) setCriterion(advancement, criterion string, at time.Time) {
	if p.adv.done == nil {
		p.adv.done = map[string]map[string]time.Time{}
	}
	if p.adv.done[advancement] == nil {
		p.adv.done[advancement] = map[string]time.Time{}
	}
	p.adv.done[advancement][criterion] = at
}

// LoadAdvancements adds saved progress, announcing nothing. Call it in
// Hooks.Join, before the player is in a world, or later on its world's
// goroutine; what was done in between may then be announced again.
func (p *Player) LoadAdvancements(rows []AdvancementProgress) {
	for _, r := range rows {
		p.setCriterion(r.Advancement, r.Criterion, r.DoneAt)
	}
	if p.adv.shown {
		p.sendAdvancements()
	}
}

// Advancements is the progress of the player, as rows to save.
func (p *Player) Advancements() []AdvancementProgress {
	var out []AdvancementProgress
	for _, a := range slices.Sorted(maps.Keys(p.adv.done)) {
		for _, k := range slices.Sorted(maps.Keys(p.adv.done[a])) {
			out = append(out, AdvancementProgress{Player: p.uuid.String(), Advancement: a, Criterion: k, DoneAt: p.adv.done[a][k]})
		}
	}
	return out
}

var frames = map[string]int32{"task": 0, "challenge": 1, "goal": 2}

// earned rewards and announces an advancement, with the keys of the client's
// own language.
func (p *Player) earned(a mcdata.Advancement) {
	if a.Experience > 0 {
		p.AddExperience(a.Experience)
	}
	for _, h := range p.s.Hooks.Advancement {
		h(p, a.ID)
	}
	d := a.Display
	if !d.Chat {
		return
	}
	color := "green"
	if d.Frame == "challenge" {
		color = "dark_purple"
	}
	title := protocol.Text{Translate: d.Title}
	name := protocol.Text{Color: color, Extra: []protocol.Text{protocol.T("["), title, protocol.T("]")}}.
		WithHover(protocol.Text{Color: color, Translate: d.Title,
			Extra: []protocol.Text{protocol.T("\n"), {Translate: d.Description}}})
	msg := &protocol.Chat{Message: protocol.Text{Translate: "chat.type.advancement." + d.Frame,
		With: []protocol.Text{protocol.T(p.name), name}}}
	for _, o := range p.s.Players() {
		if o.Protocol() >= firstAdvancements { // older clients lack the keys
			o.Send(msg)
		}
	}
}

func (p *Player) criteria(a mcdata.Advancement) protocol.CriteriaProgress {
	out := protocol.CriteriaProgress{ID: a.ID}
	for _, k := range slices.Sorted(maps.Keys(p.adv.done[a.ID])) {
		out.Criteria = append(out.Criteria, protocol.CriterionDone{Name: k, At: p.adv.done[a.ID][k].UnixMilli()})
	}
	return out
}

// syncAdvancements fills or empties the screen on arriving in a world.
func (p *Player) syncAdvancements() {
	switch {
	case p.virtual || p.Protocol() < firstAdvancements:
	case p.advancing():
		if !p.adv.shown {
			p.sendAdvancements()
		}
	case p.adv.shown:
		p.adv.shown = false
		p.Send(&protocol.Advancements{Reset: true})
	}
}

func (p *Player) sendAdvancements() {
	pk := &protocol.Advancements{Reset: true}
	for _, n := range advancementTree(p.Protocol()) {
		a := visible().byID[n.ID]
		if n.Display.Hidden && !p.completed(a) {
			continue
		}
		pk.Added = append(pk.Added, n)
		if len(p.adv.done[a.ID]) > 0 {
			pk.Progress = append(pk.Progress, p.criteria(a))
		}
	}
	p.adv.shown = true
	p.Send(pk)
}

var trees sync.Map // protocol → []protocol.Advancement

// advancementTree lays out the tabs of a client: a column per depth and, in
// each tab, a row per leaf with parents between their children.
func advancementTree(version int32) []protocol.Advancement {
	if t, ok := trees.Load(version); ok {
		return t.([]protocol.Advancement)
	}
	list := mcdata.AdvancementsFor(version)
	children := map[string][]int{}
	for i, a := range list {
		children[a.Parent] = append(children[a.Parent], i)
	}
	out := make([]protocol.Advancement, len(list))
	var rows float32
	var place func(i, depth int) float32
	place = func(i, depth int) float32 {
		a := list[i]
		d := a.Display
		var y float32
		if kids := children[a.ID]; len(kids) == 0 {
			y, rows = rows, rows+1
		} else {
			first := place(kids[0], depth+1)
			last := first
			for _, k := range kids[1:] {
				last = place(k, depth+1)
			}
			y = (first + last) / 2
		}
		out[i] = protocol.Advancement{ID: a.ID, Parent: a.Parent, Requirements: a.Requirements,
			Display: protocol.AdvancementDisplay{Title: protocol.Text{Translate: d.Title},
				Description: protocol.Text{Translate: d.Description}, Icon: protocol.Stack(mcdata.ItemID(d.Icon), 1),
				Frame: frames[d.Frame], Background: d.Background, Toast: d.Toast, Hidden: d.Hidden,
				X: float32(depth), Y: y}}
		return y
	}
	for _, root := range children[""] {
		rows = 0
		place(root, 0)
	}
	t, _ := trees.LoadOrStore(version, out)
	return t.([]protocol.Advancement)
}

// ---- what the server sees ----

// Consumed checks the advancements of eating or drinking the item; the game
// calls it, as it is who finishes the meal.
func (p *Player) Consumed(it protocol.ItemStack) {
	p.trigger("consume_item", func(c conditions) bool {
		return c.only("item") && (c["item"] == nil || matchItem(c["item"], it))
	})
}

func (p *Player) placedBlock(state uint16) {
	name := mcdata.BlockName(state)
	p.trigger("placed_block", func(c conditions) bool {
		return c.only("location") && matchPlaced(c["location"], name)
	})
}

func (p *Player) killed(e *Entity) {
	kind := "player"
	if e.player == nil {
		kind = mcdata.EntityName(e.Type)
	}
	p.trigger("player_killed_entity", func(c conditions) bool {
		return c.only("entity") && (c["entity"] == nil || matchEntity(c["entity"], kind))
	})
}

func (p *Player) killedBy() {
	p.trigger("entity_killed_player", func(c conditions) bool { return c.only() })
}

func (p *Player) checkInventory() {
	if p.ticks%inventoryCheckTime != 0 || !p.advancing() {
		return
	}
	if p.adv.seed == (maphash.Seed{}) {
		p.adv.seed = maphash.MakeSeed()
	}
	var h maphash.Hash
	h.SetSeed(p.adv.seed)
	for _, it := range p.inv.slots {
		if !it.Empty() {
			maphash.WriteComparable(&h, it.ID)
		}
	}
	if sum := h.Sum64(); sum != p.adv.inv {
		p.adv.inv = sum
		p.trigger("inventory_changed", func(c conditions) bool {
			var wanted []json.RawMessage
			if !c.only("items") || json.Unmarshal(c["items"], &wanted) != nil || len(wanted) == 0 {
				return false
			}
			for _, w := range wanted {
				if !slices.ContainsFunc(p.inv.slots[:], func(it protocol.ItemStack) bool { return matchItem(w, it) }) {
					return false
				}
			}
			return true
		})
	}
}

// conditions of a criterion. What is not understood is never met: an
// advancement is rather left to Grant than given by mistake.
type conditions map[string]json.RawMessage

func (c conditions) only(keys ...string) bool {
	for k := range c {
		if !slices.Contains(keys, k) {
			return false
		}
	}
	return true
}

func (p *Player) trigger(name string, met func(conditions) bool) {
	if !p.advancing() {
		return
	}
	for _, a := range visible().list {
		for _, k := range slices.Sorted(maps.Keys(a.Criteria)) {
			cr := a.Criteria[k]
			if strings.TrimPrefix(cr.Trigger, "minecraft:") != name {
				continue
			}
			if _, done := p.adv.done[a.ID][k]; done {
				continue
			}
			var c conditions
			if len(cr.Conditions) > 0 && json.Unmarshal(cr.Conditions, &c) != nil {
				continue
			}
			if met(c) {
				p.Grant(a.ID, k)
			}
		}
	}
}

// names reads "name", "#tag" or a list of names.
func names(b json.RawMessage) []string {
	var one string
	if json.Unmarshal(b, &one) == nil {
		return []string{one}
	}
	var list []string
	_ = json.Unmarshal(b, &list)
	return list
}

func matchItem(b json.RawMessage, it protocol.ItemStack) bool {
	var c conditions
	if it.Empty() || json.Unmarshal(b, &c) != nil || !c.only("items") || c["items"] == nil {
		return false
	}
	name := mcdata.ItemName(it.ID)
	for _, n := range names(c["items"]) {
		if tag, ok := strings.CutPrefix(n, "#"); ok {
			if slices.Contains(mcdata.ItemTag(tag), name) {
				return true
			}
		} else if strings.TrimPrefix(n, "minecraft:") == name {
			return true
		}
	}
	return false
}

func matchPlaced(b json.RawMessage, block string) bool {
	var list []json.RawMessage
	if json.Unmarshal(b, &list) == nil { // all of them
		return len(list) > 0 && !slices.ContainsFunc(list, func(m json.RawMessage) bool { return !matchPlaced(m, block) })
	}
	var c conditions
	if json.Unmarshal(b, &c) != nil {
		return false
	}
	var kind string
	_ = json.Unmarshal(c["type"], &kind)
	switch strings.TrimPrefix(kind, "minecraft:") {
	case "any_of":
		var terms []json.RawMessage
		_ = json.Unmarshal(c["terms"], &terms)
		return slices.ContainsFunc(terms, func(m json.RawMessage) bool { return matchPlaced(m, block) })
	case "match_block", "block_state_property":
		key := "blocks"
		if c[key] == nil {
			key = "block"
		}
		return c.only("type", key) && slices.ContainsFunc(names(c[key]), func(n string) bool {
			return strings.TrimPrefix(n, "minecraft:") == block
		})
	}
	return false
}

func matchEntity(b json.RawMessage, kind string) bool {
	var list []json.RawMessage
	if json.Unmarshal(b, &list) == nil {
		return len(list) == 1 && matchEntity(list[0], kind)
	}
	var c, pred conditions
	if json.Unmarshal(b, &c) != nil || !c.only("type", "entity", "predicate") || json.Unmarshal(c["predicate"], &pred) != nil {
		return false
	}
	key := "minecraft:entity_type"
	if pred[key] == nil {
		key = "type"
	}
	return pred.only(key) && slices.ContainsFunc(names(pred[key]), func(n string) bool {
		return strings.TrimPrefix(n, "minecraft:") == kind
	})
}
