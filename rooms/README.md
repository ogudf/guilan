# rooms

Divide um jogo em várias salas com lotação, que não se enxergam. Quem chega vai para a sala mais cheia que ainda tem vaga; se não houver, uma é criada. Sala vazia é removida na hora.

Tab, chat, mensagens de entrada e saída e sugestões de comando não atravessam salas. `/votekick` manda o jogador para outra.

Chame `rooms.Attach` no `Setup`, antes dos seus hooks. O primeiro mundo do servidor vira o saguão.

## Exemplo

```go
import (
	"fmt"

	"github.com/ogudf/guilan/rooms"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/world"
)

func setup(s *server.Server) error {
	m, err := rooms.Attach(s, rooms.Options{
		Capacity: 12,
		New: func(id int) (*server.World, error) {
			return s.NewWorld(fmt.Sprintf("sala-%d", id), world.NewFlat(16, 63))
		},
	})
	if err != nil {
		return err
	}
	_ = m.Count()
	return nil
}
```

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Tipos

#### Manager

```go
type Manager struct {
}
```

Cuida das salas de um servidor.

- `func Attach(s *server.Server, opt Options) (*Manager, error)`  
  Cria o saguão, que precisa ser o primeiro mundo do servidor, e os hooks. Chame no `Setup`, antes dos hooks do jogo, para o jogador estar listado antes de o jogo mostrar algo sobre ele.
- `func (m *Manager) Contains(w *server.World) bool`  
  Informa se `w` é uma das salas (não o saguão nem outro mundo).
- `func (m *Manager) Count() int`  
  Quantas salas existem.
- `func (m *Manager) Together(a, b *server.Player) bool`  
  Informa se dois jogadores estão na mesma sala.

#### Options

```go
type Options struct {
	Capacity int
	New func(id int) (*server.World, error)
	Chat func(*server.ChatEvent)
}
```

`Capacity` é o número de jogadores por sala; `New` cria o mundo da sala `id` (nunca repetido, nome único), e o que configurar nele deve passar por `World.Post`, pois roda antes de alguém chegar, com o gerenciador travado; `Chat`, se definido, ouve cada linha entregue numa sala.
