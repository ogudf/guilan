---
name: guilan-times
description: Times com cor, prefixo, nametag, colisão e fogo amigo no motor Guilan (pacote teams). Use em jogos de equipe, para colorir nomes, dar prefixo de cargo sobre a cabeça ou impedir dano entre aliados.
---

# Times

```go
func setup(s *server.Server) error {
	w, err := s.NewWorld("arena", world.NewFlat(32, 64))
	if err != nil {
		return err
	}
	tablist.Attach(s, tablist.Options{})
	ts := teams.Attach(s)
	for nome, cor := range map[string]string{"vermelho": "red", "azul": "blue"} {
		if err := ts.Create(nome, teams.Options{
			Color:     cor,
			Prefix:    protocol.C(cor, "["+nome+"] "),
			NameTag:   teams.NameTagHideForOtherTeams,
			Collision: teams.CollisionPushOtherTeams,
		}); err != nil {
			return err
		}
	}
	combat.Attach(s, combat.Options{
		// Cobre projéteis e explosões, que não passam por Hooks.Attack.
		CanHurt: func(a, v *server.Entity) bool {
			pa, pv := a.Player(), v.Player()
			return pa == nil || pv == nil || ts.CanHurt(pa.Name(), pv.Name())
		},
		Died: func(v *server.Entity, _ *server.Player, _ map[protocol.UUID]float64) {
			if p := v.Player(); p != nil {
				p.SetHealth(p.MaxHealth())
				p.Teleport(nil, w.Blocks.Spawn)
			}
		},
	})
	s.Commands.Register(server.Command{Name: "dividir", OpOnly: true, Run: func(c *server.CommandContext) {
		w.Post(func() { dividir(ts, w.Players(), "vermelho", "azul") })
	}})
	s.Commands.Register(server.Command{Name: "time", Help: "/time <mensagem>", PlayerOnly: true, Run: func(c *server.CommandContext) {
		t, ok := ts.Of(c.Player.Name())
		if !ok || c.Line == "" {
			c.Reply(protocol.C("red", "Você não está num time."))
			return
		}
		for _, nick := range t.Members {
			if p := s.Player(nick); p != nil { // Message é seguro em qualquer mundo
				p.Message(protocol.C(t.Options.Color, "[time] "+c.Player.Name()+": "+c.Line))
			}
		}
	}})
	s.Hooks.Quit.Add(server.Pass(func(p *server.Player) { ts.Leave(p.Name()) }))
	return nil
}

// Sorteia em partes iguais.
func dividir(ts *teams.Manager, ps []*server.Player, nomes ...string) {
	ps = slices.Clone(ps)
	rand.Shuffle(len(ps), func(i, j int) { ps[i], ps[j] = ps[j], ps[i] })
	for i, p := range ps {
		if err := ts.Join(nomes[i%len(nomes)], p.Name()); err != nil {
			p.Message(protocol.C("red", err.Error()))
		}
	}
}
```

## Regras

- Nome do time: até 16 bytes. Nick dos membros diferencia maiúsculas: use `p.Name()`.
- Um jogador está em **um** time por vez; entrar em outro tira do anterior.
- Os membros continuam no time depois de sair do servidor: daí o `Leave` em `Quit`. Omita-o se quer que voltem ao mesmo time.
- `SeeInvisible` mostra aliados invisíveis translúcidos.
- Golpe corpo a corpo entre aliados já chega cancelado em `Hooks.Attack`.
- Times são do servidor todo. Com várias partidas ao mesmo tempo, use nomes por partida (`"p7-azul"`) e `DisplayName` para o texto bonito. Apague com `ts.Remove` no fim.
- Não envie pacotes de time na mão junto com o pacote `teams`.
- Uniforme: couro tingido em `ItemStack.Color`.
