# 7. Efeitos e fome

## Efeitos

O servidor **executa** os efeitos de poção: veneno tira vida, regeneração cura, e força, fraqueza e resistência contam no [`combat`](4-combate-pronto.md). Não aplique o mesmo por conta própria.

```go
func setupEfeitos(s *server.Server) error {
	if _, err := s.NewWorld("efeitos", world.NewFlat(32, 64)); err != nil {
		return err
	}
	// Ninguém é envenenado em criativo.
	s.Hooks.Effect.Add(func(e *server.EffectEvent) bool {
		return e.Name != data.EffectPoison || e.Player.GameMode() != protocol.Creative
	})
	// Regeneração cura pela metade.
	s.Hooks.EffectAction.Add(server.Pass(func(e *server.EffectActionEvent) {
		if e.Name == data.EffectRegeneration {
			e.Amount /= 2
		}
	}))
	s.Commands.Register(server.Command{Name: "turbo", PlayerOnly: true, Run: func(c *server.CommandContext) {
		// Nível = amplificador + 1: 1 aqui é Velocidade II. Duração em ticks.
		c.Player.AddEffect(data.EffectSpeed, 1, 30*server.TickRate, true)
	}})
	s.Commands.Register(server.Command{Name: "limparefeitos", PlayerOnly: true, Run: func(c *server.CommandContext) {
		c.Player.ClearEffects()
	}})
	return nil
}

func temForca(p *server.Player) bool {
	_, ok := p.Effect(data.EffectStrength) // amplificador e se está ativo
	return ok
}
```

- O segundo argumento de `AddEffect` é o nível menos um, e o terceiro, a duração em ticks (0 = até ser retirado). Ela devolve `false` se um hook recusou.
- `instant_health` e `instant_damage` agem na hora e não ficam ativos.
- Morrer limpa tudo; trocar de mundo, não. Use `p.ClearEffects()` ao entrar numa partida.
- Numa área com efeito contínuo, dê 3 segundos a cada 2, em vez de uma duração enorme.
- O anticheat já conhece velocidade, lentidão, salto, queda lenta e levitação dados assim.

## Fome

Desligada por padrão: a barra aparece cheia e comer não faz nada. Ligue em tudo com `server.Options{Hunger: true}` ou num mundo:

```go
func setupFome(s *server.Server) error {
	w, err := s.NewWorld("sobrevivencia", world.NewFlat(32, 64))
	if err != nil {
		return err
	}
	w.Hunger = true
	w.Rules.Starvation = server.StarveHard // morre de fome; o padrão para em meio coração
	s.Hooks.PreJoin.Add(server.Pass(func(e *server.JoinEvent) { e.GameMode = protocol.Survival }))

	// Comida própria, reconhecida pela etiqueta.
	s.Hooks.Eat.Add(server.Pass(func(e *server.EatEvent) {
		if e.Item.Tag == "pao-magico" {
			e.Food.Nutrition = 20
			e.Player.AddEffect(data.EffectRegeneration, 1, 10*server.TickRate, true)
		}
	}))
	// Gasta metade da energia.
	s.Hooks.Exhaust.Add(server.Pass(func(e *server.ExhaustEvent) { e.Amount /= 2 }))

	s.Commands.Register(server.Command{Name: "pao", PlayerOnly: true, Run: func(c *server.CommandContext) {
		c.Player.SetFood(6)
		c.Player.Inventory().Add(items.New(data.ItemBread).Name(protocol.C("gold", "Pão mágico")).Tag("pao-magico").Stack())
	}})
	return nil
}
```

| Ajuste | Efeito |
|---|---|
| `Rules.Starvation` | `StarveNormal` (para em meio coração), `StarveEasy` (em 5 corações), `StarveHard` (mata), `StarveNever` |
| `Rules.NoNaturalRegen` | barra cheia não cura |
| `p.SetFood`, `p.SetSaturation`, `p.AddExhaustion` | mudar direto |

Os eventos são `Eat` (mude `Food`), `FoodChange`, `Exhaust`, `Regen` e `Starve`, todos canceláveis.

- Com a fome ligada o servidor termina a refeição: não consuma o item você também.
- Para impedir de **começar** a comer, cancele `Hooks.Use`.
- Vale também em aventura; só criativo e espectador ficam de fora.
- Com `StarveHard` a vida pode chegar a 0: trate a morte no `Died` do combate.
- Para regeneração sem fome, `w.Rules.Regen = 40`.
