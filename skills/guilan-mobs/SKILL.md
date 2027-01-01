---
name: guilan-mobs
description: Mobs que perseguem, atacam, renascem e andam por caminhos no motor Guilan (pacote mobs). Use ao criar inimigos, guardas, chefes, ondas de tower defense ou farms de mobs, ou quando pedirem IA e spawn de monstros.
---

# Mobs

O motor não tem a IA vanilla, nem nascimento natural, nem busca de caminho. O pacote `mobs` traz perseguição, renascimento e caminho fixo.

```go
func setup(s *server.Server) error {
	w, err := s.NewWorld("spawn", world.NewFlat(32, 64))
	if err != nil {
		return err
	}
	c := combat.Attach(s, combat.Options{
		Died: func(v *server.Entity, _ *server.Player, _ map[protocol.UUID]float64) {
			if p := v.Player(); p != nil {
				p.SetHealth(p.MaxHealth())
				p.Teleport(nil, w.Blocks.Spawn)
			}
		},
	})
	// Renasce 10 s depois de morrer.
	mobs.Respawn(w, 10*server.TickRate, func() *server.Entity {
		return guarda(w, c, protocol.Vec3{X: 14.5, Y: 65, Z: 14.5})
	})
	patrulha(w)
	return nil
}

func guarda(w *server.World, c *combat.Manager, casa protocol.Vec3) *server.Entity {
	e := w.Spawn(server.NewEntity(data.EntityZombie, protocol.Location{Vec3: casa}))
	e.SetMaxHealth(40)
	e.SetHealth(40)
	e.OnDeath = func(_, quem *server.Entity) {
		if quem != nil && quem.Player() != nil {
			quem.Player().AddExperience(10)
		}
	}
	mobs.Chaser{
		Area: world.AABB{ // não persegue fora daqui; volta para Home
			Min: protocol.Vec3{X: 6, Y: 60, Z: 6},
			Max: protocol.Vec3{X: 24, Y: 72, Z: 24},
		},
		Home:    casa,
		Sight:   12,
		Speed:   0.18,
		Recover: true, // cura quando não há alvo
		Name:    protocol.C("red", "Guarda"),
		Hit: func(mob *server.Entity, alvo *server.Player) { // obrigatório
			c.Hurt(alvo.Entity, combat.Hit{Amount: 4, Source: mob, From: mob.Location().Vec3, Knockback: 0.4})
		},
	}.Start(e)
	return e
}

// Vai e volta por pontos fixos, atravessando paredes.
func patrulha(w *server.World) {
	a, b := protocol.Vec3{X: -10.5, Y: 65, Z: 0.5}, protocol.Vec3{X: -10.5, Y: 65, Z: 15.5}
	e := w.Spawn(server.NewEntity(data.EntityVillager, protocol.Location{Vec3: a}))
	e.Invulnerable = true
	var andar func()
	andar = func() { mobs.Follow(e, 0.1, []protocol.Vec3{b, a}, andar) }
	andar()
}
```

## Peças

| Peça | Para quê |
|---|---|
| `mobs.Chaser` | caça o jogador mais próximo na área e chama `Hit` |
| `Chaser.Target` | filtro de quem é caçado (padrão: sobrevivência e aventura) |
| `mobs.Respawn` | mantém um vivo; devolve a função que para |
| `mobs.Follow` | percorre pontos; `done` ao chegar (ondas de tower defense) |
| `mobs.HealthTag` | nome e vida sobre a entidade |

## Ondas

```go
func onda(w *server.World, n int, novo func() *server.Entity, limpa func()) { // goroutine do mundo
	vivos := n
	for i := range n {
		w.After(i*10, func() { // espalha o nascimento
			e := novo()
			e.OnRemove = func(*server.Entity) {
				if vivos--; vivos == 0 {
					limpa()
				}
			}
		})
	}
}
```

## Cuidados

- `Chaser.Start` ocupa `e.Tick`. Se precisa de código próprio por tick, guarde o anterior e chame-o.
- Sem busca de caminho, paredes prendem o mob: desenhe arenas abertas.
- Sem `combat`, `Hit` pode usar `alvo.Damage`, mas a armadura não conta e a morte é com você.
- Muitos mobs pesam no tick: poucas dezenas por mundo, e confira o TPS.
