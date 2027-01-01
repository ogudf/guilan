---
name: guilan-bots
description: Jogadores virtuais (bots) controlados pelo servidor Guilan, que andam, atacam e contam como online. Use para adversários de treino, completar partidas vazias ou simular carga dentro do próprio processo.
---

# Bots

`s.AddVirtualPlayer` cria um jogador sem conexão. Passa pelos mesmos hooks, aparece no tab, tem inventário e morre como os outros. Você o controla com `p.Input`, enviando os pacotes que um cliente mandaria.

```go
func setup(s *server.Server) error {
	w, err := s.NewWorld("treino", world.NewFlat(32, 64))
	if err != nil {
		return err
	}
	tablist.Attach(s, tablist.Options{})
	s.Hooks.PreJoin.Add(server.Pass(func(e *server.JoinEvent) { e.GameMode = protocol.Survival }))
	combat.Attach(s, combat.Options{Died: func(v *server.Entity, _ *server.Player, _ map[protocol.UUID]float64) {
		if p := v.Player(); p != nil {
			p.SetHealth(p.MaxHealth())
			p.Teleport(nil, w.Blocks.Spawn)
		}
	}})
	s.Commands.Register(server.Command{Name: "bot", OpOnly: true, Run: func(c *server.CommandContext) {
		bot, err := s.AddVirtualPlayer("Treino", nil, w, protocol.At(8.5, 65, 8.5), protocol.Survival)
		if err != nil { // nick em uso, servidor cheio...
			c.Reply(protocol.C("red", err.Error()))
			return
		}
		bot.Do(func() { cerebro(bot) })
	}})
	s.Commands.Register(server.Command{Name: "tirarbot", OpOnly: true, Run: func(*server.CommandContext) {
		if p := s.Player("Treino"); p != nil && p.Virtual() {
			p.Kick(protocol.T("Fim do treino."))
		}
	}})
	return nil
}

// Persegue e bate. Roda na goroutine do mundo do bot.
func cerebro(bot *server.Player) {
	bot.Inventory().Set(server.SlotHotbar, protocol.Stack(mcdata.ItemID(data.ItemStoneSword), 1))
	var passo func()
	passo = func() {
		bot.After(1, passo) // para sozinho se ele sair do mundo
		aqui := bot.Location()
		alvo := bot.World().Nearest(aqui.Vec3, 16, func(e *server.Entity) bool {
			p := e.Player()
			return p != nil && p != bot && p.GameMode() == protocol.Survival
		})
		if alvo == nil {
			return
		}
		rumo := alvo.Eye().Sub(bot.Eye())
		plano := math.Hypot(rumo.X, rumo.Z)
		passada := &protocol.PlayerMove{Pos: aqui.Vec3, OnGround: true, HasPos: true, HasRot: true,
			Yaw:   float32(math.Atan2(-rumo.X, rumo.Z) * 180 / math.Pi),
			Pitch: float32(-math.Atan2(rumo.Y, plano) * 180 / math.Pi)}
		if plano > 2.5 {
			passada.Pos.X += rumo.X / plano * 0.2
			passada.Pos.Z += rumo.Z / plano * 0.2
		}
		bot.Input(passada) // vale como o movimento de um cliente
		if plano > 2.5 {
			return
		}
		if bot.Cooldown("golpe", 15) {
			bot.Input(&protocol.ArmSwing{Hand: protocol.MainHand})
			bot.Input(&protocol.UseEntity{Target: alvo.EntityID(), Action: protocol.UseAttack})
		}
	}
	passo()
}
```

## Cuidados

- Bot entra em `s.Players()` e no contador: filtre com `p.Virtual()` em rankings, vagas, banco e prêmios.
- `p.Protocol()` é 0 para bots. `Hooks.Join` roda para eles, mas `PreJoin` não.
- `SetPosition` não move jogadores. Use `Input(&protocol.PlayerMove{...})` para andar e `Teleport` para reposicionar.
- Empurrões e gravidade não são simulados: quem move o bot é o seu código. Para cair, calcule o chão com `w.Blocks.Raycast`.
- Troque "Treino" por um nick que ninguém use e reserve-o em `server.Options.ReservedNames`.
- Se só precisa de uma figura parada, `NewMannequin` é bem mais leve.
- Para testar o servidor pela rede, como um cliente de fora: `testbot` (`guilan-testes`).
