---
name: guilan-salas
description: Salas com lotação fixa e isoladas entre si num servidor Guilan (pacote rooms). Use quando o jogo precisa de várias instâncias abertas e fechadas sozinhas, com tab e chat separados, sem comando para escolher a partida.
---

# Salas

`rooms` cria um mundo por sala. Quem entra vai para a sala mais cheia com vaga; se não há, abre outra; sala vazia é removida. Tab, chat, entradas e saídas ficam dentro de cada uma. Traz `/votekick` e `/sim`.

```go
func setup(s *server.Server) error {
	modelo := world.NewFlat(16, 64)
	salas, err := rooms.Attach(s, rooms.Options{ // antes de criar qualquer mundo
		Capacity: 12,
		New: func(id int) (*server.World, error) {
			w, err := s.NewWorld("sala"+strconv.Itoa(id), modelo.Clone())
			if err != nil {
				return nil, err
			}
			w.Post(func() { // configure sempre por Post; roda antes de alguém chegar
				w.Rules.Protected = true
				w.Every(60*server.TickRate, func() {
					w.Message(protocol.T("Sala " + strconv.Itoa(id)))
				})
			})
			return w, nil
		},
		Chat: func(e *server.ChatEvent) { s.Log().Info("chat", "de", e.Player.Name(), "texto", e.Message) },
	})
	if err != nil {
		return err
	}
	s.Hooks.EnterWorld.Add(server.Pass2(func(p *server.Player, w *server.World) {
		if salas.Contains(w) {
			p.SetGameMode(protocol.Survival)
			p.Inventory().Clear()
		}
	}))
	s.Commands.Register(server.Command{Name: "salas", Run: func(c *server.CommandContext) {
		c.Reply(protocol.T(strconv.Itoa(salas.Count()) + " salas abertas"))
	}})
	return nil
}
```

## Regras

- `rooms.Attach` vem **primeiro**: cria o próprio saguão, que vira o mundo padrão.
- Não use `tablist` junto: `rooms` já cuida da lista.
- `New` é chamado com o gerente travado: não chame métodos de `salas` nem espere outra goroutine ali. Nomes de mundo únicos.
- `salas.Together(a, b)` diz se dois estão na mesma sala.
- Estado por sala: uma struct em `w.Value`, criada no `w.Post`. Solte o que guardar fora dela em `Hooks.WorldRemoved`.
- Uma partida por sala: crie a máquina de estados dentro do `Post` (`guilan-partidas`).

## Quando não usar

- Uma arena só, ou o jogador escolhe a partida: mundos comuns e um menu.
- Lobby central e vários jogos diferentes: `guilan-varios-servidores`.
