# 1. Entidades

Tudo o que se vê num mundo é uma `*server.Entity` (jogadores a embutem). Todos os métodos são da goroutine do mundo.

## Criar

```go
func criar(w *server.World) {
	// Nome fixo no código: NewEntity (pânico se desconhecido).
	v := server.NewEntity(data.EntityVillager, protocol.At(2.5, 65, 2.5))
	v.Invulnerable = true
	v.SetCustomName(protocol.C("green", "Vendedor"), true)
	v.OnClick = func(e *server.InteractEvent) { // qualquer botão, uma vez por clique
		e.Player.Message(protocol.T("Quer comprar algo?"))
	}
	w.Spawn(v)
}

// Nome vindo de fora: SpawnType devolve erro.
func invocar(w *server.World, nome string, em protocol.Location) error {
	_, err := w.SpawnType(nome, em)
	return err
}
```

`OnInteract` é só o botão direito e pode disparar uma vez por mão (confira `e.Hand`); `OnAttack` é só o esquerdo.

Clientes antigos sem um tipo veem um parecido, ou nada.

## Física e movimento

Sem `Physics`, a entidade fica onde você a põe. `MoveTo` e `Follow` andam em linha reta e pulam um bloco; **não há busca de caminho**.

```go
func zumbi(w *server.World, em protocol.Location) {
	z := server.NewEntity(data.EntityZombie, em)
	z.Physics = server.MobPhysics()
	z.SetEquipment(protocol.EquipHead, protocol.Stack(mcdata.ItemID(data.ItemLeatherHelmet), 1))
	espera := 0
	z.Tick = func(z *server.Entity) {
		if espera > 0 {
			espera--
		}
		alvo := z.World().NearestPlayer(z.Location().Vec3, 16)
		if alvo == nil {
			z.StopMoving()
			return
		}
		z.Follow(alvo.Entity, 0.15, 1.2)
		if espera == 0 && alvo.Location().Distance(z.Location().Vec3) < 1.8 {
			espera = server.TickRate
			alvo.Damage(3, z) // só tira vida; a morte é com o jogo (guia "Combate")
			alvo.Knockback(z.Location().Vec3, 0.4)
		}
	}
	z.OnDeath = func(e, quem *server.Entity) {
		if quem != nil && quem.Player() != nil {
			quem.Player().AddExperience(5)
		}
	}
	// Hooks.Attack não dá dano sozinho: a entidade faz isso aqui.
	z.OnAttack = func(e *server.InteractEvent) {
		if z.Damage(5, e.Player.Entity) {
			z.Knockback(e.Player.Location().Vec3, 0.4)
		}
	}
	w.Spawn(z)
}
```

`FlyingPhysics()` voa em três dimensões; `ItemPhysics()` cai e desliza.

## Projéteis

`Launch` cria um com a física certa. Dano e efeitos são seus. Arcos, varinhas e explosões: [Projéteis](9-projeteis.md).

```go
func bolaDeNeve(p *server.Player) {
	w := p.World()
	bola, err := w.Launch(data.EntitySnowball, p.Eye(), p.Location().Direction().Mul(1.5), p.Entity)
	if err != nil {
		return
	}
	bola.OnHitEntity = func(e, alvo *server.Entity) {
		alvo.Damage(1, e.Shooter())
		alvo.Knockback(e.Location().Vec3, 0.6)
		e.Remove()
	}
	bola.OnHitBlock = func(e *server.Entity, hit world.Hit) {
		e.World().Sound(data.SoundBlockSnowBreak, hit.Point, 1, 1)
		e.Remove()
	}
}
```

## Montaria

```go
func montaria(w *server.World, em protocol.Location) {
	porco := server.NewEntity(data.EntityPig, em)
	porco.Invulnerable = true
	porco.OnInteract = func(e *server.InteractEvent) {
		porco.AddPassenger(e.Player.Entity) // agachar desmonta
	}
	w.Spawn(porco)
}
```

`KeepPassengers = true` impede descer. O motor não move a montaria pelo comando do passageiro.

## Manequins

Parecem jogadores, com skin, mas não contam como online e não têm eventos de jogador. Para atendentes e adversários, veja [NPCs e bots](10-npcs-e-bots.md).

```go
func manequim(w *server.World) {
	m := server.NewMannequin(protocol.At(-2.5, 65, 2.5), "Recordista", nil) // nil = skin padrão
	m.SetEquipment(protocol.EquipMainHand, protocol.Stack(mcdata.ItemID(data.ItemDiamondSword), 1))
	w.Spawn(m)
}
```

Skin real: `auth.NewMojang(auth.MojangConfig{}).Textures(ctx, "Nick")`, chamado dentro de `s.Async`.

## Consultar

```go
func limpar(w *server.World, centro protocol.Vec3) int {
	n := 0
	for _, e := range w.EntitiesNear(centro, 10) {
		if e.Player() == nil {
			e.Remove()
			n++
		}
	}
	return n
}
```

Também há `EntitiesIn(caixa)`, `Nearest(pos, raio, filtro)`, `EntityHit(origem, direção, alcance, ignorar)` e `Entities()`.

## Aparência

`SetGlowing`, `SetInvisible`, `SetOnFire` (só visual), `SetNoGravity`, `SetSilent`, `SetPose`, `LookAt`.

## Juntando

```go
func setupEntidades(s *server.Server) error {
	w, err := s.NewWorld("spawn", world.NewFlat(32, 64))
	if err != nil {
		return err
	}
	criar(w)
	tablist.Attach(s, tablist.Options{}) // para os jogadores se enxergarem
	zumbi(w, protocol.At(12.5, 65, 12.5))
	montaria(w, protocol.At(-6.5, 65, -6.5))
	manequim(w)
	s.Commands.Register(server.Command{Name: "neve", Run: func(c *server.CommandContext) {
		if c.Player != nil {
			bolaDeNeve(c.Player)
		}
	}})
	s.Commands.Register(server.Command{Name: "invocar", OpOnly: true, Run: func(c *server.CommandContext) {
		if c.Player == nil || len(c.Args) != 1 {
			return
		}
		if err := invocar(c.Player.World(), c.Args[0], c.Player.Location()); err != nil {
			c.Reply(protocol.C("red", err.Error()))
		}
	}})
	s.Commands.Register(server.Command{Name: "limpar", OpOnly: true, Run: func(c *server.CommandContext) {
		if p := c.Player; p != nil {
			c.Reply(protocol.T(strconv.Itoa(limpar(p.World(), p.Location().Vec3)) + " removidas"))
		}
	}})
	return nil
}
```
