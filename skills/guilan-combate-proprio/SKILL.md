---
name: guilan-combate-proprio
description: Regras de dano próprias sobre Hooks.Attack no motor Guilan, usando as fórmulas de items. Use quando o combate vanilla não serve, como dano fixo, PvP estilo 1.8 sem recarga, sumô sem dano, um golpe mata ou RPG com atributos.
---

# Combate próprio

Primeiro confira se `combat` com `Dealt`, `Taken` e `CanHurt` não resolve (`guilan-combate`). Se não, trate `Hooks.Attack`. O motor já validou alcance e visão.

## Sumô: empurra, não fere

```go
func sumo(s *server.Server, arena *server.World) {
	s.Hooks.Attack.Add(server.Pass(func(e *server.InteractEvent) {
		alvo := e.Target.Player()
		if e.Cancelled || e.Sweep || alvo == nil || alvo.World() != arena {
			return
		}
		if !alvo.Cooldown("atingido", 10) { // meio segundo sem novo golpe, como no vanilla
			return
		}
		empurrao := e.Player.Location().Direction()
		empurrao.Y = 0
		empurrao = empurrao.Normalize().Mul(0.5)
		empurrao.Y = 0.36
		alvo.SetVelocity(empurrao)
		arena.Broadcast(&protocol.Animation{EntityID: alvo.EntityID(), Kind: 1}) // pisca vermelho
	}))
}
```

## Dano com atributos

```go
type ficha struct{ forca, defesa float64 }

type chaveFicha struct{}

func fichaDe(p *server.Player) ficha {
	f, _ := p.Value(chaveFicha{}).(ficha)
	return f
}

func rpg(s *server.Server, arena *server.World) {
	s.Hooks.Attack.Add(server.Pass(func(e *server.InteractEvent) {
		alvo := e.Target.Player()
		if e.Cancelled || e.Sweep || alvo == nil || alvo.World() != arena || alvo.GameMode() != protocol.Survival {
			return
		}
		if !alvo.Cooldown("atingido", 10) {
			return
		}
		dano := max(1, 4+fichaDe(e.Player).forca-fichaDe(alvo).defesa)
		ferir(alvo, e.Player, float32(dano))
	}))
}

// Nunca deixe chegar a 0: evita a tela de morte.
func ferir(alvo, quem *server.Player, dano float32) {
	if dano < alvo.Health() {
		alvo.Damage(dano, quem.Entity)
		alvo.Knockback(quem.Location().Vec3, 0.4)
		return
	}
	alvo.World().Message(protocol.T(quem.Name() + " derrotou " + alvo.Name()))
	alvo.SetHealth(alvo.MaxHealth())
	alvo.SetVelocity(protocol.Vec3{})
	alvo.Teleport(nil, alvo.World().Blocks.Spawn)
}

func setup(s *server.Server) error {
	a, err := s.NewWorld("sumo", world.NewFlat(6, 64))
	if err != nil {
		return err
	}
	b, err := s.NewWorld("rpg", world.NewFlat(24, 64))
	if err != nil {
		return err
	}
	tablist.Attach(s, tablist.Options{})
	a.Rules.Void = 60 // caiu da plataforma
	sumo(s, a)
	rpg(s, b)
	s.Hooks.PreJoin.Add(server.Pass(func(e *server.JoinEvent) { e.GameMode = protocol.Survival }))
	return nil
}
```

## Fórmulas vanilla avulsas

`items.Melee(items.MeleeInput{Weapon, Charge, OnGround, Sprinting})` dá dano, crítico, varredura e empurrão. `items.Defend(armadura, dano, items.DamageMelee, resistencia, bypass)` aplica a armadura. Exemplo completo com recarga: `guides/Gameplay/2-combate.md` no módulo.

Para o PvP da 1.8, sem recarga, passe sempre `Charge: 1`.

## Cuidados

- `e.Sweep` marca os golpes extras da varredura da espada. Ignore-os, ou trate-os como dano reduzido.
- Respeite `e.Cancelled`: times e proteções cancelam antes.
- Limite os golpes por vítima (o `Cooldown` acima); sem isso, quem clica rápido mata na hora.
- Não use junto com `combat` no mesmo mundo.
