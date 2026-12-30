package server

import (
	"context"
	"testing"

	"github.com/ogudf/guilan/protocol"
)

func TestPlayerData(t *testing.T) {
	_, w := stopped(t, Options{IsOp: func(n string) bool { return n == "Ana" }})
	p, l := add(w, "Ana")
	p.SetValue("k", 1)
	p.SetInfo("zona", "a")
	if p.Value("k") != 1 || p.Value("x") != nil || p.info["zona"] != "a" || !p.Op() || p.IP() != "10.0.0.1" {
		t.Fatal("data")
	}
	p.Message(protocol.T("a"))
	p.ActionBar(protocol.T("b"))
	p.Title(protocol.T("t"), protocol.T("s"), 1, 2, 3)
	p.PlaySound("x", protocol.Vec3{}, 1, 1)
	p.Kick(protocol.T("tchau"))
	if len(l.got) < 4 || len(l.kicked) != 1 {
		t.Fatal(len(l.got), l.kicked)
	}
	p.gone.Store(true)
	l.got = nil
	p.Message(protocol.T("a"))
	p.Kick(protocol.T("x"))
	if l.got != nil || len(l.kicked) != 1 {
		t.Fatal("sent after leaving")
	}
}

func TestPlayerInbox(t *testing.T) {
	s, w := stopped(t, Options{})
	p, _ := add(w, "Ana")
	s.Hooks.Inbound = append(s.Hooks.Inbound, func(_ *Player, pk protocol.Packet) bool { return pk != nil })
	if p.Filter(nil) || !p.Filter(&protocol.ArmSwing{}) {
		t.Fatal("inbound hooks")
	}
	n := 0
	for p.Packet(&protocol.ArmSwing{}) {
		n++
	}
	if n != inboxSize {
		t.Fatal(n)
	}
}

func TestPlayerDoAndAsync(t *testing.T) {
	s, w := stopped(t, Options{})
	p, _ := add(w, "Ana")
	ran := 0
	p.Do(func() { ran++ })
	drain(w.actor)
	done := make(chan struct{})
	p.Async(func(context.Context) func() {
		defer close(done)
		return func() { ran++ }
	})
	<-done
	for s.queued.Load() > 0 {
	}
	drain(w.actor)
	p.entered = false
	p.Do(func() { ran++ }) // held until the first world
	p.enter(w, w.Blocks.Spawn, false)
	drain(w.actor)
	if ran != 3 {
		t.Fatal(ran)
	}
}
