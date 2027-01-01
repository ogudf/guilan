---
name: guilan-construcao
description: Ferramentas de construção dentro do jogo do motor Guilan (/build), estilo WorldEdit, com esquemas, mundos e regras de bloco. Use ao liberar construção para admins, usar um spawn salvo por eles, abrir portas com regras ou quando o /build atrapalha o jogo.
---

# Construção com `/build`

Vem ligada em todo servidor, **só para admins**. `/build on` guarda o inventário e entrega a hotbar de ferramentas; `/build off` devolve tudo. O resto é feito por itens e menus.

## Atenção: ele trava os blocos de todos

Sem `Editable`, **todo mundo que não é `Manual` é editável**. Num mundo editável ninguém quebra nem coloca blocos fora do modo de construção, nem em Sobrevivência, nem em Criativo, nem sendo admin, a menos que uma regra "permitir" exista. Portas e alçapões também só abrem com regra.

| O jogo | Configure |
|---|---|
| precisa de blocos livres em todo lugar | `Config.NoBuild: true` |
| blocos livres na partida, `/build` no lobby | `Editable` devolvendo `false` para os mundos de partida |
| ninguém mexe em blocos | nada: o padrão já serve |

## Virar admin

No terminal do servidor: `setadmin SeuNick`. Sem banco, vale até reiniciar. Para fixar, use `moderation.Config.Operators` (`guilan-moderacao`).

## Ajustar e usar o spawn salvo

```go
func iniciar(addr string) (*guilan.Host, error) {
	return guilan.Start(guilan.Config{
		Addr: addr,
		Build: &edit.Options{
			Dir: "dados", // mundos/ e esquemas/ ficam aqui
			// Nunca em partidas.
			Editable: func(w *server.World) bool { return !strings.HasPrefix(w.Name(), "guilan:partida") },
			// O jogador recebeu o inventário de volta: recoloque o que é do jogo.
			Left: func(p *server.Player) {
				p.Inventory().Set(server.SlotHotbar+8, protocol.Stack(mcdata.ItemID(data.ItemCompass), 1))
			},
		},
		Setup: func(s *server.Server) error {
			blocos := edit.LoadSpawn("dados", s.Log(), func() *world.World { return world.NewFlat(32, 64) })
			_, err := s.NewWorld("spawn", blocos)
			return err
		},
	})
}
```

`Config.NoBuild: true` tira tudo.

## Hotbar

| Slot | Uso |
|---|---|
| 1 varinha | esquerdo: posição 1; direito: posição 2 |
| 2 blocos e máscara | padrões como `50%stone,50%cobblestone` |
| 3 operações e formas | preencher, substituir, paredes, esfera, cilindro |
| 4 copiar e colar | girar, espelhar, empilhar |
| 5 confirmar | aplica a prévia; agachado cancela |
| 6 desfazer | agachado refaz |
| 7 esquemas e mundos | salvar, carregar, criar mundo |
| 8 regras de bloco | direito num bloco |
| 9 esconder ferramentas | para construir à mão |

Nada muda no mundo até confirmar: a prévia só existe no cliente de quem edita.

## Regras de bloco, sem código

Com a etiqueta (slot 8), um admin faz um bloco abrir porta, teleportar, mostrar mensagem, tocar som, trocar bloco ou lançar o jogador, ao clicar, pisar, quebrar ou colocar. Serve para portais e botões simples do lobby. Ficam em `dados/mundos/regras.json`.

## Cuidados

- Mudanças não salvas pelo menu **Esquemas e mundos** se perdem ao reiniciar.
- Se o seu `Hooks.Packet` devolve `false`, receba o gerente em `Config.OnBuild` e deixe passar quando `m.Passthrough(p, pk)` for verdadeiro.
- `h.Build.Building(p)` diz se alguém está construindo: não aplique regras de partida nele.
- Entidades, baús e placas não são copiados.

Manual completo, com todos os menus: `guides/CONSTRUCAO.md` no módulo.
