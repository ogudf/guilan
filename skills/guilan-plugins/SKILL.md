---
name: guilan-plugins
description: Organizar um servidor Guilan em plugins carregáveis (pacote plugin) com eventos, comandos, config.json, serviços e dependências. Use ao dividir o jogo em módulos, criar funcionalidade reutilizável, recarregar código com o servidor no ar ou disparar eventos próprios.
---

# Plugins

Um plugin é um **pacote Go compilado junto** com o servidor. Não existem arquivos para soltar numa pasta. Serve para separar módulos e ligar ou desligar cada um em execução.

```go
package casas

import (
	"context"

	"github.com/ogudf/guilan/plugin"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

var Api = plugin.Api{
	Name:        "casas", // letras, números, _ e -
	Version:     "1.0.0",
	Description: "Casas dos jogadores",
	SoftDepends: []string{"economia"}, // carrega antes, se existir
	OnEnable:    enable,
}

type config struct{ Preco int }

// Economia é oferecida por outro plugin com c.Provide.
type Economia interface {
	Cobrar(nick string, valor int) bool
}

// CompraEvent é um evento próprio: outros plugins o escutam e podem cancelar.
type CompraEvent struct {
	server.Cancel
	Player *server.Player
	Preco  int
}

func enable(c *plugin.Context) error {
	cfg := config{Preco: 100}              // padrões
	if err := c.Config(&cfg); err != nil { // plugins/casas/config.json, criado se faltar
		return err
	}
	c.OnJoin(func(p *server.Player) bool {
		p.Message(protocol.T("Use /casa para comprar uma casa."))
		return true
	})
	c.OnChat(func(e *server.ChatEvent) bool {
		return e.Message != "segredo" // false encerra a fila e recusa
	}, plugin.High)
	c.Every(20*60, func() { c.Async(func(context.Context) { /* gravar */ }) })

	return c.Command(server.Command{Name: "casa", PlayerOnly: true, Run: func(x *server.CommandContext) {
		ev := plugin.Call(c, &CompraEvent{Player: x.Player, Preco: cfg.Preco})
		if ev.Cancelled {
			return
		}
		if eco, ok := plugin.Service[Economia](c); ok && !eco.Cobrar(x.Player.Name(), ev.Preco) {
			x.Reply(protocol.C("red", "Sem dinheiro."))
			return
		}
		x.Reply(protocol.C("green", "Casa comprada."))
	}})
}
```

## Carregar

```go
func iniciar(addr string, setup func(*server.Server) error, apis ...plugin.Api) (*guilan.Host, error) {
	return guilan.Start(guilan.Config{Addr: addr, Setup: setup, Plugins: apis}) // antes de alguém entrar
}

func recarregar(h *guilan.Host) error { return h.ReloadPlugin("casas") }
```

Com o servidor no ar há também `h.LoadPlugin`, `h.LoadPlugins` e `h.UnloadPlugin`. Recarregar **não** recompila: o código é o do binário em execução.

## Ciclo de vida

| Campo | Quando |
|---|---|
| `OnLoad` | antes de qualquer `OnEnable` do lote: `c.Provide(servico)`, ler config |
| `OnEnable` | eventos, comandos, tarefas |
| `OnUnload` ou `c.OnUnload(fn)` | ao descarregar ou parar |

Ao descarregar, o motor desfaz o que foi registrado **pelo `Context`**. Entidades, boss bars e mundos que o plugin criou ele mesmo remove em `OnUnload`, chegando aos mundos com `w.Post`.

## O que o `Context` oferece

- Um `On...` por hook do servidor (`OnDig`, `OnTick`, `OnAttack`...), com prioridade opcional.
- `plugin.Listen(c, func(e *casas.CompraEvent) bool {...})` para eventos próprios.
- `c.Server`, `c.Roles`, `c.Build`, `c.Containers`, `c.Drops`, `c.Log`, `c.DB()`.
- `c.After`, `c.Every` (no coordenador), `c.Async`, `c.Context()`, `c.DataDir()`, `c.SaveConfig`.

Aqui `c.Containers` e `c.Drops` já existem, ao contrário do que ocorre no `Setup`.

## Armadilhas

- Registrar por `c.Server.Hooks.X.Add` ou `c.Server.Commands.Register` escapa da limpeza: use sempre o `Context`.
- Carregado com gente online, o plugin **não** recebe a entrada delas: percorra `c.Server.Players()`.
- `c.Command` cria `/casa` e `/casas:casa`. Se `/casa` já existe, só a forma com prefixo funciona.
- `plugin.Call` com um evento do servidor só avisa os ouvintes; não executa a ação.
- Sem plugin: `h.API` é um `Context` do próprio jogo, pronto depois do `Start`.
