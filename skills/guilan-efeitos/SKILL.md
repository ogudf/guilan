---
name: guilan-efeitos
description: Efeitos de poção no motor Guilan (velocidade, força, veneno, invisibilidade etc.), com eventos para alterar ou recusar. Use ao dar, tirar, bloquear ou ajustar efeitos em jogadores.
---

# Efeitos

```go
func setup(s *server.Server) error {
	if _, err := s.NewWorld("spawn", world.NewFlat(32, 64)); err != nil {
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

## Comportamento

- O servidor **executa** os efeitos: veneno tira vida, regeneração cura, força e resistência contam no `combat`. Não aplique o dano ou a cura você também.
- `instant_health` e `instant_damage` agem na hora e não ficam ativos.
- Morrer limpa tudo. Trocar de mundo não: use `p.ClearEffects()` ao entrar numa partida.
- `AddEffect` devolve `false` se um hook recusou ou o efeito não pôde ser dado.
- O anticheat já considera velocidade, lentidão, pulo, queda lenta e levitação dados assim.

## Dicas

- Efeito contínuo numa área: dê 3 s a cada 2 s num timer, em vez de uma duração enorme.
- Visão noturna piscando no fim: renove antes de faltarem 10 s.
- Invisibilidade não esconde a armadura nem o item na mão.
- Força, fraqueza e resistência só mudam o dano se você usa `combat`.
- Nome digitado: confira em `data.Effects`.
