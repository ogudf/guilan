# 8. Lojas de villager

A janela de troca do jogo, em qualquer entidade e em todas as versões. Precisa de `Config.Containers: true`. Para loja com saldo virtual, um [menu](3-itens-e-menus.md#menus) serve melhor.

O gerente (`h.Containers`) **não existe dentro do `Setup`**: monte a loja depois de `Start`, como aqui, ou num [plugin](../Iniciando%20um%20Servidor/5-plugins.md).

```go
func iniciarComLoja(addr string) (*guilan.Host, error) {
	h, err := guilan.Start(guilan.Config{Addr: addr, Containers: true, Setup: func(s *server.Server) error {
		_, err := s.NewWorld("spawn", world.NewFlat(32, 64))
		return err
	}})
	if err != nil {
		return nil, err
	}
	w := h.Server.DefaultWorld()
	w.Post(func() { padeiro(h.Containers, w, protocol.At(4.5, 65, 4.5)) })
	return h, nil
}

func padeiro(m *containers.Manager, w *server.World, em protocol.Location) *server.Merchant {
	item := func(nome string, n int) protocol.ItemStack { return protocol.Stack(mcdata.ItemID(nome), n) }
	loja := server.NewMerchant(protocol.T("Padeiro"),
		server.Trade{Buy: item(data.ItemEmerald, 1), Sell: item(data.ItemBread, 6), MaxUses: 12, XP: 2},
		server.Trade{Buy: item(data.ItemEmerald, 3), Buy2: item(data.ItemEgg, 1), Sell: item(data.ItemCake, 1)},
	)
	v := server.NewEntity(data.EntityVillager, em)
	v.Invulnerable = true
	v.SetCustomName(protocol.C("green", "Padeiro"), true)
	w.Spawn(v)
	m.BindMerchant(v, loja) // clique direito abre

	// Estoque renovado a cada 10 minutos.
	w.Every(10*60*server.TickRate, loja.Restock)

	// Oferta só para quem é admin, só nesta abertura.
	loja.OnOpen.Add(func(e *server.MerchantEvent) bool {
		if e.Player.Op() {
			e.Merchant = e.Merchant.Clone()
			e.Merchant.Add(server.Trade{Buy: item(data.ItemEmerald, 1), Sell: item(data.ItemGoldenApple, 1)})
		}
		return true
	})
	// Cada troca: dá para recusar (false) ou mudar Paid, Result e Reward.
	loja.OnTrade.Add(func(e *server.TradeEvent) bool {
		e.Reward += 1
		w.Server().Log().Info("troca", "nick", e.Player.Name(), "oferta", e.Index)
		return true
	})
	return loja
}
```

## Uma oferta

| Campo de `server.Trade` | Significado |
|---|---|
| `Buy`, `Buy2` | o que o jogador paga (`Buy2` é opcional) |
| `Sell` | o que recebe |
| `MaxUses`, `Uses` | estoque e quanto já saiu; `MaxUses` 0 é sem limite |
| `XP`, `Reward` | experiência do villager e do jogador |

Custo que é só item e quantidade aceita qualquer pilha **sem `Tag`**. Com nome, encantamento ou etiqueta, só pilhas iguais: uma moeda própria com `Tag` funciona.

## Regras

- `BindMerchant` ocupa o `OnInteract` da entidade. Sem entidade, abra com `m.OpenMerchant(p, loja, nil)`.
- Um `Merchant` pertence a **um mundo**. Para a mesma loja em vários, use `loja.Clone()` em cada um.
- Mudou os campos na mão? Chame `loja.Changed()`. `Add`, `Remove` e `Restock` já avisam.
- Com `Clone` na abertura, os usos ficam na cópia e somem ao fechar.
- Nada é salvo. Grave os usos em `Hooks.Traded` se o estoque precisa sobreviver a um reinício.
- O cliente do snapshot 22w13oneblockatatime não tem essa janela.

Para todas as lojas de uma vez há `MerchantOpen`, `MerchantClose`, `TradeSelect`, `Trade` e `Traded` em `s.Hooks`. Ver [containers](../../containers/README.md#troca-com-villagers).
