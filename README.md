# guilan

Motor de servidor de Minecraft (Java Edition) escrito em Go. Não é um fork nem um plugin: o protocolo, o mundo, a física, o login e as proteções são implementados aqui. Um jogo é um programa Go que importa o motor e diz o que acontece nele.

Aceita clientes da 1.7.2 à 26.4.1. A lógica do jogo não precisa saber qual versão está do outro lado.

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

Moderação e `/build` vêm ligados (`NoModeration` e `NoBuild` os tiram). O resto é opcional:

| Campo | O que traz |
|---|---|
| `Containers` | baús, fornalhas, funis, shulkers |
| `Drops` | itens no chão |
| `Accounts` | login, verificação na Mojang e skins (precisa de PostgreSQL) |
| `AntiBot` | limites por IP, verificação de queda, controle de spam |
| `AntiCheat` | checagem de movimento, combate e blocos |
| `Group` | vários servidores no mesmo processo, sem o jogador reconectar |
| `Plugins` | [plugins](plugin/) carregados antes da porta abrir (também por `h.LoadPlugin`) |

## Pacotes

| Pasta | Assunto |
|---|---|
| [server](server/) | mundos, jogadores, entidades, comandos, eventos |
| [plugin](plugin/) | plugins ao estilo Spigot, eventos próprios |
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

As [skills](skills/) ensinam o mesmo a agentes de código (Claude Code, Codex e outros): copie para o projeto do seu jogo e peça o que quiser.

## Na raiz

O pacote `guilan` é a cola entre os outros: `guilan.go` (`Start`, `Config`, `Host`), `accounts.go` (salas de login e `/skin`), `protect.go` (liga antibot e anticheat ao jogo), `group.go` e `link.go` (vários servidores) e `drain.go` (atualizar sem derrubar ninguém).

## Testes

```sh
go test ./...
```

Os testes que precisam de PostgreSQL são pulados se ele não estiver no ar.

## Licença

[MIT](LICENSE)

## Exemplos do pacote raiz

Um servidor completo:

```go
import (
	"context"
	"os"
	"os/signal"
	"time"

	"github.com/ogudf/guilan"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/world"
)

func roda() error {
	h, err := guilan.Start(guilan.Config{
		Addr:       ":25565",
		Containers: true,
		Drops:      true,
		Setup: func(s *server.Server) error {
			_, err := s.NewWorld("spawn", world.NewFlat(32, 64))
			return err
		},
	})
	if err != nil {
		return err
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	<-ctx.Done()
	h.Stop(protocol.T("Desligando"), 5*time.Second)
	return nil
}
```

Dois servidores no mesmo processo, com `/sobrevivencia`:

```go
import (
	"github.com/ogudf/guilan"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/world"
)

func grupo() error {
	g := guilan.NewGroup()
	setup := func(s *server.Server) error {
		_, err := s.NewWorld("spawn", world.NewFlat(16, 64))
		return err
	}
	if _, err := guilan.Start(guilan.Config{Addr: ":25565", Name: "lobby", Group: g,
		Links: guilan.LinksTo(nil, "sobrevivencia"), Setup: setup}); err != nil {
		return err
	}
	_, err := guilan.Start(guilan.Config{Addr: ":25566", Name: "sobrevivencia", Group: g, Setup: setup})
	return err
}
```

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Tipos

#### Accounts

```go
type Accounts struct {
	DB     auth.DBConfig
	Mojang auth.MojangConfig
	Online bool
	Room *world.World
	Admitted func(*server.Player)
	PasswordInvite func(id protocol.UUID, show bool)
	CanChangeSkin func(*server.Player) bool
}
```

Liga logins e skins: originais são verificados pela Mojang, os demais registram e logam numa sala separada antes de jogar. `DB`; `Mojang` (zero = endpoints oficiais); `Online` (verifica nicks originais); `Room` (mundo da sala de login, nil = plano; um novo a cada `Start`); `Admitted` (quando um retido pode jogar); `PasswordInvite` (oferecer senha a um original); `CanChangeSkin`.

#### Config

```go
type Config struct {
	Addr string
	ReusePort bool
	Server server.Options
	Net func() mcnet.Options
	Containers bool
	Group *Group
	Name  string
	Links []Link
	LoginServer, LoginHome string
	Fallback string
	TransferAddr string
	Drops bool
	Accounts *Accounts
	NickSkins bool
	AntiBot func() antibot.Config
	AntiCheat func() anticheat.Config
	Movement func(*server.Player) (anticheat.Movement, bool)
	CheckBlocks func(*server.World) bool
	BreakTime func(*server.Player, uint16) time.Duration
	OnViolation func(*server.Player, anticheat.Violation)
	Target func(*server.Player, int32) (anticheat.Attack, bool)
	Resync func(*server.Player) bool
	Log    *slog.Logger
	Roles *moderation.Roles
	NoModeration bool
	NoBuild      bool
	Setup func(*server.Server) error
	Build *edit.Options
	OnBuild func(*edit.Manager)
	Plugins []plugin.Api
	PluginDir string
}
```

Descreve o servidor. `Addr`, `ReusePort` (outro processo pode assumir a porta, veja `Host.Drain`), `Server`, `Net` (lido a cada conexão e ping), `Containers`, `Drops`, `Group`/`Name`/`Links`, `LoginServer`/`LoginHome` (servidor do grupo que faz o login), `Fallback`, `TransferAddr`, `Accounts` (nil = qualquer um com qualquer nick), `NickSkins`, `AntiBot`, `AntiCheat`, `Movement`, `CheckBlocks`, `BreakTime`, `OnViolation`, `Target`, `Resync`, `Log`, `Roles` (moderação, ligada por padrão), `NoModeration`, `NoBuild`, `Setup` (monta o jogo; precisa criar ao menos um mundo), `Build` e `OnBuild` (ferramentas de construção, ligadas por padrão), `Plugins` e `PluginDir` (dados dos plugins; "" = `plugins`).

#### Group

```go
type Group struct {
}
```

Junta servidores de um processo: jogadores passam de um a outro pelos comandos de `Config.Links`, na mesma conexão. Cada um mantém porta, configuração, hooks e comandos.

- `func NewGroup() *Group`  
  Grupo vazio, para `Config.Group`.
- `func (g *Group) Close(timeout time.Duration)`  
  Corta as conexões deixadas por servidores desligados.
- `func (g *Group) Ending() bool`  
  Informa se `Shutdown` foi chamado.
- `func (g *Group) Host(name string) *Host`  
  O servidor em execução com esse nome, ou nil.
- `func (g *Group) Shutdown()`  
  Avisa que o processo está acabando: servidores parados desconectam todos. Chame antes de pará-los e `Close` depois.

#### Host

```go
type Host struct {
	Server *server.Server
	Drops *drops.Manager
	Build *edit.Manager
	Containers *containers.Manager
	Guard *antibot.Guard
	Roles *moderation.Roles
	API *plugin.Context
}
```

Um servidor em execução: `Server`, `Drops` e `Containers` (nil se desligados), `Build`, `Guard` (antibot, nil se desligado), `Roles` e `API` (eventos e comandos sem plugin).

- `func Start(cfg Config) (*Host, error)`  
  Monta o jogo e começa a aceitar jogadores.
- `func (h *Host) AccountsReady() <-chan struct{}`  
  Fecha quando o banco de contas responde; nil sem contas.
- `func (h *Host) Addr() string`  
  Endereço em uso.
- `func (h *Host) DB() *gorm.DB`  
  Banco de contas, para o jogo persistir junto; nil sem contas ou antes de `AccountsReady`.
- `func (h *Host) Drain(ctx context.Context, ready func(*server.Player) bool)`  
  Passa os jogadores a outro processo na mesma porta (`Config.ReusePort`): para de aceitar e transfere. `ready` roda antes de cada um (false segura o jogador). Clientes antes de 1.20.5 continuam até sair. Retorna quando não resta ninguém no grupo ou `ctx` acaba; chame `Stop` depois.
- `func (h *Host) Evacuate(timeout time.Duration)`  
  Fecha a porta e move todos para `Config.Fallback`, mantendo conexões. Nada faz sem grupo ou durante o encerramento; `Stop` já o faz.
- `func (h *Host) LoadPlugin(api plugin.Api) error`  
  Carrega um plugin com o servidor no ar.
- `func (h *Host) LoadPlugins(apis ...plugin.Api) error`  
  Carrega vários, respeitando as dependências.
- `func (h *Host) ReloadPlugin(name string) error`  
  Descarrega e carrega de novo.
- `func (h *Host) UnloadPlugin(name string) error`  
  Descarrega pelo nome.
- `func (h *Host) Stop(reason protocol.Text, timeout time.Duration)`  
  Recusa novas conexões, expulsa com `reason` e encerra.

#### Link

```go
type Link struct {
	Command string
	Help    string
	To      string
	Allow func(*server.Player) bool
	Notice string
}
```

Comando que leva o jogador a outro servidor do grupo: `Command` (sem barra), `Help`, `To`, `Allow` (false mantém o jogador e explica) e `Notice` (aviso na chegada). O console usa para rodar comandos lá: `/nome comando`.

- `func LinksTo(allow func(*server.Player) bool, names ...string) (links []Link)`  
  Um link por servidor nomeado, com o comando de mesmo nome.

### Funções

- `func InLogin(w *server.World) bool`  
  Informa se é a sala de login.
- `func InVerify(w *server.World) bool`  
  Informa se é a sala da checagem de queda.
- `func LoadItemKey(path string) error`  
  Mantém em arquivo a chave que assina os itens que clientes antigos veem sob outro nome. Vale para o processo; chame antes de `Start`.
- `func LoginState(p *server.Player) (pending, registered bool, remaining time.Duration)`  
  Estado de login: `pending` até logar; `registered` e `remaining` descrevem o pendente.
- `func OpenDatabase(cfg auth.DBConfig, wait time.Duration, log *slog.Logger) (db *gorm.DB, close func(), err error)`  
  Conecta um jogo que não roda sem banco, criando-o se faltar, desistindo após `wait`.
