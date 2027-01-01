# 4. Combate pronto

`guilan/combat` aplica as regras vanilla sem você escrevê-las: golpes entre jogadores e mobs, armadura, instantes sem dano, escudo, fogo, queda, estado "em combate" e crédito do abate. Para regras próprias, veja o [guia Combate](2-combate.md); não use os dois no mesmo mundo.

`combat.Attach` vai no `Setup`. O dano é o comportamento padrão do motor, que roda depois dos seus hooks: cancele em `Hooks.Attack` para recusar um golpe.

```go
func ligarCombate(s *server.Server) *combat.Manager {
	return combat.Attach(s, combat.Options{
		Active:     func(w *server.World) bool { return w.Name() == "guilan:arena" },
		FallDamage: true,
		BlockDamage: true, // fogo, lava, cacto, afogamento...
		Wear:       true, // gasta armas e armaduras
		Combat:     10 * server.TickRate,
		CanHurt: func(atacante, vitima *server.Entity) bool {
			return vitima.Location().Z > 8 // z <= 8 é área segura
		},
		Died: func(vitima *server.Entity, matador *server.Player, partes map[protocol.UUID]float64) {
			v := vitima.Player()
			if v == nil {
				return
			}
			if matador != nil {
				matador.AddExperience(10)
				s.Broadcast(protocol.T(matador.Name() + " derrotou " + v.Name()))
			}
			// Curar e reposicionar é com o jogo.
			v.SetHealth(v.MaxHealth())
			v.Teleport(nil, v.World().Blocks.Spawn)
		},
	})
}
```

Com `BlockDamage`, cada dano de bloco passa antes por `Hooks.BlockContact` ([lista](../../combat/README.md#blocos)).

`Dealt` e `Taken` multiplicam o dano (antes e depois da armadura). `partes` diz quanto cada atacante contribuiu, para assistências.

## Dano próprio

`Hurt` aplica um golpe pelas mesmas regras; `Ignite` queima; `InCombat` serve para barrar `/spawn` no meio da luta.

```go
func raio(c *combat.Manager, p *server.Player) {
	c.Hurt(p.Entity, combat.Hit{Amount: 6, From: p.Location().Vec3, Fire: 3 * server.TickRate})
}
```

Depois de um respawn por sua conta, chame `c.Reset(e)`.

## Juntando

```go
func setupCombatePronto(s *server.Server) error {
	if _, err := s.NewWorld("arena", world.NewFlat(32, 64)); err != nil {
		return err
	}
	c := ligarCombate(s)
	tablist.Attach(s, tablist.Options{}) // para se enxergarem
	s.Hooks.PreJoin.Add(server.Pass(func(e *server.JoinEvent) { e.GameMode = protocol.Survival }))
	s.Commands.Register(server.Command{Name: "spawn", Run: func(cc *server.CommandContext) {
		if p := cc.Player; p != nil {
			if c.InCombat(p) {
				cc.Reply(protocol.C("red", "Você está em combate."))
				return
			}
			p.Teleport(nil, p.World().Blocks.Spawn)
		}
	}})
	s.Commands.Register(server.Command{Name: "raio", Run: func(cc *server.CommandContext) {
		if cc.Player != nil {
			raio(c, cc.Player)
		}
	}})
	return nil
}
```
