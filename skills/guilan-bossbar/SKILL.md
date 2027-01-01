---
name: guilan-bossbar
description: Barra no topo da tela (boss bar) no motor Guilan para tempo, progresso, vida de chefe ou anúncio. Use ao mostrar progresso a vários jogadores ou a vida de um chefão.
---

# Boss bar

É um objeto compartilhado: mudou, muda para todos que a veem. Seguro de qualquer goroutine. Quem desconecta sai sozinho; quem troca de mundo **continua** vendo.

```go
func barraDoMundo(s *server.Server, w *server.World, total int) {
	barra := server.NewBossBar(protocol.T("Tempo restante"), server.BarGreen)
	barra.SetStyle(server.BarNotched10)

	s.Hooks.EnterWorld.Add(server.Pass2(func(p *server.Player, para *server.World) {
		if para == w {
			barra.Add(p)
		}
	}))
	s.Hooks.LeaveWorld.Add(server.Pass2(func(p *server.Player, de *server.World) {
		if de == w {
			barra.Remove(p)
		}
	}))

	resta := total
	w.Every(server.TickRate, func() {
		if resta--; resta < 0 {
			resta = total
		}
		barra.SetProgress(float32(resta) / float32(total)) // 0 a 1
		barra.SetTitle(protocol.T("Tempo: " + format.Clock(time.Duration(resta)*time.Second)))
		if resta < 10 {
			barra.SetColor(server.BarRed)
		} else {
			barra.SetColor(server.BarGreen)
		}
	})
}

// Vida de um chefe, para quem está no mundo agora.
func barraDoChefe(chefe *server.Entity, nome string) {
	barra := server.NewBossBar(protocol.C("dark_red", nome), server.BarPurple)
	for _, p := range chefe.World().Players() {
		barra.Add(p)
	}
	parar := chefe.World().Every(4, func() {
		barra.SetProgress(max(0, chefe.Health()/chefe.MaxHealth()))
	})
	chefe.OnRemove = func(*server.Entity) {
		parar()
		barra.RemoveAll()
	}
}

func setup(s *server.Server) error {
	w, err := s.NewWorld("arena", world.NewFlat(32, 64))
	if err != nil {
		return err
	}
	barraDoMundo(s, w, 60)
	s.Commands.Register(server.Command{Name: "chefe", PlayerOnly: true, Run: func(c *server.CommandContext) {
		p := c.Player
		e := server.NewEntity(data.EntityWither, p.Location())
		e.SetMaxHealth(300)
		e.SetHealth(300)
		p.World().Spawn(e)
		barraDoChefe(e, "Guardião")
		e.Damage(100, p.Entity)
	}})
	return nil
}
```

Estilos: `BarSolid`, `BarNotched6`, `10`, `12`, `20`. `SetFlags(server.BarDarkenSky)` escurece o céu.

## Cuidados

- Reaproveite uma barra por partida; não crie uma por segundo.
- Ao encerrar a partida, chame `RemoveAll`.
- Registrar hooks a cada partida vaza memória: guarde a função que `Add` devolve e chame-a no fim, ou registre os hooks uma vez e procure a barra num mapa por mundo.
- Clientes 1.8 e 1.7 não mostram boss bar: repita o essencial no placar lateral.
