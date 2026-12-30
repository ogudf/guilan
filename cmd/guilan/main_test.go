package main

import (
	"testing"
	"time"

	"github.com/ogudf/guilan"
	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/testbot"
)

// The game of the command: a player joins the flat world with the kit.
func TestSetup(t *testing.T) {
	h, err := guilan.Start(guilan.Config{Addr: "127.0.0.1:0", Setup: setup, Containers: true, Drops: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { h.Stop(protocol.T("fim"), time.Second) })
	b, err := testbot.Dial(h.Addr(), testbot.Options{Name: "Ana"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	if err := b.Spawned(); err != nil {
		t.Fatal(err)
	}
	for limit := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		var got protocol.ItemStack
		var mode protocol.GameMode
		done := make(chan bool, 1)
		if p := h.Server.Player("Ana"); p != nil {
			p.Do(func() {
				got, mode = p.Inventory().Get(server.SlotMain), p.GameMode()
				done <- true
			})
			<-done
		}
		if got.ID == mcdata.ItemID("iron_pickaxe") && mode == protocol.Creative {
			break
		}
		if time.Now().After(limit) {
			t.Fatal("no kit", got, mode)
		}
	}
}
