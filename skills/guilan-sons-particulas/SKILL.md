---
name: guilan-sons-particulas
description: Tocar sons e criar partículas e efeitos visuais no motor Guilan. Use ao dar retorno sonoro ou visual a ações, marcar áreas com partículas coloridas ou criar rastros.
---

# Sons e partículas

```go
func setup(s *server.Server) error {
	w, err := s.NewWorld("spawn", world.NewFlat(32, 64))
	if err != nil {
		return err
	}
	s.Commands.Register(server.Command{Name: "festa", PlayerOnly: true, Run: func(c *server.CommandContext) {
		p := c.Player
		p.PlaySound(data.SoundEntityPlayerLevelup, p.Location().Vec3, 1, 1)        // só ele ouve
		p.World().Sound(data.SoundEntityGenericExplode, p.Location().Vec3, 1, 0.8) // todos por perto
		explosao(p.World(), p.Location().Vec3)
	}})
	w.Every(10, func() { anel(w, protocol.Vec3{X: 0.5, Y: 65.2, Z: 0.5}, 4) })
	return nil
}

func explosao(w *server.World, em protocol.Vec3) {
	w.Broadcast(&protocol.Particles{Name: data.ParticleFlame, Pos: em,
		Offset: protocol.Vec3{X: .5, Y: .5, Z: .5}, Speed: 0.05, Count: 40})
	w.Broadcast(&protocol.Particles{Name: data.ParticleBlock, Pos: em,
		Block: mcdata.State(data.BlockStone), Count: 30})
}

// Círculo colorido no chão para marcar uma área.
func anel(w *server.World, centro protocol.Vec3, raio float64) {
	for i := range 24 {
		a := 2 * math.Pi * float64(i) / 24
		pos := centro.Add(protocol.Vec3{X: raio * math.Cos(a), Z: raio * math.Sin(a)})
		w.Broadcast(&protocol.Particles{Name: data.ParticleDust, Pos: pos,
			Color: [3]float32{1, 0.2, 0}, Scale: 1, Count: 1}) // cor RGB de 0 a 1
	}
}
```

## Parâmetros

- Som: `volume` maior que 1 aumenta o alcance; `pitch` de 0,5 (grave) a 2 (agudo).
- Partícula: `Offset` espalha em torno de `Pos`; `Count` é a quantidade; `Speed` a velocidade.
- `dust` usa `Color` e `Scale`; `block` e `falling_dust` usam `Block`; `item` usa `Item`.

## Regras

- Use as constantes `data.Sound...` e `data.Particle...`: nome errado não compila.
- Partícula para um só: `p.Send(&protocol.Particles{...})`.
- Cada partícula é um pacote por jogador. 24 pontos a cada 10 ticks é aceitável; centenas por tick não.
- Sons e partículas que a versão do cliente não tem são trocados por um parecido ou ignorados. Não sinalize só por eles algo de que o jogo depende.
- Outros efeitos visuais: `w.BreakEffect(pos, estado, nil)`, `w.Strike(pos)`, `e.SetGlowing(true)`, `e.SetOnFire(true)`.
