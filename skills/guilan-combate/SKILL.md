---
name: guilan-combate
description: PvP e PvE com regras vanilla prontas no motor Guilan (pacote combat), com armadura, escudo, queda, fogo, estado em combate e crédito de abate. Use ao ligar dano entre jogadores, tratar mortes, criar zona segura ou quando bater não causa dano.
---

# Combate pronto

Sem este pacote, **atacar não causa dano nenhum**. Ligue no `Setup`.

```go
func setup(s *server.Server) error {
	lobby, err := s.NewWorld("lobby", world.NewFlat(16, 64))
	if err != nil {
		return err
	}
	arena, err := s.NewWorld("arena", world.NewFlat(32, 64))
	if err != nil {
		return err
	}
	tablist.Attach(s, tablist.Options{})

	var c *combat.Manager
	c = combat.Attach(s, combat.Options{
		Active:      func(w *server.World) bool { return w == arena },
		FallDamage:  true,
		BlockDamage: true, // lava, fogo, cacto, afogamento
		Wear:        true, // gasta armas e armaduras
		Combat:      10 * server.TickRate,
		CanHurt: func(atacante, vitima *server.Entity) bool {
			return vitima.Location().Z > 8 // z <= 8 é zona segura
		},
		Died: func(vitima *server.Entity, matador *server.Player, partes map[protocol.UUID]float64) {
			v := vitima.Player()
			if v == nil {
				return // um mob: a recompensa pode ficar em OnDeath
			}
			if matador != nil {
				matador.AddExperience(10)
				arena.Message(protocol.T(matador.Name() + " derrotou " + v.Name()))
			}
			// Curar e reposicionar é com o jogo.
			v.ClearEffects()
			v.SetHealth(v.MaxHealth())
			v.Teleport(nil, arena.Blocks.Spawn)
			c.Reset(v.Entity) // apaga fogo e estado de combate
		},
	})

	s.Hooks.EnterWorld.Add(server.Pass2(func(p *server.Player, w *server.World) {
		if w == arena {
			p.SetGameMode(protocol.Survival)
			p.Inventory().Set(server.SlotHotbar, protocol.Stack(mcdata.ItemID(data.ItemIronSword), 1))
		}
	}))
	s.Commands.Register(server.Command{Name: "arena", PlayerOnly: true, Run: func(x *server.CommandContext) {
		x.Player.Teleport(arena, arena.Blocks.Spawn)
	}})
	s.Commands.Register(server.Command{Name: "lobby", PlayerOnly: true, Run: func(x *server.CommandContext) {
		if c.InCombat(x.Player) {
			x.Reply(protocol.C("red", "Você está em combate."))
			return
		}
		x.Player.Teleport(lobby, lobby.Blocks.Spawn)
	}})
	return nil
}
```

## Opções

| Campo | Efeito |
|---|---|
| `Active` | mundos com combate; nil = todos |
| `CanHurt` | times, zonas seguras, níveis |
| `Dealt`, `Taken` | multiplicam o dano, antes e depois da armadura. Devolver 0 vale 1: para anular, use `CanHurt` |
| `FallDamage`, `BlockDamage`, `Wear` | desligados por padrão |
| `Died` | morte, matador e parte do dano de cada um (assistências) |

## Dano por código

`c.Hurt(e, combat.Hit{Amount: 6, Source: quem, From: origem, Knockback: 0.4})` passa por armadura, escudo e `CanHurt`. `c.Ignite(e, ticks)` queima. `e.Damage(n, fonte)` ignora a armadura.

## Fugir saindo do jogo

```go
func punirFuga(s *server.Server, c *combat.Manager, soltar func(*server.Player)) {
	s.Hooks.LeaveWorld.Add(server.Pass2(func(p *server.Player, _ *server.World) {
		if c.InCombat(p) {
			soltar(p) // largar itens, contar a morte
		}
	}))
}
```

## Bater não dá dano?

1. Vítima em `Survival` ou `Adventure`? Criativo e espectador não levam.
2. `Active` ou `CanHurt` recusaram? Times bloqueiam aliados.
3. Os dois se enxergam? Sem `tablist` não há em quem bater.
4. Um hook em `Hooks.Attack` cancelou? O anticheat também cancela golpe impossível.
5. Dois sistemas de combate no mesmo mundo contam dano em dobro: use um.
