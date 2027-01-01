# 1. Salas, times e moderação

## Salas

`guilan/rooms` divide o jogo em mundos de lotação fixa que não se conhecem: tab, chat, entradas e saídas ficam em cada um. O jogador vai para a sala mais cheia com vaga; sala vazia é removida. Já vem com `/votekick` e `/sim`.

`rooms.Attach` cria o saguão, então deve vir **antes** de qualquer outro mundo.

```go
func setupSalas(s *server.Server) error {
	modelo := world.NewFlat(16, 64)
	salas, err := rooms.Attach(s, rooms.Options{
		Capacity: 12,
		New: func(id int) (*server.World, error) {
			w, err := s.NewWorld("sala"+strconv.Itoa(id), modelo.Clone())
			if err == nil {
				// Roda antes de alguém chegar; configure via Post.
				w.Post(func() {
					w.Every(60*server.TickRate, func() { w.Message(protocol.T("Sala " + strconv.Itoa(id))) })
				})
			}
			return w, err
		},
		Chat: func(e *server.ChatEvent) { slog.Info("chat", "de", e.Player.Name(), "texto", e.Message) },
	})
	if err != nil {
		return err
	}
	s.Commands.Register(server.Command{Name: "salas", Run: func(c *server.CommandContext) {
		c.Reply(protocol.T(strconv.Itoa(salas.Count()) + " salas abertas"))
	}})
	return nil
}
```

`salas.Together(a, b)` e `salas.Contains(w)` ajudam no resto do jogo.

## Times

Times do próprio Minecraft: cor, prefixo, nametag, colisão e fogo amigo. Golpes entre aliados chegam com `e.Cancelled` já ligado, e seu hook precisa respeitar isso.

```go
func setupTimes(s *server.Server) error {
	if _, err := s.NewWorld("arena", world.NewFlat(32, 64)); err != nil {
		return err
	}
	tablist.Attach(s, tablist.Options{})
	ts := teams.Attach(s)
	for nome, cor := range map[string]string{"vermelho": "red", "azul": "blue"} {
		err := ts.Create(nome, teams.Options{
			Color:     cor,
			Prefix:    protocol.C(cor, "["+nome+"] "),
			NameTag:   teams.NameTagHideForOtherTeams,
			Collision: teams.CollisionPushOtherTeams,
		})
		if err != nil {
			return err
		}
	}
	s.Commands.Register(server.Command{Name: "time", Help: "/time <vermelho|azul>", Run: func(c *server.CommandContext) {
		if c.Player == nil || len(c.Args) != 1 {
			return
		}
		if err := ts.Join(c.Args[0], c.Player.Name()); err != nil {
			c.Reply(protocol.C("red", err.Error()))
		}
	}})
	s.Hooks.Attack.Add(server.Pass(func(e *server.InteractEvent) {
		if t := e.Target.Player(); t != nil && !e.Cancelled {
			t.Damage(1, e.Player.Entity)
		}
	}))
	return nil
}
```

`ts.CanHurt(atacante, alvo)` serve para projéteis e explosões, que não passam por `Attack`. Os membros continuam no time depois de sair; use `ts.Leave` se não quiser. As cores dos nomes e prefixos aparecem no tab se o jogo listar os jogadores (`tablist.Attach`, abaixo, ou `rooms`).

## Moderação

Ligada por padrão; `guilan.Config.NoModeration` tira os comandos e as punições (os cargos continuam valendo). Cargos: jogador < mod < admin < console.

| Comando | Quem |
|---|---|
| `/kick`, `/banir`, `/desbanir`, `/warn`, `/mutar`, `/desmutar`, `/historico` | mods e admins |
| `/setmod` | admins |
| `/setadmin` | só o console |

Cargos e punições persistem no banco das contas; sem `Accounts`, configure um em `moderation.Config.DB`. Sem banco, valem só enquanto o processo roda (e `OPERATORS`, se você os passar).

O primeiro admin sai do terminal do servidor: `setadmin SeuNick`. Sem contas verificadas, cargo por nick não protege nada, porque qualquer um entra com o seu.

O motor descarta o chat de quem está mutado. Comandos seus que levam mensagem (`/msg`, `/r`) precisam conferir:

```go
func iniciarModerado(addr string) (*guilan.Host, error) {
	roles := moderation.New(moderation.Config{
		Operators: func() []string { return []string{"dono"} }, // admins fixos, mesmo sem banco
	})
	return guilan.Start(guilan.Config{Addr: addr, Roles: roles, Setup: func(s *server.Server) error {
		if _, err := s.NewWorld("spawn", world.NewFlat(16, 64)); err != nil {
			return err
		}
		s.Commands.Register(server.Command{Name: "equipe", Allow: roles.IsStaff, Run: func(c *server.CommandContext) {
			c.Reply(protocol.T("Você é da equipe."))
		}})
		s.Commands.Register(server.Command{Name: "msg", PlayerOnly: true, Run: func(c *server.CommandContext) {
			if _, mutado := roles.Active(moderation.KindMute, c.Player.Name()); mutado {
				c.Reply(protocol.C("red", "Você está mutado."))
				return
			}
			// ... entregar a mensagem
		}})
		return nil
	}})
}
```

Use `OpOnly` para comandos só de admins e `Allow: roles.IsStaff` para incluir mods.

Com `moderation.Config.Mute` preenchido, a regra muda: o motor só avisa e quem silencia é o jogo, em todo lugar. Deixe `nil` se não precisa mostrar o mute de outro jeito.

Para punir, revogar ou consultar o histórico pelo código, veja [Punições pelo código](../../moderation/README.md#punições-pelo-código).
