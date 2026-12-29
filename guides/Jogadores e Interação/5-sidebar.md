# 5. Sidebar em camadas

`guilan/sidebar` desenha o placar lateral e envia só as linhas que mudaram, sem piscar. Substitui o scoreboard manual do [guia Interface](3-interface.md).

Cada placar é uma camada com nome. A mais nova cobre as outras; ao escondê-la, a de baixo volta. No máximo 15 linhas, sempre na goroutine do mundo do jogador.

```go
func placarGeral(p *server.Player) {
	_, nivel := p.Experience()
	sidebar.Show(p, "geral", protocol.C("yellow", "MEU SERVIDOR"), []protocol.Text{
		protocol.T(""),
		protocol.Join(protocol.T("Nível: "), protocol.C("green", strconv.Itoa(nivel))),
		protocol.Join(protocol.T("Ping: "), protocol.C("green", strconv.Itoa(p.Ping()))),
	})
}

func placarDaPartida(p *server.Player, resta time.Duration) {
	sidebar.Show(p, "partida", protocol.C("red", "PARTIDA"), []protocol.Text{
		protocol.T("Tempo: " + format.Clock(resta)),
	})
}
```

Atualize chamando `Show` de novo. `sidebar.Hide(p, "partida")` devolve o placar geral; `sidebar.Lines(p)` diz o que o jogador vê, útil em testes.

## Juntando

```go
func setupSidebar(s *server.Server) error {
	w, err := s.NewWorld("spawn", world.NewFlat(32, 64))
	if err != nil {
		return err
	}
	w.Every(server.TickRate, func() {
		for _, p := range w.Players() {
			placarGeral(p)
		}
	})
	s.Commands.Register(server.Command{Name: "relogio", Run: func(c *server.CommandContext) {
		p := c.Player
		if p == nil {
			return
		}
		placarDaPartida(p, time.Minute)
		p.World().After(5*server.TickRate, func() { sidebar.Hide(p, "partida") })
	}})
	return nil
}
```
