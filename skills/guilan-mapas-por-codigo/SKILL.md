---
name: guilan-mapas-por-codigo
description: Gerar arenas, ilhas e terrenos pelo código Go no motor Guilan, com semente e reaproveitamento. Use quando não há mapa pronto, para skywars, parkour, labirintos e arenas aleatórias, ou para explicar a falta de geração de terreno vanilla.
---

# Mapas gerados por código

O motor **não gera terreno**. Um `world.World` é só dados: monte com laços, fora de qualquer goroutine de jogo, e abra com `NewWorld`.

```go
func ilha(w *world.World, cx, y, cz, raio int32) {
	for x := -raio; x <= raio; x++ {
		for z := -raio; z <= raio; z++ {
			d := x*x + z*z
			if d > raio*raio {
				continue
			}
			fundo := (raio*raio - d) / (raio + 1) // mais funda no meio
			for h := int32(1); h <= fundo; h++ {
				w.SetBlock(protocol.BlockPos{X: cx + x, Y: y - h, Z: cz + z}, mcdata.State(data.BlockStone))
			}
			w.SetBlock(protocol.BlockPos{X: cx + x, Y: y, Z: cz + z}, mcdata.State(data.BlockGrassBlock))
		}
	}
}

// Mapa devolve também os pontos de nascimento de cada equipe.
func arquipelago(semente uint64, ilhas int) (*world.World, []protocol.Location) {
	r := rand.New(rand.NewPCG(semente, 0)) // math/rand/v2: a mesma semente dá o mesmo mapa
	w := world.New()
	ilha(w, 0, 80, 0, 10)
	w.Spawn = protocol.At(0.5, 81, 0.5)
	var nascimentos []protocol.Location
	for i := range ilhas {
		ang := 2 * math.Pi * float64(i) / float64(ilhas)
		x, z := int32(35*math.Cos(ang)), int32(35*math.Sin(ang))
		ilha(w, x, 80, z, 4+r.Int32N(3))
		nascimentos = append(nascimentos, protocol.At(float64(x)+0.5, 81, float64(z)+0.5))
	}
	return w, nascimentos
}

func setup(s *server.Server) error {
	modelo, nascimentos := arquipelago(1, 8) // nunca alterado depois daqui
	w, err := s.NewWorld("ilhas", modelo.Clone())
	if err != nil {
		return err
	}
	w.Rules.Void = 40 // cair abaixo de y 40 conta como vazio
	var vez int
	s.Hooks.PreJoin.Add(server.Pass(func(e *server.JoinEvent) { // só o coordenador toca em vez
		e.Location = nascimentos[vez%len(nascimentos)]
		vez++
	}))
	return nil
}
```

## Dicas

- `Fill(a, b, estado)` preenche uma caixa inteira, bem mais rápido que um laço.
- Os pés do jogador ficam um acima do piso: piso em y 80, nascimento em y 81. Some 0,5 em X e Z para o centro do bloco.
- Gere no `Setup`. Para gerar com o servidor no ar, faça em `s.Async` e chame `s.NewWorld` ao terminar: ele aceita qualquer goroutine.
- Mapa caro de gerar: grave com `w.SaveMCA(pasta)` e carregue nas próximas vezes (`guilan-mapas-anvil`).
- Teste sem servidor: `w.Block(pos)`, `w.Raycast` e `w.Collides` funcionam direto sobre o `world.World`.

```go
func TestMapaTemChaoNosNascimentos(t *testing.T) {
	w, pontos := arquipelago(1, 8)
	for _, p := range pontos {
		if _, ok := w.Raycast(p.Vec3, protocol.Vec3{Y: -1}, 2); !ok {
			t.Errorf("sem chão em %v", p)
		}
	}
}
```
