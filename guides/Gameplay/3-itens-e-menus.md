# 3. Itens, inventário e menus

## ItemStack

```go
func espadaLendaria() protocol.ItemStack {
	nome := protocol.C("light_purple", "Lâmina do Alvorecer")
	nome.NoItalic = true
	it := protocol.Stack(mcdata.ItemID(data.ItemDiamondSword), 1)
	it.Name = &nome
	it.Lore = []protocol.Text{protocol.C("gray", "Forjada ontem.")}
	it.Enchants = []protocol.Enchant{{ID: data.EnchantSharpness, Level: 3}, {ID: data.EnchantFireAspect, Level: 1}}
	it.Unbreakable = true
	return it
}

func armaduraTingida() protocol.ItemStack {
	cor := int32(0xff3030)
	it := protocol.Stack(mcdata.ItemID(data.ItemLeatherChestplate), 1)
	it.Color = &cor
	return it
}
```

O zero de `ItemStack` é um slot vazio (`it.Empty()`). `it.Tag` é uma etiqueta livre do servidor, útil para reconhecer itens especiais.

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
```

## Menus

Um menu é um baú cujos itens são botões; nada pode ser retirado. `Build` roda ao abrir e após cada clique. Um `menu.Menus` pertence a **uma goroutine**: crie um por mundo.

```go
func lojaMenu(p *server.Player) menu.Menu {
	quantidade := 1
	return menu.Menu{
		Title: protocol.T("Loja"),
		Rows:  3,
		Build: func() map[int]menu.Button {
			return map[int]menu.Button{
				11: {Item: protocol.Stack(mcdata.ItemID(data.ItemArrow), quantidade), OnClick: func(c menu.Click) {
					p.Inventory().Add(protocol.Stack(mcdata.ItemID(data.ItemArrow), quantidade))
				}},
				13: {Item: protocol.Stack(mcdata.ItemID(data.ItemPaper), quantidade), OnClick: func(c menu.Click) {
					if c.Right {
						quantidade = max(1, quantidade-1)
					} else {
						quantidade = min(64, quantidade+1)
					}
				}},
				15: {Item: protocol.Stack(mcdata.ItemID(data.ItemBarrier), 1), OnClick: func(c menu.Click) {
					c.Menus.Close(c.Viewer)
				}},
			}
		},
	}
}

func ligarMenus(s *server.Server, menus *menu.Menus) {
	s.Hooks.Click = append(s.Hooks.Click, func(p *server.Player, c *protocol.ClickWindow) bool {
		return menus.Click(p, c)
	})
	s.Hooks.Closed = append(s.Hooks.Closed, func(p *server.Player, janela byte) { menus.Closed(p, janela) })
	s.Hooks.LeaveWorld = append(s.Hooks.LeaveWorld, func(p *server.Player, _ *server.World) { menus.Forget(p.ID()) })
}
```

Preencha `menus.Inventory` com os 36 slots do jogador para o cliente não ver o inventário "vazio" sob o menu:

```go
func novoMenus(s *server.Server) *menu.Menus {
	m := menu.NewMenus()
	m.Inventory = func(id protocol.UUID) []protocol.ItemStack {
		for _, p := range s.Players() {
			if p.ID() == id {
				out := make([]protocol.ItemStack, 36)
				for i := range out {
					out[i] = p.Inventory().Get(server.SlotMain + i)
				}
				return out
			}
		}
		return nil
	}
	return m
}
```

## Baús, fornalhas e funis

Basta `Config.Containers: true`. O conteúdo fica **em memória** e se perde ao reiniciar. Para ler o de um baú (`h.Containers` é o gerente):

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

## Itens no chão

Com `Config.Drops: true`, blocos quebrados e itens largados caem, se juntam, são recolhidos e somem em 5 minutos. Para soltar um você mesmo (`h.Drops`):

```go
func chover(d *drops.Manager, w *server.World, em protocol.Vec3) {
	d.Drop(w, em, protocol.Stack(mcdata.ItemID(data.ItemEmerald), 3))
	d.Toss(w, em, protocol.Vec3{Y: 0.5}, protocol.Stack(mcdata.ItemID(data.ItemDiamond), 1), server.TickRate)
}
```

`drops.Loot(estado, ferramenta)` diz o que um bloco solta; `drops.Stack(entidade)`, o que um item no chão contém. Largar com Q vem cancelado; libere em `Hooks.Item` **no `Setup`**, que roda antes dos drops.

## Juntando

```go
func setupItensMenus(s *server.Server) error {
	if _, err := s.NewWorld("spawn", world.NewFlat(32, 64)); err != nil {
		return err
	}
	menus := novoMenus(s) // um só mundo, um só Menus
	ligarMenus(s, menus)
	s.Commands.Register(server.Command{Name: "kit", Run: func(c *server.CommandContext) {
		if c.Player != nil {
			kit(c.Player)
		}
	}})
	s.Commands.Register(server.Command{Name: "loja", Run: func(c *server.CommandContext) {
		if c.Player != nil {
			menus.Open(c.Player, lojaMenu(c.Player))
		}
	}})
	return nil
}
```
