# tablist

A lista de jogadores (Tab).

## Exemplo

```go
import (
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/tablist"
)

func setup(s *server.Server) *tablist.List {
	return tablist.Attach(s, tablist.Options{
		Name: func(_, p *server.Player) protocol.Text { return protocol.T("★ " + p.Name()) },
		Header: func(*server.Player) (protocol.Text, protocol.Text) {
			return protocol.T("Meu servidor"), protocol.T("boa partida")
		},
		Joined: func(p *server.Player) protocol.Text { return protocol.T(p.Name() + " entrou") },
	})
}
```

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Tipos

#### List

```go
type List struct {
}
```

A lista do Tab de um servidor.

- `func Attach(s *server.Server, opt Options) *List`  
  Registra os hooks; chame no `Setup`. Atualiza a cada segundo e na hora ao trocar de mundo.
- `func (l *List) Refresh()`  
  Atualiza todos os clientes (qualquer goroutine).

#### Options

```go
type Options struct {
	Visible func(viewer, p *server.Player) bool
	Name func(viewer, p *server.Player) protocol.Text
	Header func(p *server.Player) (header, footer protocol.Text)
	Joined, Left func(p *server.Player) protocol.Text
}
```

Tudo opcional. As funções podem rodar em qualquer goroutine de mundo ou no coordenador: use só métodos seguros. `Visible` diz se `viewer` lista `p` (nil = mesmo mundo); `Name` é como `viewer` vê `p`; `Header` dá o texto acima e abaixo; `Joined`/`Left` são mensagens de entrada e saída (nil = nada).
