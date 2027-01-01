package server

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

func TestHunger(t *testing.T) {
	s, w := stopped(t, Options{})
	w.Hunger = true
	eaten, starved := 0, 0
	s.Hooks.Eat.Add(Pass(func(e *EatEvent) { eaten++ }))
	s.Hooks.Starve.Add(Pass(func(*StarveEvent) { starved++ }))
	p, _ := add(w, "Ana")
	run := func(n int) {
		for range n {
			p.tick()
		}
	}
	stack := func(name string, n int8) protocol.ItemStack {
		return protocol.ItemStack{ID: mcdata.ItemID(name), Count: n}
	}
	p.SetGameMode(protocol.Survival)
	p.AddExhaustion(4.5)
	run(1)
	if p.Saturation() != 4 || p.Food() != 20 {
		t.Fatal("saturation goes first", p.Food(), p.Saturation())
	}
	p.SetFood(10)
	p.SetSaturation(0)

	slot := SlotHotbar + p.inv.held
	p.inv.Set(slot, stack("mushroom_stew", 1))
	p.handleUse(protocol.MainHand)
	run(31)
	if p.Food() != 10 {
		t.Fatal("ate too soon")
	}
	run(1)
	if p.Food() != 16 || p.Saturation() != 7.2 || p.inv.Get(slot).ID != stack("bowl", 1).ID || p.Using() || eaten != 1 {
		t.Fatal("meal", p.Food(), p.Saturation(), p.inv.Get(slot), eaten)
	}

	// A full bar only takes food that is always edible.
	p.SetFood(20)
	p.inv.Set(slot, stack("bread", 2))
	p.handleUse(protocol.MainHand)
	if p.Using() {
		t.Fatal("ate while full")
	}
	p.inv.Set(slot, stack("golden_apple", 1))
	p.handleUse(protocol.MainHand)
	run(32)
	if p.Absorption() != 4 || !p.inv.Get(slot).Empty() {
		t.Fatal("golden apple", p.Absorption(), p.inv.Get(slot))
	}
	p.Damage(3, nil)
	if p.Health() != 20 || p.Absorption() != 1 {
		t.Fatal("absorption", p.Health(), p.Absorption())
	}
	p.ClearEffects()

	p.SetHealth(10)
	p.SetSaturation(6)
	run(10)
	if p.Health() != 11 {
		t.Fatal("regeneration", p.Health())
	}

	p.SetFood(0)
	run(4 * TickRate * 15)
	if p.Health() != 1 || starved != 10 {
		t.Fatal("starvation", p.Health(), starved)
	}
	p.SetHealth(0)
	p.SetHealth(20)
	if p.Food() != 20 || p.Saturation() != spawnSaturation {
		t.Fatal("respawn", p.Food())
	}

	p.SetFood(3)
	w.Hunger = false
	p.switchHunger()
	p.AddExhaustion(30)
	p.inv.Set(slot, stack("cooked_beef", 1))
	p.handleUse(protocol.MainHand)
	run(40)
	if p.Food() != 20 || p.inv.Get(slot).Empty() {
		t.Fatal("hunger off", p.Food())
	}
	w.Hunger = true
	p.switchHunger()
	if p.Food() != 3 {
		t.Fatal("bar not given back", p.Food())
	}
}

func TestHungerEventsCakeAndMovement(t *testing.T) {
	s, w := stopped(t, Options{Hunger: true})
	p, _ := add(w, "Ana")
	p.SetGameMode(protocol.Survival)

	p.sprinting, p.onGround = true, true
	p.moveExhaustion(p.loc.Add(protocol.Vec3{X: 1, Y: 0.4}), false)
	if e := p.Exhaustion(); e < 0.29 || e > 0.31 {
		t.Fatal("sprint jump", e)
	}

	cake := p.loc.Block().Add(1, 0, 0)
	w.SetBlock(cake, mcdata.State("cake"))
	if p.biteCake(cake, protocol.MainHand) {
		t.Fatal("bitten while full")
	}
	p.SetFood(5)
	if !p.biteCake(cake, protocol.MainHand) || p.Food() != 7 || mcdata.Property(w.Block(cake), "bites") != "1" {
		t.Fatal("cake", p.Food())
	}

	s.Hooks.Eat.Add(Pass(func(e *EatEvent) { e.SetCancelled() }))
	s.Hooks.FoodChange.Add(Pass(func(e *FoodChangeEvent) { e.SetCancelled() }))
	s.Hooks.Exhaust.Add(Pass(func(e *ExhaustEvent) { e.SetCancelled() }))
	p.biteCake(cake, protocol.MainHand)
	if p.Food() != 7 || mcdata.Property(w.Block(cake), "bites") != "1" {
		t.Fatal("refused meal", p.Food())
	}
	before := p.Exhaustion()
	p.AddExhaustion(10)
	p.hunger.exhaustion = 5
	p.tickHunger()
	if before > 0.31 || p.Food() != 7 || p.Saturation() == 0 && p.Food() != 7 {
		t.Fatal("refused change", p.Food(), before)
	}
}
