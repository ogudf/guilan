# 10. NPCs e bots

| | `server.NewMannequin` | `s.AddVirtualPlayer` |
|---|---|---|
| Para quê | atendente parado | adversário que anda e luta |
| Conta como online, aparece no tab | não | sim |
| Hooks de jogador, inventário | não | sim |
| Custo | baixo | o de um jogador |

## NPC clicável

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

func setupNPCs(s *server.Server) error {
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

`OnClick` vale para os dois botões e roda uma vez por clique. Outra aparência: `server.NewEntity(data.EntityVillager, loc)` com o mesmo `OnClick`. Para vender, abra um [menu](3-itens-e-menus.md#menus) ou uma [loja de villager](8-lojas-de-villager.md).

### Com a skin de um nick

A busca bloqueia, então roda fora do tick:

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

## Bot

Você o controla com `Input`, mandando os pacotes que um cliente mandaria.

```go
func setupBots(s *server.Server) error {
	w, err := s.NewWorld("treino", world.NewFlat(32, 64))
	if err != nil {
		return err
	}
	tablist.Attach(s, tablist.Options{})
	s.Hooks.PreJoin.Add(server.Pass(func(e *server.JoinEvent) { e.GameMode = protocol.Survival }))
	combat.Attach(s, combat.Options{Died: func(v *server.Entity, _ *server.Player, _ map[protocol.UUID]float64) {
		if p := v.Player(); p != nil {
			p.SetHealth(p.MaxHealth())
			p.Teleport(nil, w.Blocks.Spawn)
		}
	}})
	s.Commands.Register(server.Command{Name: "bot", OpOnly: true, Run: func(c *server.CommandContext) {
		bot, err := s.AddVirtualPlayer("Treino", nil, w, protocol.At(8.5, 65, 8.5), protocol.Survival)
		if err != nil { // nick em uso, servidor cheio...
			c.Reply(protocol.C("red", err.Error()))
			return
		}
		bot.Do(func() { cerebro(bot) })
	}})
	s.Commands.Register(server.Command{Name: "tirarbot", OpOnly: true, Run: func(*server.CommandContext) {
		if p := s.Player("Treino"); p != nil && p.Virtual() {
			p.Kick(protocol.T("Fim do treino."))
		}
	}})
	return nil
}

// Persegue e bate. Roda na goroutine do mundo do bot.
func cerebro(bot *server.Player) {
	bot.Inventory().Set(server.SlotHotbar, protocol.Stack(mcdata.ItemID(data.ItemStoneSword), 1))
	var passo func()
	passo = func() {
		bot.After(1, passo) // para sozinho se ele sair do mundo
		aqui := bot.Location()
		alvo := bot.World().Nearest(aqui.Vec3, 16, func(e *server.Entity) bool {
			p := e.Player()
			return p != nil && p != bot && p.GameMode() == protocol.Survival
		})
		if alvo == nil {
			return
		}
		rumo := alvo.Eye().Sub(bot.Eye())
		plano := math.Hypot(rumo.X, rumo.Z)
		passada := &protocol.PlayerMove{Pos: aqui.Vec3, OnGround: true, HasPos: true, HasRot: true,
			Yaw:   float32(math.Atan2(-rumo.X, rumo.Z) * 180 / math.Pi),
			Pitch: float32(-math.Atan2(rumo.Y, plano) * 180 / math.Pi)}
		if plano > 2.5 {
			passada.Pos.X += rumo.X / plano * 0.2
			passada.Pos.Z += rumo.Z / plano * 0.2
		}
		bot.Input(passada) // vale como o movimento de um cliente
		if plano > 2.5 {
			return
		}
		if bot.Cooldown("golpe", 15) {
			bot.Input(&protocol.ArmSwing{Hand: protocol.MainHand})
			bot.Input(&protocol.UseEntity{Target: alvo.EntityID(), Action: protocol.UseAttack})
		}
	}
	passo()
}
```

- Bots entram em `s.Players()`: filtre com `p.Virtual()` em rankings, vagas e banco.
- `Hooks.Join` roda para eles, `PreJoin` não.
- Gravidade e empurrões não são simulados: quem move o bot é o seu código.
- Reserve o nick em `server.Options.ReservedNames`, para ninguém entrar com ele.

Para testar o servidor pela rede, use [`testbot`](../Testes%20e%20Protocolo/1-testes.md).
