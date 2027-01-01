---
name: guilan-sidebar
description: Placar lateral (scoreboard, sidebar) num servidor Guilan com o pacote sidebar, sem piscar e em camadas. Use ao mostrar informações na lateral da tela, como moedas, tempo de partida e vivos.
---

# Placar lateral

`sidebar.Show` envia só as linhas que mudaram. Chame de novo para atualizar. Cada placar é uma **camada** com nome: a mais nova cobre as outras, e ao escondê-la a de baixo volta.

```go
func geral(p *server.Player) {
	_, nivel := p.Experience()
	sidebar.Show(p, "geral", protocol.C("yellow", "MEU SERVIDOR"), []protocol.Text{
		protocol.T(""),
		protocol.Join(protocol.T("Nível: "), protocol.C("green", strconv.Itoa(nivel))),
		protocol.Join(protocol.T("Ping: "), protocol.C("green", strconv.Itoa(p.Ping()))),
		protocol.T(""),
		protocol.C("gray", "meuservidor.com"),
	})
}

func partida(p *server.Player, resta time.Duration, vivos int) {
	sidebar.Show(p, "partida", protocol.C("red", "PARTIDA"), []protocol.Text{
		protocol.T("Tempo: " + format.Clock(resta)),
		protocol.T("Vivos: " + strconv.Itoa(vivos)),
	})
}

func setup(s *server.Server) error {
	w, err := s.NewWorld("spawn", world.NewFlat(32, 64))
	if err != nil {
		return err
	}
	w.Every(server.TickRate, func() { // uma vez por segundo basta
		for _, p := range w.Players() {
			geral(p)
		}
	})
	s.Commands.Register(server.Command{Name: "relogio", PlayerOnly: true, Run: func(c *server.CommandContext) {
		p := c.Player
		partida(p, time.Minute, 7)
		p.After(5*server.TickRate, func() { sidebar.Hide(p, "partida") }) // volta ao geral
	}})
	return nil
}
```

## Regras

- No máximo 15 linhas, sempre na goroutine do mundo do jogador.
- A camada **vai junto** quando ele troca de mundo. Esconda a da partida em `Hooks.LeaveWorld`:

```go
func aoSair(s *server.Server, arena *server.World) {
	s.Hooks.LeaveWorld.Add(server.Pass2(func(p *server.Player, w *server.World) {
		if w == arena {
			sidebar.Hide(p, "partida")
		}
	}))
}
```

- Linhas vazias ou repetidas são permitidas.
- Não envie `ScoreboardObjective` ou `UpdateScore` na mão junto com o pacote: os dois brigam pela mesma posição.
- Cliente 1.7 a 1.12 tem linha curta: mantenha cada uma com menos de 30 caracteres.
- `sidebar.Lines(p)` devolve o que o jogador vê, útil em testes.
- Formatos: `format.Clock` (1:05), `format.Short` (1.5K), `format.Span` (4h15).
