# 5. Plugins

Um plugin é um **pacote Go compilado junto** com o servidor; não há arquivos para soltar numa pasta. Serve para dividir o jogo em módulos e ligar ou desligar cada um com o servidor no ar. Se o jogo é pequeno, `Setup` basta.

## Um plugin

Fica em pacote próprio, `casas/casas.go`:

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
func iniciarComPlugins(addr string, setup func(*server.Server) error, apis ...plugin.Api) (*guilan.Host, error) {
	return guilan.Start(guilan.Config{Addr: addr, Setup: setup, Plugins: apis}) // casas.Api, economia.Api...
}
```

Depois, `h.LoadPlugin(api)`, `h.UnloadPlugin("casas")` e `h.ReloadPlugin("casas")`. Recarregar **não** recompila: o código é o do binário em execução. `/plugins` lista os carregados.

## Ciclo de vida

| Campo | Quando |
|---|---|
| `OnLoad` | antes de qualquer `OnEnable` do lote: oferecer serviços, ler config |
| `OnEnable` | eventos, comandos e tarefas |
| `OnUnload` ou `c.OnUnload(fn)` | ao descarregar ou parar |

`Depends` exige outro plugin e o carrega antes; `SoftDepends` só ordena. Erro ou `panic` ao carregar desfaz tudo o que foi registrado.

## O `Context`

- Um `On...` para cada hook do servidor, com prioridade opcional, e `plugin.Listen` para eventos próprios.
- `c.After` e `c.Every` rodam no coordenador; `c.Async`, no pool.
- `c.Server`, `c.Roles`, `c.Build`, `c.Containers`, `c.Drops`, `c.Log` e `c.DB()`. Aqui os gerentes já existem, ao contrário do que ocorre no `Setup`.
- `c.Provide` oferece um serviço e `plugin.Service` o encontra.

Sem escrever plugin, `h.API` é um `Context` do próprio jogo, pronto depois de `Start`:

```go
func semPlugin(h *guilan.Host) error {
	h.API.OnJoin(func(p *server.Player) bool {
		p.Message(protocol.T("Bem-vindo!"))
		return true
	})
	return h.API.Command(server.Command{Name: "ping", PlayerOnly: true, Run: func(c *server.CommandContext) {
		c.Reply(protocol.T(strconv.Itoa(c.Player.Ping()) + " ms"))
	}})
}
```

## Cuidados

- Registre tudo pelo `Context`. O que for por `c.Server.Hooks.X.Add` ou `c.Server.Commands.Register` escapa da limpeza.
- Entidades, boss bars e mundos que o plugin criou, ele mesmo remove em `OnUnload`, chegando aos mundos com `w.Post`.
- Carregado com gente online, o plugin não recebe a entrada delas: percorra `c.Server.Players()`.
- `c.Command` cria `/casa` e `/casas:casa`. Se `/casa` já existe, só a forma com prefixo funciona.

API completa: [plugin](../../plugin/).
