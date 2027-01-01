---
name: guilan-fome
description: Fome, comida, saturação e regeneração natural no motor Guilan. Use ao ligar a fome vanilla, mudar o que uma comida faz, criar comida personalizada, impedir de comer ou quando a barra de fome não desce.
---

# Fome

Desligada por padrão: a barra aparece cheia e comer não faz nada. Ligue em tudo com `server.Options{Hunger: true}` ou num mundo:

```go
func setup(s *server.Server) error {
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

## Ajustes

| Ajuste | Efeito |
|---|---|
| `Rules.Starvation` | `StarveNormal`, `StarveEasy` (para em 5 corações), `StarveHard`, `StarveNever` |
| `Rules.NoNaturalRegen` | barra cheia não cura |
| `p.SetFood`, `p.SetSaturation`, `p.AddExhaustion` | mudar na mão; não disparam eventos |

## Eventos

`Eat` (mude `Food`), `FoodChange`, `Exhaust` (`Amount`, `Reason`), `Regen` (`Amount`), `Starve` (`Damage`). Todos canceláveis.

## Cuidados

- Com a fome ligada o **servidor** termina a refeição, com os efeitos da comida. Não consuma o item você também.
- Para impedir de **começar** a comer, cancele `Hooks.Use`.
- Sem fome, mas com comida que cura (sopa em PvP)? Trate o clique em `Hooks.Use` e tire o item da mão.
- Ela vale em aventura também; só criativo e espectador ficam de fora.
- Com `StarveHard` a vida pode chegar a 0: trate a morte (`guilan-combate`, `Died`).
- Regeneração sem fome: `w.Rules.Regen = 40`.
