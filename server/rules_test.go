package server

import "testing"

func TestVoidAndRegen(t *testing.T) {
	_, w := stopped(t, Options{})
	p, _ := add(w, "Ana")
	if p.checkVoid() || p.protected() {
		t.Fatal("at spawn")
	}
	p.loc.Y = -65
	if !p.checkVoid() || p.loc != w.Blocks.Spawn {
		t.Fatal("not brought back")
	}
	calls := 0
	w.Rules = Rules{Void: 10, Protected: true, Regen: 2, OnVoid: func(*Player) { calls++ }}
	p.loc.Y = 9
	if p.checkVoid() || calls != 1 || !p.protected() {
		t.Fatal("a handler that does not move the player", calls)
	}
	p.health = 10
	for p.ticks = 1; p.ticks <= 4; p.ticks++ {
		p.tickRules()
	}
	if p.health != 12 {
		t.Fatal(p.health)
	}
}
