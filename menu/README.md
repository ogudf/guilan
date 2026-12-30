# menu

Menus clicáveis em janelas de baú. Você descreve os botões em `Build`, que roda ao abrir e depois de cada clique, então a tela acompanha o estado atual. Os itens nunca saem do lugar.

Um `Menus` pertence a uma única goroutine. Repasse a ele os cliques e fechamentos de janela; `Click` devolve `true` quando o clique era de um menu.

## Exemplo

```go
import (
	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/menu"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

func loja(hub *menu.Hub, p *server.Player) {
	hub.Open(p, menu.Menu{
		Title: protocol.T("Loja"),
		Rows:  3,
		Build: func() map[int]menu.Button {
			return map[int]menu.Button{
				13: {
					Item:    protocol.ItemStack{ID: mcdata.ItemID("diamond"), Count: 1},
					OnClick: func(c menu.Click) { p.Message(protocol.T("Comprado")) },
				},
			}
		},
	})
}

// no Setup: hub := menu.Attach(s)
```

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Tipos

#### Button

```go
type Button struct {
	Item    protocol.ItemStack
	OnClick func(Click)
}
```

Um slot do menu. `OnClick` nil torna o botão decorativo.

#### Click

```go
type Click struct {
	Viewer Viewer
	Menus  *Menus
	Right  bool
	Shift  bool
}
```

Descreve o aperto de um botão: quem apertou, o gerenciador (para abrir outro menu), botão direito e shift.

#### Hub

```go
type Hub struct{}
```

Abre menus para os jogadores de um servidor, um gerenciador por jogador, para os mundos não dividirem estado. Os métodos rodam na goroutine do mundo do jogador.

- `func Attach(s *server.Server) *Hub`  
  Trata cliques e fechamentos de janela; chame no `Setup`.
- `func (h *Hub) Close(p *server.Player)`  
  Fecha o que o jogador tem aberto.
- `func (h *Hub) Of(p *server.Player) *Menus`  
  O gerenciador de um jogador.
- `func (h *Hub) Open(p *server.Player, m Menu)`  
  Mostra um menu ao jogador.
- `func (h *Hub) Refresh(p *server.Player)`  
  Redesenha o menu após mudanças externas.

#### Menu

```go
type Menu struct {
	Title protocol.Text
	Rows  int
	Build func() map[int]Button
}
```

Uma janela de baú (`Rows` de 1 a 6). `Build` roda ao abrir e após cada clique, então os botões sempre refletem o estado atual.

- `func Paged(title protocol.Text, rows int, list func() []Button, back func() Menu) Menu`  
  Lista botões em quantas páginas forem precisas, com uma linha para virá-las e, se `back` existir, voltar ao menu anterior. `list` roda a cada redesenho.

#### Menus

```go
type Menus struct {
	Inventory func(protocol.UUID) []protocol.ItemStack
}
```

Acompanha o menu aberto de cada cliente. `Inventory` (opcional) devolve os 36 slots do jogador na ordem da janela, para desfazer movimentos feitos no cliente.

- `func NewMenus() *Menus`  
  Cria um gerenciador vazio.
- `func (m *Menus) Click(v Viewer, p *protocol.ClickWindow) bool`  
  Trata um clique e informa se era de um menu (quem chama deve então ignorá-lo). Itens nunca se movem.
- `func (m *Menus) Close(v Viewer)`  
  Fecha o menu pelo lado do servidor.
- `func (m *Menus) Closed(v Viewer, window byte)`  
  Registra que o cliente fechou uma janela.
- `func (m *Menus) Forget(id protocol.UUID)`  
  Esquece um jogador desconectado.
- `func (m *Menus) Open(v Viewer, menu Menu)`  
  Mostra um menu, substituindo qualquer outro.
- `func (m *Menus) Refresh(v Viewer)`  
  Redesenha o menu aberto.
- `func (m *Menus) Shown(id protocol.UUID) (Menu, int)`  
  O menu aberto para um cliente e quantos botões tem.
- `func (m *Menus) Window(id protocol.UUID) byte`  
  Id da janela do menu aberto, 0 se não houver.

#### Viewer

```go
type Viewer interface {
	ID() protocol.UUID
	Name() string
	Send(protocol.Packet)
}
```

Um cliente conectado. `Send` não pode bloquear e precisa ser seguro em qualquer goroutine.
