# 1. Contas, antibot e anticheat

## Contas

Com `Config.Accounts`, originais são verificados pela Mojang e os demais passam por uma sala de login (`/registrar`, `/login`, `/senha`, `/skin`), com 60 s de prazo. Precisa de PostgreSQL; o padrão (`auth.DefaultDB()`) é `localhost:5432`, `pguser`/`pgpass`. O banco conecta em segundo plano: se estiver fora, o servidor sobe mesmo assim. Em produção, troque a senha padrão.

```go
func comContas(addr string, setup func(*server.Server) error) (*guilan.Host, error) {
	return guilan.Start(guilan.Config{
		Addr:  addr,
		Setup: setup,
		Accounts: &guilan.Accounts{
			DB:     auth.DefaultDB(),
			Online: true, // false: ninguém é verificado com a Mojang
			Admitted: func(p *server.Player) {
				p.Message(protocol.C("green", "Conta confirmada."))
			},
			CanChangeSkin: func(p *server.Player) bool { return p.GameMode() != protocol.Spectator },
		},
	})
}
```

Seus hooks precisam ignorar quem ainda está na sala de login:

```go
func soAutenticados(s *server.Server) {
	s.Hooks.EnterWorld.Add(server.Pass2(func(p *server.Player, w *server.World) {
		if guilan.InLogin(w) || guilan.InVerify(w) {
			return
		}
		if p.Online() {
			p.Message(protocol.T("Conta original verificada."))
		}
	}))
}
```

`guilan.LoginState(p)` diz se o login está pendente. Para guardar dados do jogo no mesmo banco (GORM):

```go
type Pontos struct {
	Nick  string `gorm:"primaryKey;size:16"`
	Total int
}

func migrar(h *guilan.Host) {
	go func() {
		<-h.AccountsReady() // sem Accounts, bloquearia para sempre
		if err := h.DB().AutoMigrate(&Pontos{}); err != nil {
			slog.Error("migrar", "err", err)
		}
	}()
}

func pontuar(h *guilan.Host, p *server.Player) {
	nick := strings.ToLower(p.Name())
	p.Async(func(ctx context.Context) func() {
		db := h.DB()
		if db == nil {
			return nil
		}
		var reg Pontos
		err := db.WithContext(ctx).Where("nick = ?", nick).FirstOrCreate(&reg, Pontos{Nick: nick}).Error
		if err == nil {
			reg.Total++
			err = db.WithContext(ctx).Save(&reg).Error
		}
		if err != nil {
			slog.Error("pontos", "err", err)
			return nil
		}
		return func() { p.Message(protocol.T("Pontos: " + strconv.Itoa(reg.Total))) }
	})
}
```

Sem contas, `Config.NickSkins: true` veste cada jogador com a skin do nick original (só visual).

Para moedas, níveis e inventário prefira o `store` ([Salvando dados](2-salvando-dados.md)), que carrega na entrada e salva na saída.

## Antibot

Limita conexões, pings, logins e registros por IP, entra em modo de ataque, faz a verificação de queda, vigia o movimento durante todo o jogo e barra spam. A função é consultada a cada uso, então os valores mudam em execução.

```go
func antibotAjustado() antibot.Config {
	c := antibot.DefaultConfig()
	c.ConnPerIP = 3
	c.BanTime = 10 * time.Minute
	// Só em desenvolvimento: isenta localhost e redes locais.
	// c.Allow = antibot.DefaultAllow()
	return c
}

func comandosAntibot(h *guilan.Host) {
	h.Server.Commands.Register(server.Command{Name: "ataque", OpOnly: true, Help: "Força o modo de ataque",
		Run: func(c *server.CommandContext) {
			if h.Guard != nil {
				h.Guard.SetMode(antibot.ForceOn)
				c.Reply(protocol.T("Recusados até agora: " + strconv.FormatUint(h.Guard.Stats().Refused, 10)))
			}
		}})
}
```

O vigia de movimento não depende do anticheat: remove quem flutua sem cair, para de mandar a posição ou, durante um ataque, ignora um empurrão leve. Voo e efeitos informados em `Movement` são respeitados; `MovementStrikes`, `MovementSilence` e `ProbeEvery` em zero desligam cada parte. IPs em `Allow` (vazio por padrão) não são vigiados.

`Net().OnePerIP` limita a um cliente por IP (desligue para testar com dois na mesma máquina).

## Anticheat

Checa movimento, voo, velocidade, alcance, mira, cliques, blocos e inventário. Alertas vão para a equipe e para `OnViolation`.

O anticheat já considera `CanFly` e os efeitos do servidor (velocidade, lentidão, pulo, queda lenta e levitação). Se o jogo muda o movimento de outro jeito (itens próprios, efeitos só por pacote), **informe em `Movement`**, ou jogadores legítimos serão puxados de volta.

```go
type chaveTurbo struct{}

func anticheatLigado(c *guilan.Config) {
	c.AntiCheat = func() anticheat.Config {
		cfg := anticheat.DefaultConfig()
		cfg.MaxCPS = 18
		return cfg
	}
	c.Movement = func(p *server.Player) (anticheat.Movement, bool) {
		// chaveTurbo é do jogo: marca quem está com um item de velocidade.
		if p.Value(chaveTurbo{}) != true {
			return anticheat.Movement{}, false // false: usa o padrão
		}
		return anticheat.Movement{Flying: p.CanFly(), SpeedFactor: 1.6}, true
	}
	// Só verifica cavar/colocar fora do mundo de construção.
	c.CheckBlocks = func(w *server.World) bool { return w.Name() != "guilan:construcao" }
	c.OnViolation = func(p *server.Player, v anticheat.Violation) {
		slog.Warn("suspeito", "nick", p.Name(), "check", v.Check.String(), "nivel", v.Level)
	}
}
```

`BreakTime` define o tempo mínimo de mineração (para haste ou ferramentas próprias). `Target` descreve entidades que o jogo gerencia por conta própria, e `Resync` reenvia um inventário mantido pelo jogo.

## Juntando

```go
func setupContasProtecao(s *server.Server) error {
	_, err := s.NewWorld("spawn", world.NewFlat(32, 64))
	soAutenticados(s)
	return err
}

func iniciarProtegido(addr string) (*guilan.Host, error) {
	cfg := guilan.Config{Addr: addr, Setup: setupContasProtecao, AntiBot: antibotAjustado,
		Accounts: &guilan.Accounts{DB: auth.DefaultDB(), Online: true}}
	anticheatLigado(&cfg)
	h, err := guilan.Start(cfg)
	if err != nil {
		return nil, err
	}
	comandosAntibot(h)
	migrar(h)
	h.Server.Commands.Register(server.Command{Name: "ponto", Run: func(c *server.CommandContext) {
		if c.Player != nil {
			pontuar(h, c.Player)
		}
	}})
	return h, nil
}
```
