# 3. Itens, inventário e menus

## ItemStack

`items.New` monta um item por partes:

```go
func espadaLendaria() protocol.ItemStack {
	return items.New(data.ItemDiamondSword).
		Name(protocol.C("light_purple", "Lâmina do Alvorecer")).
		Lore(protocol.C("gray", "Forjada ontem.")).
		Enchant(data.EnchantSharpness, 3).
		Enchant(data.EnchantFireAspect, 1).
		Unbreakable().
		Tag("lendaria"). // etiqueta sua, invisível ao jogador
		Stack()
}

// O mesmo direto nos campos.
func armaduraTingida() protocol.ItemStack {
	cor := int32(0xff3030)
	it := protocol.Stack(mcdata.ItemID(data.ItemLeatherChestplate), 1)
	it.Color = &cor
	return it
}
```

- O zero de `ItemStack` é um slot vazio (`it.Empty()`), e `Count` não passa de 64.
- Reconheça itens especiais por `Tag`, nunca pelo nome.
- `mcdata.ItemID` entra em pânico com nome desconhecido. Para nomes digitados, use `items.Lookup(nome, n)`.
- Para gravar no banco, `items.Save` e `items.Load`: os IDs numéricos mudam entre versões do motor.

## Inventário

Slots: `SlotHelmet`..`SlotBoots` (5 a 8), `SlotMain` (9 a 35), `SlotHotbar` (36 a 44), `SlotOffhand` (45).

```go
func kit(p *server.Player) {
	inv := p.Inventory()
	inv.Clear()
	inv.Set(server.SlotHotbar, espadaLendaria())
	inv.Set(server.SlotChestplate, armaduraTingida())
	sobra := inv.Add(protocol.Stack(mcdata.ItemID(data.ItemCookedBeef), 16))
	if !sobra.Empty() {
		p.Message(protocol.T("Inventário cheio."))
	}
	inv.SetHeld(0)
}

// Cobra n esmeraldas; false não tira nada.
func cobrar(p *server.Player, n int) bool {
	id := mcdata.ItemID(data.ItemEmerald)
	return p.Inventory().Take(n, func(it protocol.ItemStack) bool { return it.ID == id && it.Tag == "" })
}
```

`Get` devolve uma cópia: depois de mudá-la, devolva com `Set`.

## Menus

Um menu é um baú cujos itens são botões; nada pode ser retirado. `menu.Attach`, chamado uma vez no `Setup`, cuida de cliques, fechamento e troca de mundo. `Build` roda ao abrir e após cada clique: não consulte banco nele.

```go
func lojaMenu(p *server.Player) menu.Menu {
	quantidade := 1 // estado deste menu, só deste jogador
	return menu.Menu{
		Title: protocol.T("Loja"),
		Rows:  3, // slots 0 a 26
		Build: func() map[int]menu.Button {
			return map[int]menu.Button{
				11: {Item: items.New(data.ItemArrow).Count(quantidade).Lore(protocol.C("gold", "1 esmeralda cada")).Stack(),
					OnClick: func(c menu.Click) {
						if !cobrar(p, quantidade) {
							p.Message(protocol.C("red", "Faltam esmeraldas."))
							return
						}
						p.Inventory().Add(protocol.Stack(mcdata.ItemID(data.ItemArrow), quantidade))
					}},
				13: {Item: items.New(data.ItemPaper).Count(quantidade).Name(protocol.T("Esquerdo +1, direito -1")).Stack(),
					OnClick: func(c menu.Click) {
						if c.Right {
							quantidade = max(1, quantidade-1)
						} else {
							quantidade = min(64, quantidade+1)
						}
					}},
				15: {Item: items.New(data.ItemBarrier).Name(protocol.C("red", "Fechar")).Stack(),
					OnClick: func(c menu.Click) { c.Menus.Close(c.Viewer) }},
			}
		},
	}
}

// Uma lista longa, com páginas prontas.
func catalogo(p *server.Player) menu.Menu {
	return menu.Paged(protocol.T("Lãs"), 4, func() []menu.Button {
		var bs []menu.Button
		for _, nome := range data.Items {
			if strings.HasSuffix(nome, "_wool") {
				it := protocol.Stack(mcdata.ItemID(nome), 1)
				bs = append(bs, menu.Button{Item: it, OnClick: func(menu.Click) { p.Inventory().Add(it) }})
			}
		}
		return bs
	}, nil) // ou a função que devolve o menu anterior
}
```

- `c.Menus.Open(c.Viewer, outro)` troca de menu dentro do clique; `hub.Refresh(p)` redesenha por fora.
- Botão sem `OnClick` é decoração. O slot é `linha*9 + coluna`, ambas a partir de zero.
- O hub só pode ser usado na goroutine do mundo do jogador.

## Baús, fornalhas e funis

Basta `Config.Containers: true`, que traz também bancada e mesas de trabalho. O conteúdo fica **em memória** e se perde ao reiniciar. Para ler o de um baú (`h.Containers` é o gerente, que só existe depois de `Start`; o que `Slots` devolve pode ser alterado para encher o baú):

```go
func contarNoBau(m *containers.Manager, w *server.World, pos protocol.BlockPos) int {
	n := 0
	for _, it := range m.Slots(w, pos) { // goroutine do mundo
		if !it.Empty() {
			n += int(it.Count)
		}
	}
	return n
}
```

A janela de troca do jogo está em [Lojas de villager](8-lojas-de-villager.md).

## Itens no chão

Com `Config.Drops: true`, blocos quebrados e itens largados caem, se juntam, são recolhidos e somem em 5 minutos. Jogadores só quebram blocos com `Config.NoBuild: true` ([Construção](../Mundos%20e%20Constru%C3%A7%C3%A3o/2-construcao.md)). Para soltar um você mesmo (`h.Drops`):

```go
func chover(d *drops.Manager, w *server.World, em protocol.Vec3) {
	d.Drop(w, em, protocol.Stack(mcdata.ItemID(data.ItemEmerald), 3))
	d.Toss(w, em, protocol.Vec3{Y: 0.5}, protocol.Stack(mcdata.ItemID(data.ItemDiamond), 1), server.TickRate)
}
```

`drops.Loot(estado, ferramenta)` diz o que um bloco solta; `drops.Stack(entidade)`, o que um item no chão contém. Largar com Q vem cancelado; libere com `e.Cancelled = false` em `Hooks.Item`: os drops agem depois de todos os ganchos.

## Juntando

```go
func setupItensMenus(s *server.Server) error {
	if _, err := s.NewWorld("spawn", world.NewFlat(32, 64)); err != nil {
		return err
	}
	tablist.Attach(s, tablist.Options{})
	hub := menu.Attach(s)
	s.Commands.Register(server.Command{Name: "kit", PlayerOnly: true, Run: func(c *server.CommandContext) {
		kit(c.Player)
		c.Player.Inventory().Add(protocol.Stack(mcdata.ItemID(data.ItemEmerald), 32))
	}})
	s.Commands.Register(server.Command{Name: "loja", PlayerOnly: true, Run: func(c *server.CommandContext) {
		hub.Open(c.Player, lojaMenu(c.Player))
	}})
	s.Commands.Register(server.Command{Name: "las", PlayerOnly: true, Run: func(c *server.CommandContext) {
		hub.Open(c.Player, catalogo(c.Player))
	}})
	return nil
}
```
