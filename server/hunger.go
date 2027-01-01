package server

import (
	"math"
	"math/rand/v2"
	"strconv"

	"github.com/ogudf/guilan/items"
	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

const (
	maxFood         = 20
	spawnSaturation = 5
	maxExhaustion   = 40
	exhaustionStep  = 4 // exhaustion that costs one saturation or food point
)

// Starvation is how far an empty hunger bar drains health, as vanilla's
// difficulties do.
type Starvation uint8

// Starvations.
const (
	StarveNormal Starvation = iota // down to half a heart
	StarveEasy                     // down to five hearts
	StarveHard                     // to death
	StarveNever
)

// ExhaustReason is what tired a player.
type ExhaustReason uint8

// Exhaustion reasons.
const (
	ExhaustSprint ExhaustReason = iota
	ExhaustSwim
	ExhaustJump
	ExhaustMine
	ExhaustAttack
	ExhaustHurt
	ExhaustRegen
	ExhaustEffect // the hunger effect
	ExhaustOther  // AddExhaustion
)

// ExhaustEvent is exhaustion about to be added; cancel it or change Amount.
type ExhaustEvent struct {
	Cancel
	Player *Player
	Amount float32
	Reason ExhaustReason
}

// FoodCause is why the hunger bar is changing.
type FoodCause uint8

// Food causes.
const (
	FoodExhausted FoodCause = iota
	FoodEaten
	FoodSaturationEffect
)

// FoodChangeEvent is a change of food or saturation by the rules (not by
// SetFood or SetSaturation). Food and Saturation are the new values; change
// them or cancel to keep the current ones.
type FoodChangeEvent struct {
	Cancel
	Player     *Player
	Food       int32
	Saturation float32
	Cause      FoodCause
}

// EatEvent is a meal about to finish: food, milk or a bite of cake. Cancel it
// to keep the item; Food may be changed.
type EatEvent struct {
	Cancel
	Player *Player
	Item   protocol.ItemStack // empty for cake
	Hand   protocol.Hand
	Food   items.FoodStats
	Cake   *protocol.BlockPos // nil unless a cake was bitten
}

// RegenEvent is natural regeneration about to heal; cancel it or change Amount.
type RegenEvent struct {
	Cancel
	Player *Player
	Amount float32
}

// StarveEvent is starvation about to hurt; cancel it or change Damage.
type StarveEvent struct {
	Cancel
	Player *Player
	Damage float32
}

// meal is what the player is eating.
type meal struct {
	id    int32 // item, 0 none
	slot  int
	ticks int
	hand  protocol.Hand
}

type hungerState struct {
	saturation, exhaustion float32
	foodTimer              int
	absorption             float32
	meal                   meal
	// stash is what the player had on entering a world without hunger.
	stash *struct {
		food                   int32
		saturation, exhaustion float32
	}
}

// HungerEnabled reports whether the hunger rules apply in the player's world.
func (p *Player) HungerEnabled() bool {
	w := p.Entity.world
	return w != nil && !w.Manual && (p.s.opt.Hunger || w.Hunger)
}

// exhausts reports whether the player's actions cost food now.
func (p *Player) exhausts() bool {
	m := p.GameMode()
	return p.HungerEnabled() && !p.restricted && p.health > 0 && m != protocol.Creative && m != protocol.Spectator
}

// Food is the hunger bar, 0 to 20.
func (p *Player) Food() int32 { return p.food }

// Saturation is the hidden reserve spent before food, at most Food.
func (p *Player) Saturation() float32 { return p.hunger.saturation }

// Exhaustion builds up to 4 and then costs a point.
func (p *Player) Exhaustion() float32 { return p.hunger.exhaustion }

// SetSaturation changes the saturation, without events.
func (p *Player) SetSaturation(s float32) {
	p.hunger.saturation = max(0, min(float32(p.food), s))
	p.sendHealth()
}

// Absorption is the extra health of golden apples, in half hearts.
func (p *Player) Absorption() float32 { return p.hunger.absorption }

func (p *Player) setAbsorption(a float32) {
	if a = max(0, a); a != p.hunger.absorption {
		p.hunger.absorption = a
		p.UpdateMeta(func(m *protocol.Metadata) { m.Absorption = a })
	}
}

func (p *Player) sendHealth() {
	p.Send(&protocol.UpdateHealth{Health: p.health, Food: p.food, Saturation: p.hunger.saturation})
}

// AddExhaustion tires the player, if hunger applies to them now.
func (p *Player) AddExhaustion(amount float32) { p.exhaust(amount, ExhaustOther) }

func (p *Player) exhaust(amount float32, reason ExhaustReason) {
	if !(amount > 0) || !p.exhausts() {
		return
	}
	ev := &ExhaustEvent{Player: p, Amount: amount, Reason: reason}
	ask(&p.s.Hooks.Exhaust, ev)
	if !ev.Cancelled && ev.Amount > 0 {
		p.hunger.exhaustion = min(maxExhaustion, p.hunger.exhaustion+ev.Amount)
	}
}

// changeFood applies a change by the rules, through the hooks.
func (p *Player) changeFood(food int32, saturation float32, cause FoodCause) {
	food = max(0, min(maxFood, food))
	saturation = max(0, min(float32(food), saturation))
	if food == p.food && saturation == p.hunger.saturation {
		return
	}
	ev := &FoodChangeEvent{Player: p, Food: food, Saturation: saturation, Cause: cause}
	ask(&p.s.Hooks.FoodChange, ev)
	if ev.Cancelled {
		return
	}
	food = max(0, min(maxFood, ev.Food))
	saturation = max(0, min(float32(food), ev.Saturation))
	// The client shows food, and shakes the bar without saturation.
	shown := food != p.food || (saturation == 0) != (p.hunger.saturation == 0)
	p.food, p.hunger.saturation = food, saturation
	if shown {
		p.sendHealth()
	}
}

func (p *Player) resetHunger() {
	p.food, p.hunger.saturation, p.hunger.exhaustion, p.hunger.foodTimer = maxFood, spawnSaturation, 0, 0
}

// switchHunger runs on arriving in a world: one without hunger shows a full bar
// and gives the old one back on leaving.
func (p *Player) switchHunger() {
	h := &p.hunger
	switch on := p.HungerEnabled(); {
	case !on && h.stash == nil:
		h.stash = &struct {
			food                   int32
			saturation, exhaustion float32
		}{p.food, h.saturation, h.exhaustion}
		p.resetHunger()
	case on && h.stash != nil:
		p.food, h.saturation, h.exhaustion = h.stash.food, h.stash.saturation, h.stash.exhaustion
		h.stash, h.foodTimer = nil, 0
	}
}

// moveExhaustion costs the walk from the last position to the next one.
func (p *Player) moveExhaustion(to protocol.Vec3, onGround bool) {
	if !p.exhausts() || p.Flying() {
		return
	}
	d := to.Sub(p.loc.Vec3)
	switch mcdata.BlockName(p.Entity.world.Block(to.Block())) {
	case "water":
		p.exhaust(float32(0.01*min(10, d.Len())), ExhaustSwim)
		return
	case "ladder", "vine", "scaffolding":
		return
	}
	jumped := p.onGround && !onGround && d.Y > 0
	if p.sprinting {
		p.exhaust(float32(0.1*min(10, math.Hypot(d.X, d.Z))), ExhaustSprint)
	}
	if jumped {
		cost := float32(0.05)
		if p.sprinting {
			cost = 0.2
		}
		p.exhaust(cost, ExhaustJump)
	}
}

// tickHunger runs the meal, the exhaustion, regeneration and starvation.
func (p *Player) tickHunger() {
	if !p.HungerEnabled() {
		return
	}
	if p.using && p.hunger.meal.id != 0 && p.useTicks >= p.hunger.meal.ticks {
		p.finishMeal()
	}
	if p.restricted || p.health <= 0 || p.GameMode() == protocol.Spectator {
		return
	}
	h, rules := &p.hunger, &p.Entity.world.Rules
	if h.exhaustion > exhaustionStep {
		h.exhaustion -= exhaustionStep
		if h.saturation > 0 {
			p.changeFood(p.food, h.saturation-1, FoodExhausted)
		} else {
			p.changeFood(p.food-1, 0, FoodExhausted)
		}
	}
	hurt := p.health < p.maxHealth() && !rules.NoNaturalRegen
	switch {
	case hurt && h.saturation > 0 && p.food >= maxFood:
		if h.foodTimer++; h.foodTimer >= 10 {
			h.foodTimer = 0
			spend := min(h.saturation, 6)
			p.regen(spend/6, spend)
		}
	case hurt && p.food >= 18:
		if h.foodTimer++; h.foodTimer >= 4*TickRate {
			h.foodTimer = 0
			p.regen(1, 6)
		}
	case p.food <= 0:
		if h.foodTimer++; h.foodTimer >= 4*TickRate {
			h.foodTimer = 0
			p.starve(rules.Starvation)
		}
	default:
		h.foodTimer = 0
	}
}

func (p *Player) regen(amount, cost float32) {
	if p.GameMode() == protocol.Creative {
		return
	}
	ev := &RegenEvent{Player: p, Amount: amount}
	ask(&p.s.Hooks.Regen, ev)
	if ev.Cancelled || !(ev.Amount > 0) {
		return
	}
	p.SetHealth(p.health + ev.Amount)
	p.exhaust(cost, ExhaustRegen)
}

func (p *Player) starve(s Starvation) {
	floor := float32(1)
	switch s {
	case StarveEasy:
		floor = 10
	case StarveHard:
		floor = 0
	case StarveNever:
		return
	}
	if p.health <= floor || p.GameMode() == protocol.Creative {
		return
	}
	ev := &StarveEvent{Player: p, Damage: 1}
	ask(&p.s.Hooks.Starve, ev)
	if !ev.Cancelled {
		p.Damage(ev.Damage, nil)
	}
}

// ---- eating ----

// startMeal handles a right click with something to eat or drink: ok is false
// if the item is not food, eating if the player begins.
func (p *Player) startMeal(hand protocol.Hand, it protocol.ItemStack) (eating, ok bool) {
	name := mcdata.ItemName(it.ID)
	f, food := items.FoodOf(name)
	if !p.HungerEnabled() || !food && name != "milk_bucket" {
		return false, false
	}
	if food && !f.Always && p.food >= maxFood && p.GameMode() != protocol.Creative || p.CooldownLeft("eat."+name) > 0 {
		return false, true
	}
	ticks := f.Ticks
	if !food {
		ticks = 32
	}
	_, slot := p.inv.Hand(hand)
	p.hunger.meal = meal{id: it.ID, slot: slot, ticks: ticks, hand: hand}
	return true, true
}

// finishMeal consumes what the player held the button on.
func (p *Player) finishMeal() {
	m := p.hunger.meal
	p.stopUsing()
	it, slot := p.inv.Hand(m.hand)
	if it.Empty() || it.ID != m.id || slot != m.slot {
		return
	}
	name := mcdata.ItemName(it.ID)
	f, _ := items.FoodOf(name)
	f.Effects = items.ConsumeEffects(it)
	if name == "milk_bucket" {
		f.Remainder = "bucket"
	}
	ev := &EatEvent{Player: p, Item: it, Hand: m.hand, Food: f}
	if !p.eat(ev) {
		p.sendSlot(slot)
		return
	}
	p.Send(&protocol.EntityStatus{EntityID: p.eid(), Status: protocol.StatusUseFinished})
	if p.GameMode() == protocol.Creative {
		p.sendSlot(slot)
	} else {
		it.Count--
		p.inv.Set(slot, it)
		if f := ev.Food; f.Remainder != "" {
			p.giveRemainder(slot, f.Remainder)
		}
	}
	switch name {
	case "milk_bucket":
		p.ClearEffects()
	case "honey_bottle":
		p.RemoveEffect("poison")
	case "chorus_fruit":
		p.Cooldown("eat."+name, TickRate)
		p.ItemCooldown(name, TickRate)
		p.chorusTeleport()
	}
	p.Entity.world.Sound("entity.player.burp", p.loc.Vec3, 0.5, 0.9+0.1*rand.Float32())
	p.Consumed(it)
}

// eat runs the hooks and gives the food and effects; false if refused.
func (p *Player) eat(ev *EatEvent) bool {
	ask(&p.s.Hooks.Eat, ev)
	if ev.Cancelled {
		return false
	}
	f := ev.Food
	if f.Nutrition != 0 || f.Saturation != 0 {
		p.changeFood(p.food+int32(f.Nutrition), p.hunger.saturation+float32(f.Saturation), FoodEaten)
	}
	if f.Chance == 0 || rand.Float64() < f.Chance {
		for _, e := range f.Effects {
			p.AddEffect(e.Name, int8(max(0, e.Level-1)), int32(e.Ticks), true)
		}
	}
	return true
}

// giveRemainder puts the bowl or bottle in the emptied slot, or elsewhere. With
// no room at all it is lost.
func (p *Player) giveRemainder(slot int, name string) {
	id := mcdata.ItemID(name)
	if p.inv.slots[slot].Empty() {
		p.inv.Set(slot, protocol.ItemStack{ID: id, Count: 1})
		return
	}
	free := -1
	// The hotbar first, as vanilla.
	for n := range InventorySize - SlotMain - 1 {
		i := SlotHotbar + n
		if i >= SlotOffhand {
			i = SlotMain + i - SlotOffhand
		}
		switch it := p.inv.slots[i]; {
		case it.Empty():
			if free < 0 {
				free = i
			}
		case it.ID == id && it.Damage == 0 && int(it.Count) < mcdata.MaxStack(id):
			it.Count++
			p.inv.Set(i, it)
			return
		}
	}
	if free >= 0 {
		p.inv.Set(free, protocol.ItemStack{ID: id, Count: 1})
	}
}

// chorusTeleport moves the player to a random safe spot within 8 blocks.
func (p *Player) chorusTeleport() {
	w := p.Entity.world
	solid := func(b protocol.BlockPos) bool { return len(mcdata.Collision(w.Block(b))) > 0 }
	for range 16 {
		to := p.loc
		to.X += 16*rand.Float64() - 8
		to.Z += 16*rand.Float64() - 8
		to.Y = math.Floor(to.Y) + float64(rand.IntN(16)-8)
		b := to.Block()
		for n := 0; n < 16 && !solid(b.Add(0, -1, 0)); n++ {
			b = b.Add(0, -1, 0)
		}
		to.Y = float64(b.Y)
		if b.Y > 0 && solid(b.Add(0, -1, 0)) && !solid(b) && !solid(b.Add(0, 1, 0)) {
			p.Teleport(nil, to)
			w.Sound("item.chorus_fruit.teleport", to.Vec3, 1, 1)
			return
		}
	}
}

// biteCake eats a slice of the cake at pos; false if the click is not a bite.
func (p *Player) biteCake(pos protocol.BlockPos, hand protocol.Hand) bool {
	w := p.Entity.world
	state := w.Block(pos)
	if mcdata.BlockName(state) != "cake" || !p.HungerEnabled() || p.protected() ||
		p.food >= maxFood && p.GameMode() != protocol.Creative {
		return false
	}
	ev := &EatEvent{Player: p, Hand: hand, Food: items.FoodStats{Nutrition: 2, Saturation: .4}, Cake: &pos}
	if p.eat(ev) {
		if bites, _ := strconv.Atoi(mcdata.Property(state, "bites")); bites >= 6 {
			w.SetBlock(pos, 0)
		} else {
			w.SetBlock(pos, mcdata.With(state, "bites", strconv.Itoa(bites+1)))
		}
	}
	p.Send(&protocol.BlockChange{Pos: pos, State: w.Block(pos)})
	return true
}
