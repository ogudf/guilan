# drops

Itens no chão: caem, se juntam, são recolhidos e somem depois de cinco minutos. `Loot` diz o que um bloco solta conforme a ferramenta usada.

Liga-se com `Config.Drops`. Se chamar `drops.Attach` por conta própria, faça depois dos hooks que podem recusar uma quebra ou um descarte.

## Exemplo

```go
import (
	"github.com/ogudf/guilan/drops"
	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

func setup(s *server.Server) *drops.Manager { return drops.Attach(s) }

// chove o que uma pedra rende sem ferramenta; goroutine do mundo
func premio(ground *drops.Manager, w *server.World, at protocol.Vec3) {
	for _, it := range drops.Loot(mcdata.State("stone"), protocol.ItemStack{}) {
		ground.Toss(w, at, protocol.Vec3{Y: 0.2}, it, 20)
	}
}
```

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Tipos

#### Manager

```go
type Manager struct {
	Skip func(state uint16) bool
}
```

Cuida dos itens no chão. `Skip`, se definido, marca os blocos quebrados cujo item outro pacote solta; defina antes de o servidor iniciar.

- `func Attach(srv *server.Server) *Manager`  
  Adiciona os drops a `srv`. Chame antes de iniciar, depois dos hooks que podem recusar quebrar ou largar.
- `func (m *Manager) Drop(w *server.World, at protocol.Vec3, it protocol.ItemStack)`  
  Solta uma pilha num ponto, com um pequeno pulo. Goroutine do mundo.
- `func (m *Manager) Toss(w *server.World, at, velocity protocol.Vec3, it protocol.ItemStack, delay int) *server.Entity`  
  Solta a pilha com velocidade, sem poder ser pega antes de `delay` ticks, e devolve a entidade (nil para pilha vazia ou mundo manual). Goroutine do mundo.

### Funções

- `func Loot(state uint16, tool protocol.ItemStack) []protocol.ItemStack`  
  O que quebrar o bloco com essa ferramenta rende.
- `func Stack(e *server.Entity) (protocol.ItemStack, bool)`  
  A pilha que uma entidade no chão carrega; `ok` é false para outras entidades.
