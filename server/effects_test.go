package server

import (
	"testing"

	"github.com/ogudf/guilan/protocol"
)

func TestEffects(t *testing.T) {
	s, w := stopped(t, Options{})
	w.Rules.NoNaturalRegen = true
	refuse := ""
	acted := map[string]int{}
	s.Hooks.Effect.Add(Pass(func(e *EffectEvent) {
		if e.Name == "nausea" {
			e.Cancelled = true
		}
	}))
	s.Hooks.EffectAction.Add(Pass(func(e *EffectActionEvent) {
		acted[e.Name]++
		e.Cancelled = e.Name == refuse
	}))
	p, _ := add(w, "Ana")
	p.SetGameMode(protocol.Survival)
	run := func(n int) {
		for range n {
			p.tick()
		}
	}

	if p.AddEffect("nausea", 0, 100, false) {
		t.Fatal("refused effect given")
	}

	p.AddEffect("health_boost", 1, 0, false)
	p.SetHealth(100)
	if p.Health() != 28 || p.MaxHealth() != 28 {
		t.Fatal("health boost", p.Health())
	}
	p.RemoveEffect("health_boost")
	if p.Health() != 20 {
		t.Fatal("boost gone", p.Health())
	}

	p.AddEffect("instant_damage", 0, 0, false)
	p.AddEffect("instant_health", 0, 0, false)
	if p.Health() != 18 {
		t.Fatal("instant", p.Health())
	}
	if _, ok := p.Effect("instant_health"); ok {
		t.Fatal("instant effect kept")
	}

	p.AddEffect("wither", 0, 80, false)
	run(80)
	if p.Health() != 16 || acted["wither"] != 2 {
		t.Fatal("wither", p.Health(), acted["wither"])
	}
	refuse = "poison"
	p.AddEffect("poison", 0, 50, false)
	run(50)
	if p.Health() != 16 || acted["poison"] != 2 {
		t.Fatal("refused poison", p.Health(), acted["poison"])
	}

	p.AddEffect("glowing", 0, 0, false)
	p.AddEffect("absorption", 0, 0, false)
	if p.meta.Flags&protocol.FlagGlowing == 0 || p.Absorption() != 4 {
		t.Fatal("glowing or absorption")
	}
	p.SetHealth(0)
	if p.meta.Flags&protocol.FlagGlowing != 0 || p.Absorption() != 0 || len(p.effects) != 0 {
		t.Fatal("death keeps effects", p.effects)
	}
}
