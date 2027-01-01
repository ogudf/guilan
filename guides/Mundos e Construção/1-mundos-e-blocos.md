# 1. Mundos e blocos

Há dois tipos: `world.World` são os blocos (dados puros); `server.World` é o mundo em execução, com jogadores e entidades. `s.NewWorld` transforma o primeiro no segundo, e os blocos passam a ser do servidor.

Altura fixa: y de 0 a 255. `world.NewFlat(raio, y)` cria um piso cujo topo é o bloco em `y`, então se anda em `y+1`. Nomes sem `:` ganham o prefixo `guilan:`.

## Construir um mapa

Blocos são `uint16` (estados), obtidos por nome em `guilan/mcdata`.

```go
func arenaDePedra() *world.World {
	w := world.New()
	piso := mcdata.State(data.BlockStoneBricks)
	w.Fill(protocol.BlockPos{X: -15, Y: 63, Z: -15}, protocol.BlockPos{X: 15, Y: 63, Z: 15}, piso)

	// Propriedades de bloco.
	w.SetBlock(protocol.BlockPos{X: 0, Y: 64, Z: 5}, mcdata.StateWith(data.BlockOakStairs, data.PropFacing, data.ValueNorth))
	w.SetBlock(protocol.BlockPos{X: 1, Y: 64, Z: 5}, mcdata.With(mcdata.State(data.BlockOakLog), data.PropAxis, data.ValueX))

	w.Spawn = protocol.At(0.5, 64, 0.5)
	return w
}
```

`mcdata.State` entra em pânico com nome desconhecido. Para texto vindo de fora use `ParseSpec`:

```go
func blocoDoUsuario(spec string) (uint16, error) {
	return mcdata.ParseSpec(spec) // "stone", "oak_stairs[facing=east,half=top]"
}
```

## Mundo em execução

```go
func mexer(w *server.World) { // goroutine do mundo
	p := protocol.BlockPos{X: 3, Y: 64, Z: 3}
	antes := w.Block(p)
	w.SetBlock(p, mcdata.State(data.BlockGoldBlock)) // os jogadores são avisados no fim do tick
	w.Sound(data.SoundBlockNoteBlockPling, p.Center(), 1, 1)
	w.After(3*server.TickRate, func() {
		w.BreakEffect(p, w.Block(p), nil) // partículas e som de quebra
		w.SetBlock(p, antes)
	})
}
```

## Raycast e colisão

```go
func olhandoPara(p *server.Player) {
	hit, ok := p.World().Blocks.Raycast(p.Eye(), p.Location().Direction(), 20)
	if !ok {
		p.Message(protocol.T("Nada à vista."))
		return
	}
	p.Message(protocol.T(fmt.Sprintf("%s em %d %d %d, a %.1f blocos",
		mcdata.BlockName(p.World().Block(hit.Pos)), hit.Pos.X, hit.Pos.Y, hit.Pos.Z, hit.Distance)))
}
```

`Blocks.Collides(world.Box(pos, largura, altura))` diz se uma caixa bate em algo sólido.

## Um mundo por partida

Monte o modelo uma vez, nunca o altere, e use uma cópia por partida. `Clone` é barato: as seções são copiadas só quando mudam.

```go
var modelo = arenaDePedra()

func novaPartida(s *server.Server, id int) (*server.World, error) {
	return s.NewWorld("partida"+strconv.Itoa(id), modelo.Clone())
}

// Quem estava nela volta ao mundo padrão.
func encerrar(s *server.Server, w *server.World) { s.RemoveWorld(w) }
```

Use `Hooks.WorldRemoved` para descartar o que guardou sobre o mundo.

## Carregar e salvar (Anvil)

```go
func carregar(s *server.Server) (*server.World, error) {
	return s.LoadWorld("mapa", "mapas/arena") // pasta de mundo ou arquivo .mca
}

func salvar(w *server.World) { // goroutine do mundo
	w.SaveMCA("mapas/arena-copia", func(err error) {
		if err != nil {
			w.Server().Log().Error("salvar mundo", "err", err)
		}
	})
}
```

Limites e perdas do formato: [MCA.md](../MCA.md). Não grave por cima de um mundo vanilla que queira manter.

## Opções do mundo

Ajuste antes do primeiro jogador chegar.

```go
func opcoes(w *server.World) {
	w.TrackRange = 48      // entidades só até 48 blocos; bom em saguões cheios
	w.LocatorBar = true    // mostra a barra localizadora (1.21.6+)
}
```

`w.Manual = true` desliga a replicação do servidor (chunks, entidades, movimento): só para quem vai escrever o próprio motor de partida, como um replay.

Hora, clima, luz, vazio e proteção ficam em `w.Rules`: veja [Ambiente](5-ambiente.md).

## Juntando

```go
func setupMundosBlocos(s *server.Server) error {
	w, err := s.NewWorld("arena", modelo.Clone())
	if err != nil {
		return err
	}
	opcoes(w)
	s.Commands.Register(server.Command{Name: "olhar", Run: func(c *server.CommandContext) {
		if c.Player != nil {
			olhandoPara(c.Player)
		}
	}})
	s.Commands.Register(server.Command{Name: "piscar", Run: func(c *server.CommandContext) {
		if c.Player != nil {
			mexer(c.Player.World())
		}
	}})
	return nil
}
```
