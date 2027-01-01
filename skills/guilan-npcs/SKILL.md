---
name: guilan-npcs
description: NPCs clicáveis com skin de jogador ou de villager, para abrir loja, teleportar ou conversar, no motor Guilan. Use ao criar atendentes de lobby, seletores de jogo ou personagens de missão.
---

# NPCs

Um manequim parece um jogador, mas não conta como online nem aparece no tab.

```go
func npc(w *server.World, em protocol.Location, nome string, skin []protocol.Property, clique func(*server.Player)) *server.Entity {
	e := server.NewMannequin(em, nome, skin) // nil = skin padrão
	e.Invulnerable = true
	e.OnClick = func(ev *server.InteractEvent) { clique(ev.Player) } // qualquer botão, uma vez por clique
	// Olha para quem chega perto.
	e.Tick = func(e *server.Entity) {
		if e.Age()%4 != 0 {
			return
		}
		if p := e.World().NearestPlayer(e.Location().Vec3, 6); p != nil {
			e.LookAt(p.Eye())
		}
	}
	return w.Spawn(e)
}

func setup(s *server.Server) error {
	lobby, err := s.NewWorld("lobby", world.NewFlat(32, 64))
	if err != nil {
		return err
	}
	arena, err := s.NewWorld("arena", world.NewFlat(32, 64))
	if err != nil {
		return err
	}
	tablist.Attach(s, tablist.Options{})

	npc(lobby, protocol.At(0.5, 65, 8.5), "Arena", nil, func(p *server.Player) {
		p.Teleport(arena, arena.Blocks.Spawn)
	})

	falas := []string{"Olá, viajante!", "A arena fica ali na frente.", "Boa sorte!"}
	npc(lobby, protocol.At(4.5, 65, 8.5), "Guia", nil, func(p *server.Player) {
		type chave struct{}
		n, _ := p.Value(chave{}).(int)
		p.Message(protocol.Join(protocol.C("yellow", "Guia: "), protocol.T(falas[n%len(falas)])))
		p.SetValue(chave{}, n+1)
	})
	return nil
}
```

## Skin de um nick

Busque fora do tick e crie o NPC quando chegar:

```go
func npcFamoso(s *server.Server, w *server.World, nick string, em protocol.Location) {
	mojang := auth.NewMojang(auth.MojangConfig{})
	s.After(1, func() {
		s.Async(func(ctx context.Context) {
			skin, err := mojang.Textures(ctx, nick)
			if err != nil {
				s.Log().Warn("skin do NPC", "nick", nick, "err", err) // segue com a padrão
			}
			w.Post(func() { npc(w, em, nick, skin, func(*server.Player) {}) })
		})
	})
}
```

## Cuidados

- `OnInteract` dispara uma vez por mão e `OnAttack` só no botão esquerdo. Para clique use `OnClick`.
- Para virar loja com a janela de trocas: `guilan-villagers`. Para menu de baú: `hub.Open(p, ...)` no clique (`guilan-menus`).
- NPC com outra aparência: `server.NewEntity(data.EntityVillager, loc)` com o mesmo `OnClick`.
- Texto extra acima: um `server.NewHologram` uns 2,3 blocos acima dos pés.
- Precisa que ele lute, ande ou conte como jogador? `guilan-bots`.
