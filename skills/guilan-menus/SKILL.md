---
name: guilan-menus
description: Menus em janela de baú (GUI) no motor Guilan, com botões, páginas, confirmação e loja. Use ao criar seletor de jogos, loja, configurações, escolha de kit ou qualquer interface clicável.
---

# Menus

`menu.Attach(s)` cuida de cliques, fechamento e troca de mundo. Os itens são botões: nada pode ser retirado. `Build` roda ao abrir e após **cada clique**, então o menu sempre mostra o estado atual.

```go
func setup(s *server.Server) error {
	if _, err := s.NewWorld("spawn", world.NewFlat(32, 64)); err != nil {
		return err
	}
	hub := menu.Attach(s) // uma vez só
	s.Commands.Register(server.Command{Name: "loja", PlayerOnly: true, Run: func(c *server.CommandContext) {
		hub.Open(c.Player, loja(c.Player))
	}})
	s.Commands.Register(server.Command{Name: "blocos", PlayerOnly: true, Run: func(c *server.CommandContext) {
		hub.Open(c.Player, catalogo(c.Player))
	}})
	// Bússola abre a loja.
	s.Hooks.Use.Add(server.Pass(func(e *server.UseEvent) {
		if e.Hand == protocol.MainHand && e.Item.ID == mcdata.ItemID(data.ItemCompass) {
			e.Cancelled = true
			hub.Open(e.Player, loja(e.Player))
		}
	}))
	return nil
}

func loja(p *server.Player) menu.Menu {
	n := 1 // estado deste menu, só deste jogador
	return menu.Menu{
		Title: protocol.T("Loja"),
		Rows:  3, // slots 0 a 26
		Build: func() map[int]menu.Button {
			preco := n * 2
			return map[int]menu.Button{
				11: {
					Item: items.New(data.ItemArrow).Count(n).Lore(protocol.C("gold", fmt.Sprintf("%d níveis", preco))).Stack(),
					OnClick: func(c menu.Click) {
						c.Menus.Open(c.Viewer, confirmar(p, n, preco))
					},
				},
				13: {
					Item: items.New(data.ItemPaper).Name(protocol.T("Quantidade: " + strconv.Itoa(n))).
						Lore(protocol.C("gray", "Esquerdo +1, direito -1")).Stack(),
					OnClick: func(c menu.Click) { // o menu se redesenha sozinho depois
						if c.Right {
							n = max(1, n-1)
						} else {
							n = min(64, n+1)
						}
					},
				},
				15: {Item: items.New(data.ItemBarrier).Name(protocol.C("red", "Fechar")).Stack(),
					OnClick: func(c menu.Click) { c.Menus.Close(c.Viewer) }},
			}
		},
	}
}

func confirmar(p *server.Player, n, preco int) menu.Menu {
	return menu.Menu{Title: protocol.T("Confirmar compra?"), Rows: 1, Build: func() map[int]menu.Button {
		return map[int]menu.Button{
			3: {Item: items.New(data.ItemLimeWool).Name(protocol.C("green", "Comprar")).Stack(), OnClick: func(c menu.Click) {
				c.Menus.Close(c.Viewer)
				if _, nivel := p.Experience(); nivel < preco { // confira de novo na hora
					p.Message(protocol.C("red", "Nível insuficiente."))
					return
				}
				p.Inventory().Add(items.New(data.ItemArrow).Count(n).Stack())
			}},
			5: {Item: items.New(data.ItemRedWool).Name(protocol.C("red", "Cancelar")).Stack(), OnClick: func(c menu.Click) {
				c.Menus.Open(c.Viewer, loja(p))
			}},
		}
	}}
}

// Lista longa com páginas prontas.
func catalogo(p *server.Player) menu.Menu {
	return menu.Paged(protocol.T("Lãs"), 4, func() []menu.Button {
		var bs []menu.Button
		for _, nome := range data.Items {
			if !strings.HasSuffix(nome, "_wool") {
				continue
			}
			it := protocol.Stack(mcdata.ItemID(nome), 1)
			bs = append(bs, menu.Button{Item: it, OnClick: func(menu.Click) { p.Inventory().Add(it) }})
		}
		return bs
	}, nil) // função que devolve o menu anterior, ou nil
}
```

## Referência

- `Click.Right`, `Click.Shift`: qual clique. `Click.Viewer`, `Click.Menus`: para abrir ou fechar dentro do botão.
- `hub.Refresh(p)`: redesenha por fora, por exemplo num contador.
- Posição do slot: `linha*9 + coluna`, ambas de zero.
- Botão sem `OnClick` é decoração: preencha o fundo com vidro.

## Cuidados

- Métodos do hub só na goroutine do mundo do jogador. Depois de uma consulta, abra dentro da função devolvida a `p.Async`.
- Não consulte banco em `Build`. Carregue antes, abra depois.
- Confira saldo e espaço **no clique**, não só ao desenhar.
- Não chame `menu.NewMenus` e ligue hooks na mão: `menu.Attach` já faz isso.
- Baús de verdade são outra coisa (`guilan-baus-drops`); trocas de villager também (`guilan-villagers`).
