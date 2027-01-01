# 1. Salas, times e moderação

## Salas

`guilan/rooms` divide o jogo em mundos de lotação fixa que não se conhecem: tab, chat, entradas e saídas ficam em cada um. O jogador vai para a sala mais cheia com vaga; sala vazia é removida. Já vem com `/votekick` e `/sim`.

`rooms.Attach` cria o saguão, então deve vir **antes** de qualquer mundo e de outros hooks.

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

Times do próprio Minecraft: cor, prefixo, nametag, colisão e fogo amigo. `teams.Attach` deve vir **antes** dos seus hooks de `Attack`: golpes entre aliados chegam com `e.Cancelled` já ligado, e seu hook precisa respeitar isso.

```go
func setupTimes(s *server.Server) error {
	if _, err := s.NewWorld("arena", world.NewFlat(32, 64)); err != nil {
		return err
	}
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

`ts.CanHurt(atacante, alvo)` serve para projéteis e explosões, que não passam por `Attack`. Os membros continuam no time depois de sair; use `ts.Leave` se não quiser. As cores dos nomes e prefixos aparecem no tab se o jogo listar os jogadores.

## Moderação

Ligada por padrão; `guilan.Config.NoModeration` tira os comandos e as punições (os cargos continuam valendo). Cargos: jogador < mod < admin < console.

| Comando | Quem |
|---|---|
| `/kick`, `/banir`, `/desbanir`, `/warn`, `/mutar`, `/desmutar`, `/historico` | mods e admins |
| `/setmod` | admins |
| `/setadmin` | só o console |

Cargos e punições persistem no banco das contas; sem `Accounts`, configure um em `moderation.Config.DB`. Sem banco, valem só enquanto o processo roda (e `OPERATORS`, se você os passar).

O **mute é o jogo quem aplica**: o motor só avisa.

```go
type mutes struct {
	mu  sync.Mutex
	ate map[string]time.Time // nick em minúsculas
}

func (m *mutes) config() moderation.Config {
	return moderation.Config{
		Operators: func() []string { return []string{"dono"} },
		Mute: func(nick string, d time.Duration, motivo string, restaurado bool) {
			m.mu.Lock()
			defer m.mu.Unlock()
			if d <= 0 {
				d = 100 * 365 * 24 * time.Hour // permanente
			}
			m.ate[nick] = time.Now().Add(d)
		},
		Unmute: func(nick string) bool {
			m.mu.Lock()
			defer m.mu.Unlock()
			_, ok := m.ate[nick]
			delete(m.ate, nick)
			return ok
		},
	}
}

func (m *mutes) aplicar(s *server.Server) {
	s.Hooks.Chat.Add(server.Pass(func(e *server.ChatEvent) {
		m.mu.Lock()
		defer m.mu.Unlock()
		if time.Now().Before(m.ate[strings.ToLower(e.Player.Name())]) {
			e.Cancelled = true
			e.Player.Message(protocol.C("red", "Você está mutado."))
		}
	}))
}

func iniciarModerado(addr string) (*guilan.Host, error) {
	m := &mutes{ate: map[string]time.Time{}}
	roles := moderation.New(m.config())
	return guilan.Start(guilan.Config{Addr: addr, Roles: roles, Setup: func(s *server.Server) error {
		_, err := s.NewWorld("spawn", world.NewFlat(16, 64))
		m.aplicar(s)
		s.Commands.Register(server.Command{Name: "equipe", Allow: roles.IsStaff, Run: func(c *server.CommandContext) {
			c.Reply(protocol.T("Você é da equipe."))
		}})
		return err
	}})
}
```

Para punir, revogar ou consultar o histórico pelo código, veja [Punições pelo código](../../moderation/README.md#punições-pelo-código).

Se o chat também tiver comando próprio de mensagem privada ou global, verifique o mute nele.
