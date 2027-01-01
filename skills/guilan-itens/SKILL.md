---
name: guilan-itens
description: Itens, encantamentos, etiquetas e inventário do jogador no motor Guilan. Use ao criar itens personalizados, dar ou cobrar itens, reconhecer um item especial, salvar inventário ou controlar o que pode ser largado.
---

# Itens e inventário

```go
func espadaLendaria() protocol.ItemStack {
	return items.New(data.ItemDiamondSword).
		Name(protocol.C("light_purple", "Lâmina do Alvorecer")).
		Lore(protocol.C("gray", "Forjada ontem.")).
		Enchant(data.EnchantSharpness, 3).
		Unbreakable().
		Tag("lendaria"). // sua etiqueta: é por ela que o jogo reconhece o item
		Stack()
}

func kit(p *server.Player) {
	inv := p.Inventory()
	inv.Clear()
	inv.Set(server.SlotHotbar, espadaLendaria())
	inv.Set(server.SlotChestplate, items.New(data.ItemIronChestplate).Stack())
	if sobra := inv.Add(protocol.Stack(mcdata.ItemID(data.ItemCookedBeef), 16)); !sobra.Empty() {
		p.Message(protocol.T("Inventário cheio."))
	}
	inv.SetHeld(0)
}

// Cobra n esmeraldas comuns; false não tira nada.
func cobrar(p *server.Player, n int) bool {
	esmeralda := mcdata.ItemID(data.ItemEmerald)
	return p.Inventory().Take(n, func(it protocol.ItemStack) bool { return it.ID == esmeralda && it.Tag == "" })
}

func setup(s *server.Server) error {
	if _, err := s.NewWorld("spawn", world.NewFlat(32, 64)); err != nil {
		return err
	}
	// Um item que faz algo ao clicar.
	s.Hooks.Use.Add(server.Pass(func(e *server.UseEvent) {
		if e.Hand == protocol.MainHand && !e.Repeat && e.Item.Tag == "lendaria" {
			e.Player.ActionBar(protocol.C("light_purple", "Ela brilha."))
		}
	}))
	// Largar com Q chega cancelado. Libera tudo, menos a lendária.
	s.Hooks.Item.Add(server.Pass(func(e *server.ItemEvent) {
		if e.Status == protocol.DropItem || e.Status == protocol.DropStack {
			e.Cancelled = e.Player.Inventory().HeldItem().Tag == "lendaria"
		}
	}))
	s.Commands.Register(server.Command{Name: "kit", PlayerOnly: true, Run: func(c *server.CommandContext) { kit(c.Player) }})
	s.Commands.Register(server.Command{Name: "pagar", PlayerOnly: true, Run: func(c *server.CommandContext) {
		if !cobrar(c.Player, 5) {
			c.Reply(protocol.C("red", "Faltam esmeraldas."))
		}
	}})
	return nil
}
```

O item largado só aparece no chão com `Config.Drops: true`. Sem ele, não libere o Q.

## Slots

| Constante | Posições |
|---|---|
| `SlotHelmet` a `SlotBoots` | 5 a 8 |
| `SlotMain` | 9 a 35 |
| `SlotHotbar` | 36 a 44 |
| `SlotOffhand` | 45 |

`inv.Held()` vai de 0 a 8: o slot na mão é `server.SlotHotbar + inv.Held()`.

## Regras

- `protocol.ItemStack` é um **valor**. Mudar o que `Get` devolveu não altera o inventário: devolva com `Set`.
- Reconheça itens por `Tag`, nunca por nome ou descrição: jogadores renomeiam na bigorna.
- O zero de `ItemStack` é slot vazio (`it.Empty()`). Esvaziar: `inv.Set(slot, protocol.ItemStack{})`.
- Nome digitado: `items.Lookup(nome, n)` ou `mcdata.LookupItem`. `ItemID` entra em pânico com nome errado.
- `Count` é `int8`: não passe de 64.
- Armadura de couro tingida: `cor := int32(0xff3030); it.Color = &cor`.

## Salvar

IDs numéricos mudam entre versões do motor. Grave com `items.Save` e leia com `items.Load`:

```go
func guardar(p *server.Player) []items.Saved {
	out := make([]items.Saved, 46)
	for i := server.SlotHelmet; i <= server.SlotOffhand; i++ {
		if it := p.Inventory().Get(i); !it.Empty() {
			out[i] = items.Save(it)
		}
	}
	return out
}

func devolver(p *server.Player, salvos []items.Saved) {
	for i, v := range salvos {
		if it, ok := items.Load(v); ok { // false: vazio ou item que não existe mais
			p.Inventory().Set(i, it)
		}
	}
}
```

Como persistir: `guilan-salvar-dados`.
