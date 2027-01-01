---
name: guilan-monitoramento
description: Acompanhar TPS, jogadores, memória, falhas e eventos de um servidor Guilan, com endpoint HTTP e logs. Use ao criar painel ou ponte com Discord, investigar lag ou montar alertas.
---

# Monitoramento

`s.Snapshot()` pode ser chamado de qualquer goroutine e nunca trava o jogo.

```go
func resumo(s *server.Server) string {
	f := s.Snapshot()
	return fmt.Sprintf("tps=%.1f jogadores=%d mundos=%d memoria=%dMB goroutines=%d no ar há %s",
		f.TPS, len(f.Players), len(f.Worlds), f.HeapBytes>>20, f.Goroutines, format.Span(f.Uptime))
}

func setup(s *server.Server) error {
	if _, err := s.NewWorld("spawn", world.NewFlat(16, 64)); err != nil {
		return err
	}
	s.Commands.Register(server.Command{Name: "status", OpOnly: true, Run: func(c *server.CommandContext) {
		c.Reply(protocol.T(resumo(s)))
	}})
	// Um panic num tick é recuperado: o servidor segue, mas você precisa saber.
	s.Hooks.WorldPanic.Add(server.Pass2(func(w *server.World, causa any) {
		slog.Error("panic no mundo", "mundo", w.Name(), "causa", causa)
	}))
	s.Every(30*server.TickRate, func() {
		if f := s.Snapshot(); f.TPS < 18 {
			slog.Warn("servidor lento", "tps", f.TPS)
		}
	})
	return nil
}

// No main, depois do Start. Sem autenticação: só em 127.0.0.1.
func painel(ctx context.Context, s *server.Server, addr string) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /status", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprintln(w, resumo(s)) })
	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			slog.Error("painel", "err", err)
		}
	}()
	context.AfterFunc(ctx, func() { srv.Close() })
}

// Chat, entradas e saídas, para log ou Discord.
func ponte(ctx context.Context, s *server.Server, enviar func(string)) {
	eventos, cancelar := s.Subscribe(256)
	defer cancelar()
	for {
		select {
		case <-ctx.Done():
			return
		case e, ok := <-eventos:
			if !ok {
				return
			}
			switch e.Kind {
			case server.EventChat:
				enviar(e.Player + ": " + e.Message)
			case server.EventJoin:
				enviar(e.Player + " entrou")
			case server.EventQuit:
				enviar(e.Player + " saiu")
			}
		}
	}
}
```

`ponte` roda numa goroutine sua (`go ponte(...)`). Se `enviar` demora, eventos são descartados, mas o jogo não trava.

## TPS baixo

20 é o ideal; o número é do mundo **mais lento**. Procure, nesta ordem:

1. Banco, HTTP ou disco num hook, comando ou timer. Mova para `Async`.
2. Espera por canal ou mutex dentro do tick.
3. `Hooks.Tick` ou `Hooks.Move` com laço grande. Rode a cada N ticks.
4. Entidades ou itens acumulados: conte com `len(w.Entities())`.
5. Partículas demais por tick.
6. CPU da máquina esgotada.

Com `net/http/pprof` no painel local:

```sh
go tool pprof -top http://127.0.0.1:8080/debug/pprof/profile?seconds=20
curl -s 'http://127.0.0.1:8080/debug/pprof/goroutine?debug=2' | less   # mundo travado: veja onde
```

Memória que só cresce costuma ser hook registrado a cada partida ou mapa que não é limpo em `Hooks.WorldRemoved` e `Hooks.Quit`.

`p.SetInfo("cargo", "vip")` põe um rótulo do jogador na foto.
