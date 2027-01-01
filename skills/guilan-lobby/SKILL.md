---
name: guilan-lobby
description: Montar o lobby (spawn, hub) de um servidor Guilan, com proteção, itens de menu, NPCs, portais, zona sem dano e esconder jogadores. Use ao criar a área inicial onde os jogadores chegam e escolhem o que jogar.
---

# Lobby

```go
type chaveSozinho struct{}

func setup(s *server.Server) error {
	lobby, err := s.NewWorld("lobby", world.NewFlat(32, 64))
	if err != nil {
		return err
	}
	arena, err := s.NewWorld("arena", world.NewFlat(32, 64))
	if err != nil {
		return err
	}
	lobby.Rules.Protected = true
	lobby.Rules.FullBright = true
	lobby.TrackRange = 48 // alivia um lobby cheio
	// Cair no vazio já devolve ao spawn.

	tablist.Attach(s, tablist.Options{})
	hub := menu.Attach(s)
	irPara := func(p *server.Player) { p.Teleport(arena, arena.Blocks.Spawn) }

	s.Hooks.EnterWorld.Add(server.Pass2(func(p *server.Player, w *server.World) {
		if w != lobby {
			p.Inventory().Clear() // itens do lobby não vão para o jogo
			return
		}
		p.SetGameMode(protocol.Adventure)
		p.SetHealth(p.MaxHealth())
		p.ClearEffects()
		inv := p.Inventory()
		inv.Clear()
		inv.Set(server.SlotHotbar+4, items.New(data.ItemCompass).Name(protocol.C("gold", "Jogos")).Tag("jogos").Stack())
		inv.Set(server.SlotHotbar+8, items.New(data.ItemEnderEye).Name(protocol.C("gray", "Ver jogadores")).Tag("ver").Stack())
		inv.SetHeld(4)
	}))

	s.Hooks.Use.Add(server.Pass(func(e *server.UseEvent) {
		if e.Hand != protocol.MainHand || e.Repeat {
			return
		}
		switch e.Item.Tag {
		case "jogos":
			e.Cancelled = true
			hub.Open(e.Player, seletor(e.Player, irPara))
		case "ver":
			e.Cancelled = true
			if !e.Player.Cooldown("ver", server.TickRate) {
				return
			}
			sozinho := e.Player.Value(chaveSozinho{}) != true
			e.Player.SetValue(chaveSozinho{}, sozinho)
			e.Player.ActionBar(protocol.T(map[bool]string{true: "Jogadores escondidos", false: "Jogadores visíveis"}[sozinho]))
		}
	}))
	// false esconde a entidade deste observador.
	s.Hooks.CanSee.Add(func(quem *server.Player, e *server.Entity) bool {
		return e.Player() == nil || quem.Value(chaveSozinho{}) != true || e.World() != lobby
	})

	// Portal e NPC.
	regions.Attach(s).Add(lobby, regions.Region{
		Box:   world.AABB{Min: protocol.Vec3{X: -2, Y: 64, Z: 20}, Max: protocol.Vec3{X: 2, Y: 70, Z: 22}},
		Enter: irPara,
	})
	npc := server.NewMannequin(protocol.At(0.5, 65, 8.5), "Arena", nil)
	npc.Invulnerable = true
	npc.OnClick = func(e *server.InteractEvent) { irPara(e.Player) }
	lobby.Spawn(npc)

	s.Commands.Register(server.Command{Name: "lobby", Aliases: []string{"hub"}, PlayerOnly: true, Run: func(c *server.CommandContext) {
		c.Player.Teleport(lobby, lobby.Blocks.Spawn)
	}})
	return nil
}

func seletor(p *server.Player, ir func(*server.Player)) menu.Menu {
	return menu.Menu{Title: protocol.T("Jogos"), Rows: 3, Build: func() map[int]menu.Button {
		return map[int]menu.Button{13: {
			Item:    items.New(data.ItemDiamondSword).Name(protocol.C("red", "Arena")).Stack(),
			OnClick: func(c menu.Click) { c.Menus.Close(c.Viewer); ir(p) },
		}}
	}}
}
```

## Lista de conferência

- Não há dano se `combat` não está ligado. Se está, use `Active` para excluir o lobby.
- Jogadores não movem itens de menu para fora do inventário, mas podem trocá-los de slot. Para travar, devolva `false` em `Hooks.Click` naquele mundo.
- Largar com Q já vem bloqueado.
- Trocar de mundo leva o inventário: limpe nos dois sentidos, como acima.
- Com contas, prepare o jogador só fora da sala de login (`guilan-contas`).

## Extras

Ranking e hologramas: `guilan-hologramas-rankings`. Plataforma de salto: `guilan-regioes`. Lobby construído por admins: `guilan-construcao`. Lobby e jogos como servidores separados: `guilan-varios-servidores`.
