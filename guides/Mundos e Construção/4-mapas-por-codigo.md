# 4. Mapas gerados por código

Um `world.World` é só dados: dá para montar fora de qualquer goroutine de jogo, testar e reaproveitar.

## Formas

```go
func ilha(w *world.World, cx, y, cz, raio int32) {
	for x := -raio; x <= raio; x++ {
		for z := -raio; z <= raio; z++ {
			d := x*x + z*z
			if d > raio*raio {
				continue
			}
			// Mais funda no meio.
			fundo := (raio*raio - d) / (raio + 1)
			for h := int32(1); h <= fundo; h++ {
				w.SetBlock(protocol.BlockPos{X: cx + x, Y: y - h, Z: cz + z}, mcdata.State(data.BlockStone))
			}
			w.SetBlock(protocol.BlockPos{X: cx + x, Y: y, Z: cz + z}, mcdata.State(data.BlockGrassBlock))
		}
	}
}

func arquipelago(semente uint64) *world.World {
	r := rand.New(rand.NewPCG(semente, 0))
	w := world.New()
	ilha(w, 0, 63, 0, 10)
	for i := range 6 {
		ang := float64(i) * math.Pi / 3
		ilha(w, int32(30*math.Cos(ang)), 63, int32(30*math.Sin(ang)), 4+r.Int32N(4))
	}
	w.Spawn = protocol.At(0.5, 64, 0.5)
	return w
}
```

A mesma semente dá sempre o mesmo mapa.

## Gerar uma vez, salvar

```go
func mapaSalvo(pasta string) (*world.World, error) {
	if _, err := os.Stat(pasta); err == nil {
		w, _, err := world.LoadMCA(pasta) // um mapa com erro não é sobrescrito
		return w, err
	}
	w := arquipelago(1)
	return w, w.SaveMCA(pasta)
}
```

`SaveMCA` de `world.World` bloqueia: use-o no `Setup` ou em `s.Async`, sempre sobre um mundo que ninguém está alterando (um `Clone`, se ele estiver em jogo).

## Juntando

```go
func setupMapas(s *server.Server) error {
	modelo := arquipelago(1) // nunca é alterado
	if _, err := s.NewWorld("spawn", modelo.Clone()); err != nil {
		return err
	}
	var n atomic.Int32
	s.Commands.Register(server.Command{Name: "nova", OpOnly: true, Run: func(c *server.CommandContext) {
		p := c.Player
		if p == nil {
			return
		}
		w, err := c.Server.NewWorld("ilhas"+strconv.Itoa(int(n.Add(1))), modelo.Clone())
		if err != nil {
			c.Reply(protocol.C("red", err.Error()))
			return
		}
		p.Teleport(w, w.Blocks.Spawn)
	}})
	return nil
}
```
