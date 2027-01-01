# 2. Combate

O motor valida o ataque (alcance, visão, anticheat) e avisa em `Hooks.Attack`. **Dano, morte e respawn são do jogo.** Se quer só as regras do Minecraft, use o [combate pronto](4-combate-pronto.md); este guia é para quem vai escrever as próprias. As fórmulas vanilla estão em `guilan/items`.

## Corpo a corpo com as regras vanilla

```go
func corpoACorpo(s *server.Server) {
	s.Hooks.Attack.Add(server.Pass(func(e *server.InteractEvent) {
		alvo := e.Target.Player()
		if e.Cancelled || alvo == nil || alvo.GameMode() != protocol.Survival {
			return
		}
		atacante := e.Player
		// A varredura só acontece com o golpe carregado, e não conta como outro.
		golpe := 1.0
		if !e.Sweep {
			golpe = carga(atacante)
		}
		r := items.Melee(items.MeleeInput{
			Weapon:    atacante.Inventory().HeldItem(),
			Charge:    golpe,
			OnGround:  true,
			Sprinting: atacante.Sprinting(),
		})

		var armadura []protocol.ItemStack
		for slot := server.SlotHelmet; slot <= server.SlotBoots; slot++ {
			armadura = append(armadura, alvo.Inventory().Get(slot))
		}
		dano := items.Defend(armadura, r.Damage, items.DamageMelee, 0, r.ArmorBypass)
		if e.Sweep { // ataque extra da varredura da espada
			dano = r.Sweep
		}

		direcao := atacante.Location().Direction()
		direcao.Y = 0
		empurrao := direcao.Normalize().Mul(0.4 + r.Knockback*0.5)
		empurrao.Y = 0.36
		alvo.SetVelocity(empurrao.Mul(items.KnockbackScale(armadura)))

		if r.Critical {
			alvo.World().SendViewers(alvo.Entity, &protocol.Animation{EntityID: alvo.EntityID(), Kind: 4})
		}
		ferir(s, alvo, atacante, float32(dano))
	}))
}
```

## Recarga do golpe

`MeleeInput.Charge` vai de 0 a 1 e depende do tempo desde o último golpe e da velocidade da arma.

```go
type chaveGolpe struct{}

func carga(p *server.Player) float64 {
	agora := p.World().Age()
	antes, ok := p.Value(chaveGolpe{}).(int64)
	p.SetValue(chaveGolpe{}, agora)
	if !ok {
		return 1
	}
	arma := items.WeaponOf(mcdata.ItemName(p.Inventory().HeldItem().ID))
	velocidade := arma.Speed
	if velocidade <= 0 {
		velocidade = 4
	}
	return min(1, float64(agora-antes)/(server.TickRate/velocidade))
}
```

## Ferir e morrer

A saída mais simples é nunca chegar a 0: trate como morte e reposicione. (Com vida 0 o cliente mostra a tela de morte, e o respawn passa por `Hooks.ClientCommand`, ação 0.)

```go
func ferir(s *server.Server, alvo, quem *server.Player, dano float32) {
	if dano >= alvo.Health() {
		s.Broadcast(protocol.T(quem.Name() + " derrotou " + alvo.Name()))
		alvo.SetHealth(alvo.MaxHealth())
		alvo.SetVelocity(protocol.Vec3{})
		alvo.Teleport(nil, alvo.World().Blocks.Spawn)
		return
	}
	alvo.Damage(dano, quem.Entity) // mostra o "piscar" para quem vê
}
```

## Arco

`ReleaseUse` avisa que o botão foi solto; `UsingItem` diz há quantos ticks estava puxado. O exemplo não gasta flechas do inventário.

```go
func arco(s *server.Server) {
	s.Hooks.ReleaseUse.Add(server.Pass(func(p *server.Player) {
		usando, ticks := p.UsingItem()
		if !usando {
			return
		}
		tiro, ok := items.ArrowShot(p.Inventory().HeldItem(), protocol.Stack(mcdata.ItemID(data.ItemArrow), 1), ticks)
		if !ok {
			return // fraco demais, ou não é um arco
		}
		flecha, err := p.World().Launch(data.EntityArrow, p.Eye(), p.Location().Direction().Mul(tiro.Speed), p.Entity)
		if err != nil {
			return
		}
		flecha.OnHitEntity = func(e, alvo *server.Entity) {
			t, q := alvo.Player(), e.Shooter()
			if t != nil && q != nil && q.Player() != nil {
				ferir(s, t, q.Player(), float32(tiro.HitDamage(e.Velocity().Len())))
			}
			e.Remove()
		}
		p.World().Sound(data.SoundEntityArrowShoot, p.Eye(), 1, 1)
	}))
}
```

## O resto de `guilan/items`

| Função | Para quê |
|---|---|
| `UseOf(item)` | o que o botão direito faz (comer, beber, arremessar, bloquear...) |
| `FoodOf`, `ConsumeEffects`, `PotionEffects` | comida e poções |
| `Projectile(tipo)` | velocidade, gravidade e dano de cada projétil |
| `Blast`, `ExplosionDamage` | explosões |
| `Fluids` | água e lava |
| `FireLifeTicks`, `LavaDamage` etc. | dano ambiental |
| `Sanitize` | limpar item vindo de cliente criativo |

## Juntando

```go
func setupCombate(s *server.Server) error {
	if _, err := s.NewWorld("arena", world.NewFlat(32, 64)); err != nil {
		return err
	}
	tablist.Attach(s, tablist.Options{}) // para se enxergarem
	s.Hooks.PreJoin.Add(server.Pass(func(e *server.JoinEvent) { e.GameMode = protocol.Survival }))
	s.Hooks.Join.Add(server.Pass(func(p *server.Player) {
		for i, nome := range []string{data.ItemIronSword, data.ItemBow} {
			p.Inventory().Set(server.SlotHotbar+i, protocol.Stack(mcdata.ItemID(nome), 1))
		}
		p.Inventory().Set(server.SlotChestplate, protocol.Stack(mcdata.ItemID(data.ItemIronChestplate), 1))
		p.Inventory().Set(server.SlotMain, protocol.Stack(mcdata.ItemID(data.ItemArrow), 64))
	}))
	corpoACorpo(s)
	arco(s)
	return nil
}
```
