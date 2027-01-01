---
name: guilan-baus-drops
description: Baús, fornalhas, funis, bancada e itens no chão no motor Guilan (Containers e Drops). Use ao ligar baús funcionais, encher baús de loot, soltar itens, controlar o que cai de blocos ou quando o baú não abre ou o conteúdo some.
---

# Baús e itens no chão

Dois módulos desligados por padrão:

```go
func iniciar(addr string) (*guilan.Host, error) {
	h, err := guilan.Start(guilan.Config{
		Addr:       addr,
		Setup:      setup,
		Containers: true, // baús, barris, fornalhas, funis, bancada, mesas
		Drops:      true, // blocos quebrados e itens largados caem
		NoBuild:    true, // senão o /build não deixa jogadores quebrarem blocos
	})
	if err != nil {
		return nil, err
	}
	// Os gerentes só existem depois do Setup.
	h.Drops.Skip = func(estado uint16) bool { // blocos que não soltam nada
		return mcdata.BlockName(estado) == data.BlockGrassBlock
	}
	w := h.Server.DefaultWorld()
	w.Post(func() {
		encherBau(h.Containers, w, protocol.BlockPos{X: 3, Y: 65, Z: 3})
		w.Every(30*server.TickRate, func() { gerador(h.Drops, w, protocol.Vec3{X: 6.5, Y: 66, Z: 6.5}) })
	})
	return h, nil
}

func setup(s *server.Server) error {
	w, err := s.NewWorld("spawn", world.NewFlat(32, 64))
	if err != nil {
		return err
	}
	w.Blocks.SetBlock(protocol.BlockPos{X: 3, Y: 65, Z: 3}, mcdata.State(data.BlockChest))
	s.Hooks.PreJoin.Add(server.Pass(func(e *server.JoinEvent) { e.GameMode = protocol.Survival }))
	// Largar com Q chega cancelado: libere.
	s.Hooks.Item.Add(server.Pass(func(e *server.ItemEvent) {
		if e.Status == protocol.DropItem || e.Status == protocol.DropStack {
			e.Cancelled = false
		}
	}))
	return nil
}

// Slots devolve o próprio conteúdo: escreva nele antes de alguém abrir.
func encherBau(m *containers.Manager, w *server.World, pos protocol.BlockPos) {
	premios := []string{data.ItemIronSword, data.ItemBread, data.ItemArrow, data.ItemGoldenApple}
	slots := m.Slots(w, pos)
	for _, nome := range premios {
		if len(slots) > 0 && rand.IntN(2) == 0 {
			slots[rand.IntN(len(slots))] = protocol.Stack(mcdata.ItemID(nome), 1)
		}
	}
}

func gerador(d *drops.Manager, w *server.World, em protocol.Vec3) {
	n := 0
	for _, e := range w.EntitiesNear(em, 3) {
		if _, ok := drops.Stack(e); ok {
			n++
		}
	}
	if n < 5 { // não acumula para sempre
		d.Drop(w, em, protocol.Stack(mcdata.ItemID(data.ItemEmerald), 1))
	}
}

// Solta tudo o que o jogador carrega, ao morrer.
func soltarTudo(d *drops.Manager, p *server.Player) {
	for i := server.SlotHelmet; i <= server.SlotOffhand; i++ {
		if it := p.Inventory().Get(i); !it.Empty() {
			d.Drop(p.World(), p.Location().Vec3, it)
		}
	}
	p.Inventory().Clear()
}
```

## Itens no chão

- Somem em 5 minutos, se juntam e são recolhidos sozinhos.
- `d.Toss(w, pos, velocidade, item, atraso)` arremessa. `drops.Loot(estado, ferramenta)` diz o que um bloco solta.
- Em criativo, blocos quebrados não soltam.

## Cuidados

- O conteúdo dos baús fica **só em memória**: some ao reiniciar. Grave com `Slots` e `items.Save` se precisar.
- Baús de mapas `.mca` chegam vazios: encha-os no código.
- Num mundo por partida, encha os baús de cada cópia. Guarde as posições numa lista ao montar o modelo.
- **Não** chame `containers.Attach` nem `drops.Attach` se já ligou no `Config`.
- O baú não abre? `Containers` está ligado? O modo é espectador? Há um bloco sólido em cima? Um hook cancelou `Use`?
- Loja e menus com itens falsos são `guilan-menus`, não baús.
