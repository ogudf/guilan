---
name: guilan-hologramas-rankings
description: Textos flutuantes e quadros de ranking (top 10) em mundos Guilan. Use ao mostrar informação fixa no lobby, rótulos sobre NPCs, contadores ou placares de melhores jogadores.
---

# Hologramas e rankings

```go
type placar struct { // vários mundos pontuam: precisa de mutex
	mu    sync.Mutex
	total map[string]int64
}

func (a *placar) somar(nick string, n int64) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.total[nick] += n
}

func (a *placar) linhas() []protocol.Text {
	a.mu.Lock()
	todos := make([]ranking.Entry, 0, len(a.total))
	for nick, v := range a.total {
		todos = append(todos, ranking.Entry{Name: nick, Score: v})
	}
	a.mu.Unlock()
	return ranking.Lines(protocol.C("gold", "TOP ABATES"), ranking.Top(todos, 10), 10, format.Short)
}

func setup(s *server.Server) error {
	w, err := s.NewWorld("spawn", world.NewFlat(32, 64))
	if err != nil {
		return err
	}
	// Uma linha de texto.
	h := w.Spawn(server.NewHologram(protocol.Vec3{X: 2.5, Y: 67, Z: 2.5}, protocol.C("aqua", "Loja")))
	w.Every(server.TickRate, func() {
		h.SetText(protocol.T("Online: " + strconv.Itoa(len(s.Players()))))
	})

	// Várias linhas.
	a := &placar{total: map[string]int64{}}
	quadro := ranking.NewBoard(w, protocol.Vec3{X: 0.5, Y: 69, Z: 6.5}, a.linhas()...)
	w.Every(5*server.TickRate, func() { quadro.Set(a.linhas()...) })

	s.Commands.Register(server.Command{Name: "pontuar", PlayerOnly: true, Run: func(c *server.CommandContext) {
		a.somar(c.Player.Name(), 100)
	}})
	return nil
}
```

`ranking.Top` ignora pontuação zero. `Lines` numera e completa as vagas com `-`.

## Esconder de alguns

```go
func soParaVIP(h *server.Entity, vip func(*server.Player) bool) { h.VisibleTo = vip }
```

Ou `h.Hide(p)` e `h.Show(p)` para um jogador de cada vez.

## Cuidados

- Um holograma tem uma linha só. Para várias, `ranking.NewBoard`.
- Os métodos rodam na goroutine do mundo do quadro. De outro lugar: `w.Post(func() { quadro.Set(...) })`.
- Ranking vindo do banco: consulte em `s.Async` a cada minuto e publique com `w.Post`. Nunca consulte no timer do mundo.
- Os pontos do exemplo somem ao reiniciar (`guilan-salvar-dados`).
- Cada linha é uma entidade do mundo: uma limpeza geral com `w.Entities()` a apaga junto. Filtre pelo tipo ou por `e.Value`.
- Na 1.7 hologramas não aparecem direito.
