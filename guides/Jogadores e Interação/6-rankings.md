# 6. Rankings e formatação

`guilan/ranking` ordena pontuações e as mostra em um texto flutuante que todas as versões de cliente enxergam.

## Formatar

| Função | Exemplo |
|---|---|
| `format.Short(1500)` | `1.5K` |
| `format.Clock(65*time.Second)` | `1:05` |
| `format.Span(255*time.Minute)` | `4h15` |

## Placar flutuante

`Top` devolve os melhores com pontuação acima de zero; `Lines` monta título e linhas numeradas, completando com `-`. Os métodos de `Board` rodam na goroutine do mundo.

```go
type abates struct {
	mu    sync.Mutex
	total map[string]int64
}

func (a *abates) somar(nick string, n int64) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.total[nick] += n
}

func (a *abates) linhas() []protocol.Text {
	a.mu.Lock()
	entradas := make([]ranking.Entry, 0, len(a.total))
	for nick, v := range a.total {
		entradas = append(entradas, ranking.Entry{Name: nick, Score: v})
	}
	a.mu.Unlock()
	return ranking.Lines(protocol.C("gold", "TOP ABATES"), ranking.Top(entradas, 10), 10, format.Short)
}
```

## Juntando

```go
func setupRankings(s *server.Server) error {
	w, err := s.NewWorld("spawn", world.NewFlat(32, 64))
	if err != nil {
		return err
	}
	a := &abates{total: map[string]int64{}}
	quadro := ranking.NewBoard(w, protocol.Vec3{X: 0.5, Y: 68, Z: 6.5}, a.linhas()...)
	w.Every(5*server.TickRate, func() { quadro.Set(a.linhas()...) })
	s.Commands.Register(server.Command{Name: "pontuar", Run: func(c *server.CommandContext) {
		if c.Player != nil {
			a.somar(c.Player.Name(), 100)
		}
	}})
	return nil
}
```

Aqui os pontos somem ao reiniciar; para guardá-los, veja [Salvando dados](../Contas%20e%20Seguran%C3%A7a/2-salvando-dados.md).
