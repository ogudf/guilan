---
name: guilan-entidades
description: Criar, mover, equipar, consultar e remover entidades no motor Guilan, com física, montaria e visibilidade por jogador. Use ao colocar mobs, veículos, armor stands ou objetos no mundo e reagir a cliques ou golpes neles.
---

# Entidades

Tudo o que se vê num mundo é `*server.Entity`; `Player` embute uma. **Todos os métodos são da goroutine do mundo.**

```go
func setup(s *server.Server) error {
	w, err := s.NewWorld("spawn", world.NewFlat(32, 64))
	if err != nil {
		return err
	}
	alvo(w, protocol.At(4.5, 65, 4.5)) // no Setup ninguém mais usa w
	montaria(w, protocol.At(-6.5, 65, -6.5))
	s.Commands.Register(server.Command{Name: "invocar", OpOnly: true, PlayerOnly: true, Run: func(c *server.CommandContext) {
		if len(c.Args) != 1 {
			return
		}
		// Nome digitado: SpawnType devolve erro; NewEntity entraria em pânico.
		if _, err := c.Player.World().SpawnType(c.Args[0], c.Player.Location()); err != nil {
			c.Reply(protocol.C("red", err.Error()))
		}
	}})
	s.Commands.Register(server.Command{Name: "limpar", OpOnly: true, PlayerOnly: true, Run: func(c *server.CommandContext) {
		n := 0
		for _, e := range c.Player.World().EntitiesNear(c.Player.Location().Vec3, 10) {
			if e.Player() == nil { // nunca remova jogadores
				e.Remove()
				n++
			}
		}
		c.Reply(protocol.T(strconv.Itoa(n) + " removidas"))
	}})
	return nil
}

func alvo(w *server.World, em protocol.Location) *server.Entity {
	e := server.NewEntity(data.EntityZombie, em)
	e.Physics = server.MobPhysics() // sem isto fica parada no ar
	e.SetCustomName(protocol.C("red", "Alvo"), true)
	e.SetEquipment(protocol.EquipHead, protocol.Stack(mcdata.ItemID(data.ItemLeatherHelmet), 1))
	e.OnAttack = func(ev *server.InteractEvent) { // atacar não dá dano sozinho
		if e.Damage(5, ev.Player.Entity) {
			e.Knockback(ev.Player.Location().Vec3, 0.4)
		}
	}
	e.OnDeath = func(_, quem *server.Entity) { // quem pode ser nil
		if quem != nil && quem.Player() != nil {
			quem.Player().AddExperience(5)
		}
	}
	return w.Spawn(e)
}

func montaria(w *server.World, em protocol.Location) {
	porco := server.NewEntity(data.EntityPig, em)
	porco.Invulnerable = true
	porco.OnInteract = func(ev *server.InteractEvent) { porco.AddPassenger(ev.Player.Entity) } // agachar desmonta
	w.Spawn(porco)
}
```

Com `combat` anexado, o dano em mobs já acontece: **não** ponha `Damage` no `OnAttack`, ou ele conta duas vezes.

## Física

| Função | Comportamento |
|---|---|
| nenhuma | fica onde você puser |
| `MobPhysics()` | cai, anda, sobe um bloco |
| `FlyingPhysics()` | voa em três dimensões |
| `ItemPhysics()` | cai e desliza |
| `ProjectilePhysics(g, d)` | para no que acertar |

`MoveTo(ponto, velocidade)` e `Follow(alvo, velocidade, distância)` andam em linha reta. **Não há busca de caminho.** Velocidade em blocos por tick: 0,15 é um zumbi.

## Procurar

`w.Entities()`, `EntitiesNear(pos, raio)`, `EntitiesIn(caixa)`, `Nearest(pos, raio, filtro)`, `NearestPlayer(pos, raio)`, `EntityHit(olho, direção, alcance, ignorar)` para a entidade na mira.

## Outros recursos

- `e.Value`: seus dados. `e.Lifetime`: ticks até sumir.
- `e.Tick`: código por tick. Mantenha leve, ou use `e.Age()%10 == 0`.
- `e.VisibleTo`, `e.Hide(p)`, `e.Show(p)`: quem enxerga.
- `SetGlowing`, `SetInvisible`, `SetNoGravity`, `SetPose`, `LookAt`.
- `KeepPassengers = true` impede descer. O motor não move a montaria pelos comandos do passageiro.

## Cuidados

- Entidades não são salvas nem vão para outro mundo: recrie ao iniciar.
- Guardou um `*Entity`? Confira `e.Alive()` antes de usar mais tarde.
- Tipo que o cliente antigo não conhece aparece como um parecido, ou nada.
