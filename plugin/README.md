# plugin

Plugins ao estilo Spigot: um pacote Go que o jogo carrega e descarrega com o servidor no ar. Eles são compilados junto com o programa; não há arquivos para soltar numa pasta.

## Um plugin

```go
package ola

import (
	"github.com/ogudf/guilan/plugin"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

var Api = plugin.Api{
	Name:     "Ola",
	Version:  "1.0",
	OnEnable: enable,
}

func enable(c *plugin.Context) error {
	c.OnJoin(func(p *server.Player) bool {
		p.Message(protocol.T("Olá, " + p.Name()))
		return true
	})
	return c.Command(server.Command{Name: "ola", Run: func(x *server.CommandContext) {
		x.Reply(protocol.T("olá"))
	}})
}
```

No jogo:

```go
func carrega(h *guilan.Host) error {
	if err := h.LoadPlugins(ola.Api, casas.Api); err != nil {
		return err
	}
	if err := h.ReloadPlugin("ola"); err != nil {
		return err
	}
	return h.UnloadPlugin("ola")
}
```

`h.LoadPlugin(ola.Api)` carrega um só. Para carregar antes de qualquer jogador entrar, use `Config.Plugins`.

## Ciclo de vida

| Campo | Quando roda |
|---|---|
| `OnLoad` | antes de qualquer `OnEnable` do mesmo lote: registrar serviços, ler config |
| `OnEnable` | registrar eventos, comandos e tarefas |
| `OnUnload` | ao descarregar ou parar o servidor |

É preciso ter `OnLoad` ou `OnEnable`. Erro ou `panic` desfaz o que o plugin registrou. `Depends` exige outro plugin e o carrega antes; `SoftDepends` só ordena, se ele estiver lá.

Ao descarregar, somem os eventos, comandos, serviços e tarefas registrados pelo `Context`. O que o plugin criou direto no mundo (entidades, boss bars) ele remove em `OnUnload` ou `c.OnUnload`. Um plugin carregado com jogadores online não recebe a entrada deles: veja `c.Server.Players()`.

## Comandos

`c.Command` cria `/comando` e `/plugin:comando`, apelidos incluídos. Com `NoNamespace: true` ficam só `/comando`. Um plugin nunca toma o nome de um comando do jogo ou de outro plugin: nesse caso só a forma com prefixo funciona, e sem prefixo o carregamento falha.

`/plugins` lista os carregados e `/version <plugin>` mostra versão, descrição e autores. Sem argumento, `/version` mostra a versão do Guilan (a registrada no build) e avisa se há release mais nova no GitHub, na mesma versão principal ou numa superior, consultado no máximo a cada 10 minutos.

## Eventos

Há um método `On...` para cada hook do servidor (`OnChat`, `OnDig`, `OnTick`...), e cada um é um tipo que `plugin.Listen` também escuta: `*server.ChatEvent`, `*plugin.PlayerJoinEvent` etc.

```go
func eventos(c *plugin.Context) {
	c.OnChat(func(e *server.ChatEvent) bool {
		return e.Message != "segredo" // false: ninguém mais vê e a mensagem não sai
	}, plugin.High)
	plugin.Listen(c, func(e *plugin.PlayerQuitEvent) bool {
		c.Log.Info("saiu", "nome", e.Player.Name())
		return true
	})
}
```

Todo ouvinte devolve `bool`: `true` segue a fila, `false` a encerra. Os seguintes não rodam, nem o comportamento padrão do servidor, que é o fim da fila, em `Lowest`: evento com `server.Cancel` fica cancelado e o clique fica tratado. Em eventos que só avisam (`OnJoin`, `OnTick`...), `false` apenas impede os outros ouvintes.

São 10 níveis, do que roda primeiro ao último: `Max`, `Highest`, `VeryHigh`, `High`, `AboveNormal`, `Normal`, `BelowNormal`, `Low`, `VeryLow` e `Lowest` (o de quem não informa prioridade). Dentro do mesmo nível, o último registrado roda primeiro.

Os ouvintes dividem a fila com as funções que o jogo registra em `s.Hooks` (ver [Hook](../server/README.md#hook)): mesmos níveis e mesma ordem de registro.

### Redstone

Com o [redstone](../server/README.md#redstone) ligado há `OnRedstone`, `OnPiston`, `OnNoteBlock`, `OnRedstoneUse`, `OnComparatorSignal`, `OnDispense`, `OnTNT` e `OnBlockDrop`:

```go
func redstone(c *plugin.Context) {
	c.OnRedstoneUse(func(e *server.RedstoneUseEvent) bool {
		return e.Player.Name() != "visitante" // false: a alavanca não mexe
	})
}
```

### Eventos próprios

Qualquer tipo serve. Declare e exporte no seu pacote, e dispare com `plugin.Call`:

```go
type VendaEvent struct {
	server.Cancel
	Player *server.Player
	Preco  int
}

func vende(c *plugin.Context, p *server.Player) {
	if plugin.Call(c, &VendaEvent{Player: p, Preco: 10}).Cancelled {
		return
	}
	// ... vende
}
```

Outro plugin escuta com `plugin.Listen(c, func(e *loja.VendaEvent) bool { ... })`. Os ouvintes rodam na goroutine de quem chamou.

Os eventos do servidor também podem ser disparados com `Call`. Isso só avisa os ouvintes: não executa a ação (chamar `ChatEvent` não envia a mensagem).

## Sem plugin

`h.API` é um `Context` do próprio jogo, com o servidor no ar:

```go
func direto(h *guilan.Host) error {
	h.API.OnJoin(func(p *server.Player) bool {
		p.Message(protocol.T("bem-vindo"))
		return true
	})
	h.API.Every(20*60, func() { h.Server.Broadcast(protocol.T("um minuto")) })
	return h.API.Command(server.Command{Name: "site", Run: func(x *server.CommandContext) {
		x.Reply(protocol.T("exemplo.com"))
	}})
}
```

`s.Hooks.X.Add` e `s.Commands.Register` também valem no `Setup`.

## Dados, tarefas e serviços

```go
type Config struct{ Premio int }

// Compartilhado entre plugins.
type Economia interface{ Saldo(nome string) int }

func extras(c *plugin.Context) error {
	cfg := Config{Premio: 10} // padrões
	if err := c.Config(&cfg); err != nil { // plugins/<nome>/config.json
		return err
	}
	c.After(100, func() { c.Log.Info("pronto") }) // no coordenador
	c.Async(func(ctx context.Context) { /* banco, HTTP, disco */ })
	if eco, ok := plugin.Service[Economia](c); ok {
		c.Log.Info("economia", "saldo", eco.Saldo("Ana"))
	}
	return nil
}
```

Quem oferece um serviço chama `c.Provide(valor)`. A pasta dos dados muda com `Config.PluginDir`. `c.DB()` é o banco das contas, se houver.

## API

### Tipos

- `Api`: `Name`, `Version`, `Description`, `Authors`, `Depends`, `SoftDepends`, `NoNamespace`, `OnLoad`, `OnEnable`, `OnUnload`.
- `Context`: `Server`, `Roles`, `Build`, `Containers`, `Drops`, `Log`; `Name`, `Context`, `DB`, `Command`, `After`, `Every`, `Async`, `OnUnload`, `Provide`, `DataDir`, `Config`, `SaveConfig` e um `On...` por hook.
- `Manager`: `Load`, `Unload`, `Reload`, `Game`, `SetServices`, `Close`. O `Host` já tem o seu.
- `Env`: o que um `Manager` entrega aos plugins.
- `Priority`: a ordem dos ouvintes.

### Funções

- `New(env Env) *Manager`: para um `server.Server` sem `Host`; chame antes de `Start`.
- `Listen[E](c, fn, prioridade...)`: escuta um tipo de evento.
- `Call[E](c, ev) E`: dispara um evento.
- `Service[T](c) (T, bool)`: acha um serviço.
