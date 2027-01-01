# 6. Redstone

Desligada por padrão. Ligue em tudo com `server.Options{Redstone: true}` ou num mundo só com `w.Redstone = true`. Se você só quer uma porta que abre, trocar o bloco no código é mais simples.

Para jogadores montarem circuitos, use também `Config.NoBuild: true`; senão o [`/build`](2-construcao.md) recusa a colocação.

```go
func setupRedstone(s *server.Server) error {
	w, err := s.NewWorld("oficina", world.NewFlat(32, 64))
	if err != nil {
		return err
	}
	w.Redstone = true
	s.Hooks.PreJoin.Add(server.Pass(func(e *server.JoinEvent) { e.GameMode = protocol.Survival }))

	// Só admins mexem em alavancas, botões, portas e repetidores.
	s.Hooks.RedstoneUse.Add(func(e *server.RedstoneUseEvent) bool { return e.Player.Op() })

	// Bloco de ouro dá sinal 15 a um comparador.
	s.Hooks.ComparatorSignal.Add(server.Pass(func(e *server.ComparatorEvent) {
		if mcdata.BlockName(e.World.Block(e.Pos)) == data.BlockGoldBlock {
			e.Found, e.Signal = true, 15
		}
	}))

	// Pavio mais longo.
	s.Hooks.TNT.Add(server.Pass(func(e *server.TNTEvent) { e.Fuse = 6 * server.TickRate }))

	// Reagir a um circuito: a lâmpada que acende abre a partida.
	s.Hooks.Redstone.Add(server.Pass(func(e *server.RedstoneEvent) {
		if mcdata.BlockName(e.New) == data.BlockRedstoneLamp && mcdata.Property(e.New, data.PropLit) == data.ValueTrue {
			e.World.Message(protocol.T("Lâmpada acesa!"))
		}
	}))
	return nil
}
```

Pelo código, na goroutine do mundo: `w.PrimeTNT(pos)` acende uma TNT, `w.UpdateRedstone(pos)` faz os vizinhos relerem o sinal e `w.Vibrate(pos, frequência)` aciona sensores sculk.

## Eventos

| Hook | O que dá para mudar |
|---|---|
| `Redstone` | `New`; cancelar mantém `Old` |
| `Piston` | cancelar segura o pistão |
| `RedstoneUse` | cancelar recusa a mão do jogador |
| `ComparatorSignal` | `Found` e `Signal` |
| `Dispense` | cancelar e fazer do seu jeito |
| `TNT` | `Fuse`; cancelar mantém o bloco |
| `NoteBlock` | `Instrument` e `Note` |
| `BlockDrop` | `false` impede o item |

## O que depende de outros módulos

- Ejetor, liberador, fabricador, funil e leitura de baús: `Config.Containers`.
- Blocos quebrados pelo circuito virarem item: `Config.Drops`.

## Não funcionou?

1. `w.Redstone` está ligado? Mundos `Manual` não têm redstone.
2. Mundo `Protected` e modo espectador impedem acionar com a mão.
3. Um mapa carregado fica como foi salvo até algo mudar por perto.
4. Carrinhos não têm física e blocos de comando não executam nada. A lista completa está em [O que ainda difere do jogo](../../server/README.md#o-que-ainda-difere-do-jogo).
