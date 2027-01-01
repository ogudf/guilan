---
name: guilan-comecar
description: Ponto de partida para criar um servidor de Minecraft Java em Go com o motor Guilan (github.com/ogudf/guilan). Use ao criar um projeto novo, montar o main.go, entender o que o motor já faz ou descobrir qual outra skill guilan-* usar.
---

# Começar um servidor com Guilan

Guilan é um motor, não um fork do servidor da Mojang nem um plugin. O jogo é um **programa Go** que importa o motor. Não existem `server.properties`, `.jar`, Bukkit, datapacks nem pasta de plugins para soltar arquivos. Aceita clientes da 1.7.2 à 26.4.1 e a lógica do jogo não precisa saber a versão.

## Passo a passo

1. Confira o Go: `go version` precisa ser 1.27 ou mais novo.
2. Crie o projeto:

```sh
mkdir meujogo && cd meujogo
go mod init meujogo
go get github.com/ogudf/guilan@latest
```

3. Escreva o `main.go`:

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
	// Terminal do servidor; volta com "parar", "stop" ou Ctrl+C.
	server.Console(ctx, func() *server.Server { return h.Server }, os.Stdin, os.Stdout)
	h.Stop(protocol.T("Servidor desligado."), 5*time.Second)
}

// setup é o jogo: roda antes de a porta abrir.
func setup(s *server.Server) error {
	if _, err := s.NewWorld("spawn", world.NewFlat(32, 64)); err != nil {
		return err
	}
	tablist.Attach(s, tablist.Options{}) // sem isto os jogadores não se enxergam
	return nil
}
```

4. Rode `go mod tidy && go run .` e conecte em `localhost:25565`.

## O que saber antes de escrever o jogo

- `Setup` precisa criar ao menos um mundo. O primeiro é onde se entra.
- **Cada mundo tem a própria goroutine.** Leia `guilan-concorrencia` antes de qualquer lógica.
- **O motor não envia a lista do tab.** Sem `tablist` ou `rooms`, ninguém vê ninguém.
- **Por padrão jogadores não quebram nem colocam blocos, nem em Sobrevivência ou Criativo.** São duas travas:
  1. o modo inicial é Aventura: mude em `Hooks.PreJoin` com `e.GameMode = protocol.Survival`;
  2. o `/build` cuida de todo mundo que não seja `Manual` e recusa quem não está construindo. Libere com `Config.NoBuild: true`, ou com `Config.Build: &edit.Options{Editable: ...}` devolvendo `false` nos mundos de jogo.
- Quase tudo do vanilla vem **desligado**, porque o motor é para minigames: fome, redstone, conquistas, ciclo do dia, clima, baús, itens no chão, combate.
- Já vêm ligados: moderação (`/banir`, `/mutar`...), `/build` para admins, `/ajuda`, `/plugins`, `/version`.
- Se a porta pedida estiver ocupada, o motor usa a próxima livre. Confie em `h.Addr()`, não no número pedido.
- Sem `Config.Accounts`, **qualquer pessoa entra com qualquer nick**, inclusive o do dono. Não exponha à internet assim.

## Qual skill usar

| Quero | Skill |
|---|---|
| goroutines, timers, banco sem travar | `guilan-concorrencia` |
| reagir a eventos, cancelar ações | `guilan-hooks` |
| comandos | `guilan-comandos` |
| `Config`, `.env` | `guilan-configuracao` |
| MOTD, limite de vagas | `guilan-rede-motd` |
| dividir o código em plugins | `guilan-plugins` |
| traduzir ideias do Spigot/Paper | `guilan-vindo-do-spigot` |
| blocos, raycast, um mundo por partida | `guilan-mundos-blocos` |
| carregar mapa pronto (`.mca`) | `guilan-mapas-anvil` |
| gerar mapa no código | `guilan-mapas-por-codigo` |
| construir dentro do jogo | `guilan-construcao` |
| zonas seguras, portais, void | `guilan-regioes` |
| hora, chuva, luz | `guilan-ambiente` |
| redstone | `guilan-redstone` |
| entrada, vida, teleporte | `guilan-jogadores` |
| tab | `guilan-tab` |
| chat e `/msg` | `guilan-chat` |
| mensagens, títulos, cliques | `guilan-textos` |
| placar lateral | `guilan-sidebar` |
| barra no topo | `guilan-bossbar` |
| sons e partículas | `guilan-sons-particulas` |
| texto flutuante e rankings | `guilan-hologramas-rankings` |
| texturas próprias | `guilan-resource-packs` |
| skins | `guilan-skins` |
| criar e mover entidades | `guilan-entidades` |
| mobs que atacam | `guilan-mobs` |
| NPCs clicáveis | `guilan-npcs` |
| jogadores falsos que lutam | `guilan-bots` |
| flechas, bolas, explosões | `guilan-projeteis` |
| PvP com regras vanilla | `guilan-combate` |
| fórmula de dano própria | `guilan-combate-proprio` |
| itens e inventário | `guilan-itens` |
| kits e habilidades | `guilan-kits-habilidades` |
| menus em janela de baú | `guilan-menus` |
| lojas de villager | `guilan-villagers` |
| baús, fornalhas, itens no chão | `guilan-baus-drops` |
| fome | `guilan-fome` |
| efeitos de poção | `guilan-efeitos` |
| conquistas | `guilan-conquistas` |
| salas com lotação | `guilan-salas` |
| times | `guilan-times` |
| espera, contagem, jogo, fim | `guilan-partidas` |
| exemplo inteiro de minigame | `guilan-minigame-completo` |
| montar um lobby | `guilan-lobby` |
| montar sobrevivência | `guilan-sobrevivencia` |
| hub com vários jogos | `guilan-varios-servidores` |
| atualizar sem derrubar ninguém | `guilan-atualizar-sem-queda` |
| login e contas originais | `guilan-contas` |
| guardar progresso | `guilan-salvar-dados` |
| cargos e punições | `guilan-moderacao` |
| ataque de bots | `guilan-antibot` |
| hacks | `guilan-anticheat` |
| testes automáticos | `guilan-testes` |
| pacotes crus, diferenças de versão | `guilan-pacotes-versoes` |
| TPS, painel | `guilan-monitoramento` |
| colocar no ar | `guilan-producao` |
| algo não funciona | `guilan-depurar` |
| subir a versão do motor | `guilan-atualizar-motor` |

## Consultar a API de verdade

Não adivinhe assinaturas: a API ainda muda entre versões 0.0.x. Dentro do projeto:

```sh
go doc github.com/ogudf/guilan/server Player        # um tipo e seus métodos
go doc github.com/ogudf/guilan/server Player.Teleport
ls "$(go list -m -f '{{.Dir}}' github.com/ogudf/guilan)"   # código, READMEs e guias
```

Cada pacote tem um `README.md` com a API completa, e `guides/` tem um guia por assunto.

## Como ler os exemplos das skills

Os trechos são funções soltas, sem `package` nem `import`. Cole num arquivo `package main` e rode `goimports -w .`. O pacote `guilan/net` é importado com apelido: `mcnet "github.com/ogudf/guilan/net"`. A função `setup` de cada skill entra em `Config.Setup`; num jogo real, junte o conteúdo delas numa só.
