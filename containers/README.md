# containers

Faz os blocos com inventário funcionarem: baú (simples, duplo e armadilha), barril, ejetor, liberador, fornalha, alto-forno, defumador, funil e shulker. Também a criação na bancada e no inventário, e as mesas de ferraria, rebolo, cortador de pedra, tear e cartografia (abertas como janela de baú).

Shulker quebrada vira item e guarda o que tinha dentro.

O conteúdo fica **só em memória**: some ao reiniciar.

Liga-se com `Config.Containers`, ou `containers.Attach(srv)` antes de o servidor iniciar. Jogos que cuidam do próprio inventário podem usar só `ClickOwn`.

## Exemplo

```go
import (
	"github.com/ogudf/guilan/containers"
	"github.com/ogudf/guilan/drops"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

func setup(s *server.Server) *containers.Manager {
	chests := containers.Attach(s)
	ground := drops.Attach(s)
	ground.Skip = containers.DropsItself
	chests.Drop = ground.Drop
	return chests
}

// na goroutine do mundo
func encher(chests *containers.Manager, w *server.World, pos protocol.BlockPos) {
	if slots := chests.Slots(w, pos); slots != nil {
		slots[0] = protocol.ItemStack{}
	}
}
```

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Tipos

#### Drag

```go
type Drag struct {
}
```

Estado guardado entre os pacotes de um mesmo arrasto de itens.

#### Manager

```go
type Manager struct {
	Drop func(w *server.World, at protocol.Vec3, it protocol.ItemStack)
}
```

Cuida dos recipientes de um servidor. `Drop`, se definido, solta a pilha no mundo (veja o pacote [drops](../drops/)): o conteúdo de recipientes quebrados e o que não couber no jogador.

- `func Attach(srv *server.Server) *Manager`  
  Adiciona os recipientes a `srv`. Chame antes de o servidor iniciar.
- `func (m *Manager) Slots(w *server.World, pos protocol.BlockPos) []protocol.ItemStack`  
  Conteúdo do recipiente em `pos`, para o jogo ler ou preencher; nil se não houver. Goroutine do mundo.

### Funções

- `func ClickOwn(inv []protocol.ItemStack, cursor *protocol.ItemStack, d *Drag, c *protocol.ClickWindow)`  
  Aplica um clique da janela de inventário do próprio jogador sobre `inv` (índice = slot da janela), para jogos que guardam o inventário por conta própria. A armadura não sai do lugar e nada é jogado fora.
- `func DropsItself(state uint16) bool`  
  Informa se o item desse bloco é solto por este pacote ao quebrar, para o [drops](../drops/) não soltar de novo.
- `func ReturnCursor(inv []protocol.ItemStack, cursor *protocol.ItemStack)`  
  Devolve a pilha do cursor ao inventário ou à hotbar.
