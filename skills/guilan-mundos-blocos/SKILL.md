---
name: guilan-mundos-blocos
description: Criar mundos, ler e trocar blocos, raycast, colisão e um mundo por partida no motor Guilan. Use ao mexer com blocos, estados e propriedades (escadas, portas), descobrir para onde o jogador olha ou abrir e fechar arenas.
---

# Mundos e blocos

Dois tipos diferentes:

- `world.World`: só os blocos. Dados puros, sem goroutine.
- `server.World`: o mundo em execução, com jogadores e entidades. `s.NewWorld(nome, blocos)` cria um a partir do outro e fica dono dos blocos.

Altura fixa: **y de 0 a 255**. Um nome sem `:` ganha o prefixo `guilan:`, então `w.Name()` de `"arena"` é `"guilan:arena"`. Compare ponteiros (`w == arena`) em vez de nomes.

## Blocos

Um bloco é um `uint16` (estado), obtido por nome. Use as constantes de `data`: nome errado vira erro de compilação.

```go
func arenaDePedra() *world.World {
	w := world.New()
	w.Fill(protocol.BlockPos{X: -15, Y: 63, Z: -15}, protocol.BlockPos{X: 15, Y: 63, Z: 15}, mcdata.State(data.BlockStoneBricks))
	w.SetBlock(protocol.BlockPos{Y: 64, Z: 5}, mcdata.StateWith(data.BlockOakStairs, data.PropFacing, data.ValueNorth))
	w.Spawn = protocol.At(0.5, 64, 0.5) // centro do bloco, pés no topo do piso
	return w
}

// Nome digitado por alguém: nunca State, que entra em pânico.
func blocoDoUsuario(spec string) (uint16, error) {
	return mcdata.ParseSpec(spec) // "stone" ou "oak_stairs[facing=east,half=top]"
}

func mexer(w *server.World) { // goroutine do mundo
	p := protocol.BlockPos{X: 3, Y: 64, Z: 3}
	antes := w.Block(p)
	w.SetBlock(p, mcdata.State(data.BlockGoldBlock)) // enviado no fim do tick
	w.After(3*server.TickRate, func() {
		w.BreakEffect(p, w.Block(p), nil) // partículas e som
		w.SetBlock(p, antes)
	})
}

func ehOuro(w *server.World, p protocol.BlockPos) bool {
	// Por nome, para ignorar propriedades como direção.
	return mcdata.BlockName(w.Block(p)) == data.BlockGoldBlock
}
```

Para gravar blocos em arquivo use `mcdata.Spec(estado)`, nunca o número: ele muda entre versões do motor.

## Para onde o jogador olha

```go
func olhando(p *server.Player) (protocol.BlockPos, bool) {
	hit, ok := p.World().Blocks.Raycast(p.Eye(), p.Location().Direction(), 20)
	return hit.Pos, ok // hit.Face, hit.Point e hit.Distance também
}
```

`w.Blocks.Collides(world.Box(pos, 0.6, 1.8))` diz se um jogador caberia ali. Use antes de teleportar a um ponto sorteado.

## Um mundo por partida

Monte o modelo uma vez, **nunca o altere** e abra cópias. `Clone` é barato: seções só são copiadas quando mudam.

```go
var modelo = arenaDePedra()

func novaPartida(s *server.Server, id int) (*server.World, error) {
	return s.NewWorld("partida"+strconv.Itoa(id), modelo.Clone()) // nomes únicos
}

func encerrar(s *server.Server, w *server.World) {
	s.RemoveWorld(w) // quem está dentro volta ao mundo padrão, que não pode ser removido
}

func setup(s *server.Server) error {
	w, err := s.NewWorld("lobby", modelo.Clone())
	if err != nil {
		return err
	}
	w.Rules.Protected = true // ninguém quebra nem coloca, nem em criativo
	w.TrackRange = 48        // entidades só até 48 blocos; ajuda em saguões cheios
	s.Commands.Register(server.Command{Name: "nova", PlayerOnly: true, Run: func(c *server.CommandContext) {
		arena, err := novaPartida(s, int(time.Now().Unix()))
		if err != nil {
			c.Reply(protocol.C("red", err.Error()))
			return
		}
		c.Player.Teleport(arena, arena.Blocks.Spawn)
	}})
	return nil
}
```

Descarte o que guardou sobre o mundo em `Hooks.WorldRemoved`.

## Erros comuns

- Alterar `w.Blocks` de um mundo em execução fora da goroutine dele.
- Usar `w.Blocks.SetBlock` com o servidor rodando: prefira `w.SetBlock`, que avisa redstone e jogadores.
- Passar o mesmo `*world.World` a dois `NewWorld`: sempre `Clone()`.
- `Manual = true` desliga toda a replicação. Só para quem escreve o próprio motor de partida.
- Jogadores não conseguem quebrar nem colocar: é o padrão. Veja a seção do `/build` em `guilan-construcao`.
- Propriedade que o bloco não tem é ignorada **sem erro** por `StateWith` e `With`.
