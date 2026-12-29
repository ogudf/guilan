# 3. Monitoramento

## Foto do servidor

`Snapshot` pode ser chamado de qualquer goroutine e nunca trava o jogo.

```go
func resumo(s *server.Server) string {
	f := s.Snapshot()
	return fmt.Sprintf("tps=%.1f jogadores=%d mundos=%d memoria=%dMB goroutines=%d no ar há %s",
		f.TPS, len(f.Players), len(f.Worlds), f.HeapBytes>>20, f.Goroutines, format.Span(f.Uptime))
}
```

`TPS` é o do mundo mais lento; abaixo de 20, algo está bloqueando um tick. `p.SetInfo("rank", "vip")` põe um rótulo seu no jogador, visível na foto.

## Endpoint HTTP

```go
func painel(s *server.Server, addr string) *http.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /status", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintln(w, resumo(s))
	})
	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("painel", "err", err)
		}
	}()
	return srv
}
```

Deixe em `127.0.0.1` ou proteja: não há autenticação.

## Falhas e alertas

```go
func vigiar(s *server.Server) {
	s.Hooks.WorldPanic = append(s.Hooks.WorldPanic, func(w *server.World, causa any) {
		slog.Error("panic no mundo", "mundo", w.Name(), "causa", causa)
	})
	s.Every(30*server.TickRate, func() {
		if tps := s.Snapshot().TPS; tps < 18 {
			slog.Warn("servidor lento", "tps", tps)
		}
	})
}
```

Para acompanhar chat, entradas e saídas, use `s.Subscribe` ([Comandos e eventos](../Jogadores%20e%20Intera%C3%A7%C3%A3o/2-comandos-e-eventos.md)).

## Juntando

```go
func setupMonitoramento(s *server.Server) error {
	_, err := s.NewWorld("spawn", world.NewFlat(16, 64))
	vigiar(s)
	painel(s, "127.0.0.1:8080")
	s.Commands.Register(server.Command{Name: "status", OpOnly: true, Run: func(c *server.CommandContext) {
		c.Reply(protocol.T(resumo(c.Server)))
	}})
	return err
}
```
