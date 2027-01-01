# 1. Primeiro servidor

Um jogo é um programa que chama `guilan.Start`. Em `Config.Setup` você recebe o `*server.Server`, cria mundos, registra hooks e comandos. A porta só abre depois que `Setup` volta.

Requer Go 1.27:

```sh
mkdir meujogo && cd meujogo
go mod init meujogo
go get github.com/ogudf/guilan@latest
```

`main.go`:

```go
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ogudf/guilan"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/tablist"
	"github.com/ogudf/guilan/world"
)

func main() {
	h, err := guilan.Start(guilan.Config{Addr: ":25565", Setup: setup})
	if err != nil {
		slog.Error("start", "err", err)
		os.Exit(1)
	}
	slog.Info("ouvindo", "addr", h.Addr())

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	// Comandos no terminal; volta com "parar", "stop" ou Ctrl+C.
	server.Console(ctx, func() *server.Server { return h.Server }, os.Stdin, os.Stdout)
	h.Stop(protocol.T("Servidor desligado."), 5*time.Second)
}

func setup(s *server.Server) error {
	// O primeiro mundo é onde se entra. Setup precisa criar pelo menos um.
	if _, err := s.NewWorld("spawn", world.NewFlat(32, 64)); err != nil {
		return err
	}
	tablist.Attach(s, tablist.Options{}) // sem isto os jogadores não se enxergam
	return nil
}
```

Rode `go mod tidy && go run .` e conecte em `localhost:25565`. Se a porta estiver ocupada, o motor usa a próxima livre, sem erro: confie em `h.Addr()`.

Para virar admin, digite `setadmin SeuNick` no terminal. Sem banco, o cargo dura até o servidor parar.

## O que já vem ligado

- Todas as versões de cliente suportadas (importar `guilan` registra os codecs).
- Moderação: `/setadmin`, `/setmod`, `/banir` etc. ([Salas, times e moderação](../Partidas%20e%20Rede/1-salas-times-moderacao.md)).
- `/build` para admins ([Construção](../Mundos%20e%20Constru%C3%A7%C3%A3o/2-construcao.md)).
- `/ajuda`, além de `/plugins` (os plugins carregados) e `/version` (a versão do Guilan, com aviso de release nova, ou a de um plugin).

Moderação e `/build` são desligados com `Config.NoModeration` e `Config.NoBuild`.

## O que vem desligado

O motor é para minigames, então quase tudo da sobrevivência é opcional: baús, itens no chão, combate, fome, redstone, conquistas, ciclo do dia e clima. O jogador entra em modo aventura e, por causa do `/build`, não quebra nem coloca blocos nem em sobrevivência ([Construção](../Mundos%20e%20Constru%C3%A7%C3%A3o/2-construcao.md)).

## O que se liga em `Config`

```go
func configCompleta(setup func(*server.Server) error) guilan.Config {
	return guilan.Config{
		Addr:  ":25565",
		Setup: setup,
		Server: server.Options{
			ViewDistance: 6,                            // chunks; padrão 8
			MaxPlayers:   func() int { return 100 },    // 0 ou nil = sem limite
			IdleKick:     20 * time.Minute,             // 0 = nunca
		},
		// Lido a cada conexão e ping: pode mudar em execução.
		Net: func() mcnet.Options {
			return mcnet.Options{MOTD: "[gold:Meu jogo] [gray:em teste]", MaxPlayers: 100, LAN: true}
		},
		Containers: true,                    // baús, fornalhas, funis
		Drops:      true,                    // itens no chão
		AntiCheat:  anticheat.DefaultConfig, // guia "Contas, antibot e anticheat"
		AntiBot:    antibot.DefaultConfig,   // guia "Contas, antibot e anticheat"
	}
}
```

`mcnet` é o apelido usual de `guilan/net`:

```go
import mcnet "github.com/ogudf/guilan/net"
```

## Host

| Uso | Para quê |
|---|---|
| `h.Server` | o servidor |
| `h.Addr()` | endereço real (com `"127.0.0.1:0"` a porta é sorteada) |
| `h.Stop(motivo, prazo)` | expulsa todos e encerra. Não chame de dentro de uma goroutine de mundo |
| `h.Drops`, `h.Containers`, `h.Guard` | gerentes dos módulos; `nil` se desligados |
| `h.Roles` | quem é admin ou moderador |
| `h.Build` | ferramentas de construção; `nil` com `NoBuild` |
| `h.API` | eventos, comandos e tarefas com o servidor no ar ([Plugins](5-plugins.md)) |

O `Host` só existe depois de `Start`. Dentro do `Setup` ainda não há `h.Drops`, `h.Containers` nem `h.Build`.
