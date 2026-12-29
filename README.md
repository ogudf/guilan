# guilan

Motor de servidor de Minecraft (Java Edition) escrito em Go. Não é um fork nem um plugin: o protocolo, o mundo, a física, o login e as proteções são implementados aqui. Um jogo é um programa Go que importa o motor e diz o que acontece nele.

Aceita clientes da 1.9 à 26.4.1. A lógica do jogo não precisa saber qual versão está do outro lado.

## Instalar

Requer Go 1.27.

```sh
go get github.com/ogudf/guilan@latest
```

## Um servidor mínimo

```go
package main

import (
	"log"

	"github.com/ogudf/guilan"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/world"
)

func main() {
	h, err := guilan.Start(guilan.Config{
		Addr: ":25565",
		Setup: func(s *server.Server) error {
			_, err := s.NewWorld("spawn", world.NewFlat(32, 64))
			return err
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	log.Println("ouvindo em", h.Addr())
	select {}
}
```

Sem `Config.Accounts`, qualquer pessoa entra com qualquer nick. Não deixe um servidor assim aberto na internet.

Para ver um exemplo com console, desligamento limpo, baús e proteções ligadas:

```sh
go run github.com/ogudf/guilan/cmd/guilan@latest -addr :25565
```

## Como funciona

`guilan.Start` monta o servidor, chama o seu `Setup` e só então abre a porta. Dentro do `Setup` você cria mundos (`NewWorld`), registra comandos (`Commands`) e se pendura nos eventos (`Hooks`).

Cada mundo roda na própria goroutine, a 20 ticks por segundo, e é dono dos blocos, entidades e jogadores que estão nele. De fora dela, use `Player.Do` ou `World.Post`. Banco, HTTP e disco vão em `Async`, para não travar o tick.

## O que se liga em `Config`

Moderação e `/build` vêm sempre. O resto é opcional:

| Campo | O que traz |
|---|---|
| `Containers` | baús, fornalhas, funis, shulkers |
| `Drops` | itens no chão |
| `Accounts` | login, verificação na Mojang e skins (precisa de PostgreSQL) |
| `AntiBot` | limites por IP, verificação de queda, controle de spam |
| `AntiCheat` | checagem de movimento, combate e blocos |
| `Group` | vários servidores no mesmo processo, sem o jogador reconectar |

## Pacotes

| Pasta | Assunto |
|---|---|
| [server](server/) | mundos, jogadores, entidades, comandos, eventos |
| [world](world/) | blocos e arquivos Anvil |
| [protocol](protocol/) | pacotes e um codec por versão |
| [net](net/) | conexões, criptografia, compressão |
| [mcdata](mcdata/) | blocos, itens e entidades por nome |
| [data](data/) | constantes com todos os nomes (blocos, itens, entidades, sons...) |
| [items](items/) | regras do vanilla para itens e combate |
| [containers](containers/) | baús, fornalhas, funis |
| [drops](drops/) | itens no chão |
| [menu](menu/) | menus em janela de baú |
| [combat](combat/) | combate do vanilla pronto: dano, fogo, escudo, queda |
| [mobs](mobs/) | mobs que perseguem, barra de vida e renascimento |
| [regions](regions/) | áreas com regras de entrada, saída e passagem |
| [sidebar](sidebar/) | placar lateral em camadas |
| [tablist](tablist/) | lista de jogadores e avisos de entrada e saída |
| [ranking](ranking/) | rankings e placares |
| [store](store/) | dados de jogadores, salvos sem perder progresso |
| [format](format/) | números curtos e tempos |
| [envfile](envfile/) | configuração por arquivo `.env` |
| [rooms](rooms/) | salas com lotação |
| [teams](teams/) | times do Minecraft |
| [edit](edit/) | ferramentas de construção (`/build`) |
| [moderation](moderation/) | cargos e punições |
| [auth](auth/) | contas e skins |
| [antibot](antibot/) | defesa contra bots |
| [anticheat](anticheat/) | defesa contra hacks |
| [testbot](testbot/) | cliente para testes |
| [cmd](cmd/) | executáveis |

Os [guias](guides/) ensinam a montar um jogo, assunto por assunto.

## Na raiz

O pacote `guilan` é a cola entre os outros: `guilan.go` (`Start`, `Config`, `Host`), `accounts.go` (salas de login e `/skin`), `protect.go` (liga antibot e anticheat ao jogo), `group.go` e `link.go` (vários servidores) e `drain.go` (atualizar sem derrubar ninguém).

## Testes

```sh
go test ./...
```

Os testes que precisam de PostgreSQL são pulados se ele não estiver no ar.

## Licença

[MIT](LICENSE)
