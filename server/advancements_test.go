package server_test

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/testbot"
)

func TestAdvancements(t *testing.T) {
	f := start(t)
	f.do(func() { f.w.Advancements = true })
	var saved []server.AdvancementProgress
	var earned []string
	f.h.Server.Hooks.Criterion.Add(server.Pass2(func(_ *server.Player, r server.AdvancementProgress) {
		saved = append(saved, r)
	}))
	f.h.Server.Hooks.Advancement.Add(server.Pass2(func(_ *server.Player, id string) {
		earned = append(earned, id)
	}))
	bot, err := testbot.Dial(f.h.Addr(), testbot.Options{Name: "ana"})
	if err != nil {
		t.Fatal(err)
	}
	defer bot.Close()
	if err := bot.Spawned(); err != nil {
		t.Fatal(err)
	}
	var p *server.Player
	f.eventually("join", func() bool {
		if players := f.w.Players(); len(players) == 1 {
			p = players[0]
		}
		return p != nil
	})

	f.do(func() { p.Inventory().Set(server.SlotHotbar, protocol.Stack(mcdata.ItemID("crafting_table"), 1)) })
	f.eventually("story/root", func() bool { return p.HasAdvancement("minecraft:story/root") })
	f.do(func() {
		if p.Grant("minecraft:story/root", "crafting_table") || p.Grant("minecraft:story/root", "nada") {
			t.Error("granted twice or an unknown criterion")
		}
		if len(earned) != 1 || len(saved) != 1 || len(p.Advancements()) != 1 || saved[0].Player != p.UUID().String() {
			t.Error(earned, saved)
		}
		p.Consumed(protocol.Stack(mcdata.ItemID("bread"), 1))
		if !p.HasAdvancement("minecraft:husbandry/root") {
			t.Error("eating")
		}
		p.LoadAdvancements([]server.AdvancementProgress{{Advancement: "minecraft:story/mine_stone", Criterion: "get_stone"}})
		if !p.HasAdvancement("minecraft:story/mine_stone") || len(earned) != 2 {
			t.Error("loading", earned)
		}
		f.w.Advancements = false
		p.GrantAdvancement("minecraft:story/smelt_iron")
		if p.HasAdvancement("minecraft:story/smelt_iron") {
			t.Error("earned while off")
		}
	})
}
