package server

import (
	"testing"

	"github.com/ogudf/guilan/protocol"
)

func TestCooldowns(t *testing.T) {
	_, w := stopped(t, Options{})
	p, l := add(w, "Ana")
	if !p.Cooldown("k", 10) || p.Cooldown("k", 10) || p.CooldownLeft("k") != 10 {
		t.Fatal("arm")
	}
	p.ticks += 10
	if p.CooldownLeft("k") != 0 || !p.Cooldown("k", 10) {
		t.Fatal("expiry")
	}
	p.ResetCooldown("k")
	if p.CooldownLeft("k") != 0 {
		t.Fatal("reset")
	}
	p.Notice("n", 5, protocol.T("a"))
	p.Notice("n", 5, protocol.T("a"))
	p.ItemCooldown("ender_pearl", 20)
	if len(sent[*protocol.Chat](l)) != 1 || sent[*protocol.SetCooldown](l)[0].Ticks != 20 {
		t.Fatal(l.got)
	}
}

func TestPlayerAfter(t *testing.T) {
	s, w := stopped(t, Options{})
	p, _ := add(w, "Ana")
	ran := 0
	p.After(1, func() { ran++ })
	p.After(1, func() { ran += 100 })()
	w.timers.tick(w.actor, nil)
	p.After(1, func() { ran += 10 })
	other, _ := s.NewWorld("b", w.Blocks)
	p.Teleport(other, w.Blocks.Spawn)
	w.flushMoves()
	w.timers.tick(w.actor, nil)
	if ran != 1 {
		t.Fatal("ran after leaving the world:", ran)
	}
}
