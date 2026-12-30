package server

import (
	"testing"

	"github.com/ogudf/guilan/protocol"
)

func TestTeleport(t *testing.T) {
	s, w := stopped(t, Options{})
	p, l := add(w, "Ana")
	var told protocol.Location
	s.Hooks.Teleport = append(s.Hooks.Teleport, func(_ *Player, at protocol.Location) { told = at })
	to := protocol.At(200, 65, 0)
	p.Teleport(nil, to)
	if p.loc != to || told != to || len(sent[*protocol.PlayerPosition](l)) != 1 || len(sent[*protocol.UnloadChunk](l)) == 0 {
		t.Fatal("same world", p.loc)
	}
	other, _ := s.NewWorld("b", w.Blocks)
	l.got = nil
	p.Teleport(other, to)
	if p.World() != w {
		t.Fatal("moved in the middle of a handler")
	}
	w.flushMoves()
	drain(other.actor)
	if p.World() != other || p.Entity.world != other || len(sent[*protocol.Respawn](l)) != 1 {
		t.Fatal("other world")
	}
}

func TestPlayerState(t *testing.T) {
	_, w := stopped(t, Options{})
	p, l := add(w, "Ana")
	p.SetHealth(50)
	p.SetFood(3)
	if p.Health() != 20 {
		t.Fatal("health over the maximum", p.Health())
	}
	p.SetFlight(true, true)
	if !p.CanFly() || !p.Flying() {
		t.Fatal("flight")
	}
	p.SetFlight(false, false)
	p.SetGameMode(protocol.Spectator)
	if p.GameMode() != protocol.Spectator || !p.CanFly() || !p.Flying() {
		t.Fatal("spectators fly")
	}
	p.AddEffect("speed", 1, 100, false)
	if a, ok := p.Effect("speed"); !ok || a != 1 {
		t.Fatal(a, ok)
	}
	p.RemoveEffect("speed")
	p.AddEffect("haste", 0, 100, true)
	p.ClearEffects()
	if _, ok := p.Effect("haste"); ok || len(p.effects) != 0 {
		t.Fatal("effects kept")
	}
	p.SetRestricted(true, "login")
	if !p.Restricted() {
		t.Fatal("restricted")
	}
	p.SetSkin([]protocol.Property{{Name: "textures", Value: "v"}})
	if p.Properties()[0].Value != "v" || len(l.got) == 0 {
		t.Fatal("skin")
	}
	if p.Sneaking() || p.Sprinting() || p.HasMoved() || p.SentSettings() {
		t.Fatal("state from nowhere")
	}
}
