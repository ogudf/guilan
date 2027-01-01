---
name: guilan-redstone
description: Redstone no motor Guilan, com ativação, eventos, TNT, pistões e limitações conhecidas. Use ao ligar redstone num mundo, controlar circuitos pelo código, acender TNT, barrar alavancas e botões ou quando um mecanismo não funciona.
---

# Redstone

Desligada por padrão. Ligue em tudo com `server.Options{Redstone: true}` ou num mundo só:

```go
func setup(s *server.Server) error {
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

## Eventos

| Hook | Mude |
|---|---|
| `Redstone` | `New`; cancelar mantém `Old` |
| `Piston` | cancelar segura o pistão |
| `RedstoneUse` | cancelar recusa a mão do jogador |
| `ComparatorSignal` | `Found`, `Signal` |
| `Dispense` | cancelar e fazer do seu jeito |
| `TNT` | `Fuse`; cancelar mantém o bloco |
| `NoteBlock` | `Instrument`, `Note` |
| `BlockDrop` | `false` impede o item |

Pelo código, na goroutine do mundo: `w.PrimeTNT(pos)`, `w.UpdateRedstone(pos)`, `w.Vibrate(pos, frequência)`.

## O que depende de outros módulos

- Ejetor, liberador, fabricador, funil e leitura de baús: `Config.Containers`.
- Blocos quebrados pelo circuito virarem item: `Config.Drops`.

## O que não funciona

- Carrinhos não têm física: trilhos motorizados não os movem.
- Blocos de comando não executam nada. Use um botão com `RedstoneUse` ou `Use` e código Go.
- Não há toca-discos nem shrieker.
- O ejetor só tem comportamento próprio para TNT, isqueiro, baldes, shulker, flechas, bolas de neve e ovos.

## Não funcionou?

1. `w.Redstone` está ligado? O mundo é `Manual`? Aí não há redstone.
2. Mundo `Protected` ou modo espectador impedem acionar com a mão.
3. Por padrão o mundo é editável pelo `/build`: jogadores não montam circuitos e portas só abrem à mão com regra. Use `Config.NoBuild: true` (`guilan-construcao`).
4. Um mapa carregado fica como foi salvo até algo mudar por perto.

Se você só quer uma porta que abre, troque o bloco no código: é mais simples que ligar redstone.
