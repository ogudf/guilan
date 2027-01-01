---
name: guilan-projeteis
description: Flechas, bolas de neve, feitiços, explosões e disparos no motor Guilan (World.Launch). Use ao criar armas de longo alcance, arcos, varinhas, granadas ou projéteis com efeito próprio.
---

# Projéteis

`w.Launch` cria o projétil com a física do tipo. Dano e efeito são seus, em `OnHitEntity` e `OnHitBlock`.

```go
func setup(s *server.Server) error {
	if _, err := s.NewWorld("arena", world.NewFlat(32, 64)); err != nil {
		return err
	}
	c := combat.Attach(s, combat.Options{})
	s.Hooks.PreJoin.Add(server.Pass(func(e *server.JoinEvent) { e.GameMode = protocol.Survival }))
	s.Hooks.Use.Add(server.Pass(func(e *server.UseEvent) {
		if e.Hand != protocol.MainHand || e.Repeat || e.Item.Tag != "varinha" {
			return
		}
		e.Cancelled = true
		if e.Player.Cooldown("varinha", 10) {
			bolaDeFogo(c, e.Player)
		}
	}))
	arco(s, c)
	s.Commands.Register(server.Command{Name: "armas", PlayerOnly: true, Run: func(x *server.CommandContext) {
		inv := x.Player.Inventory()
		inv.Set(server.SlotHotbar, items.New(data.ItemBlazeRod).Name(protocol.C("gold", "Varinha")).Tag("varinha").Stack())
		inv.Set(server.SlotHotbar+1, items.New(data.ItemBow).Stack())
		inv.Set(server.SlotMain, items.New(data.ItemArrow).Count(64).Stack())
	}})
	return nil
}

func bolaDeFogo(c *combat.Manager, p *server.Player) {
	w := p.World()
	b, err := w.Launch(data.EntitySmallFireball, p.Eye(), p.Location().Direction().Mul(1.2), p.Entity)
	if err != nil {
		return
	}
	b.Lifetime = 5 * server.TickRate
	b.Tick = func(e *server.Entity) { // rastro
		w.Broadcast(&protocol.Particles{Name: data.ParticleFlame, Pos: e.Location().Vec3, Count: 2})
	}
	estourar := func(em protocol.Vec3) {
		w.Broadcast(&protocol.Particles{Name: data.ParticleExplosion, Pos: em, Count: 1})
		w.Sound(data.SoundEntityGenericExplode, em, 1, 1.4)
		for _, alvo := range w.EntitiesNear(em, 3) {
			if alvo != p.Entity && alvo.Living() {
				c.Hurt(alvo, combat.Hit{Amount: 5, Source: p.Entity, Kind: items.DamageExplosion, From: em, Knockback: 0.6, Fire: 40})
			}
		}
		b.Remove()
	}
	b.OnHitEntity = func(e, _ *server.Entity) { estourar(e.Location().Vec3) }
	b.OnHitBlock = func(_ *server.Entity, hit world.Hit) { estourar(hit.Point) }
}

// Arco com a força vanilla.
func arco(s *server.Server, c *combat.Manager) {
	s.Hooks.ReleaseUse.Add(server.Pass(func(p *server.Player) {
		usando, ticks := p.UsingItem()
		flecha := protocol.Stack(mcdata.ItemID(data.ItemArrow), 1)
		tiro, ok := items.ArrowShot(p.Inventory().HeldItem(), flecha, ticks)
		if !usando || !ok {
			return // fraco demais, ou não é um arco
		}
		if !p.Inventory().Take(1, func(it protocol.ItemStack) bool { return it.ID == flecha.ID }) {
			return
		}
		e, err := p.World().Launch(data.EntityArrow, p.Eye(), p.Location().Direction().Mul(tiro.Speed), p.Entity)
		if err != nil {
			return
		}
		e.OnHitEntity = func(e, alvo *server.Entity) {
			c.Hurt(alvo, combat.Hit{Amount: tiro.HitDamage(e.Velocity().Len()), Source: e.Shooter(),
				Kind: items.DamageProjectile, From: p.Location().Vec3, Knockback: 0.4})
			e.Remove()
		}
		p.World().Sound(data.SoundEntityArrowShoot, p.Eye(), 1, 1)
	}))
}
```

## Explosão que quebra blocos

`items.Blast` calcula quais blocos caem; veja `go doc github.com/ogudf/guilan/items Blast`. Para TNT com pavio há `w.PrimeTNT`, que precisa de `w.Redstone`.

## Cuidados

- Remova o projétil em `OnHitEntity`. Em `OnHitBlock` ele para onde bateu: flechas podem ficar até o `Lifetime`.
- Sem `OnHitEntity`, atravessa sem efeito. Vida máxima padrão: um minuto.
- O dano por projétil passa por `CanHurt` do `combat`. Sem `combat`, confira times você mesmo com `teams.CanHurt`.
- Velocidade em blocos por tick: flecha cheia 3, bola de neve 1,5.
- Arremessáveis vanilla (pérola, poção, ovo) não voam sozinhos: trate em `Hooks.Use`, com `items.Projectile(tipo)`.
