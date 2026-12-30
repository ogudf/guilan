# regions

Áreas do mundo que reagem à entrada, saída e passos dos jogadores.

## Exemplo

```go
import (
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/regions"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/world"
)

func arena(set *regions.Set, w *server.World) (remove func()) {
	return set.Add(w, regions.Region{
		Box: world.AABB{Min: protocol.Vec3{X: -10, Y: 60, Z: -10}, Max: protocol.Vec3{X: 10, Y: 80, Z: 10}},
		CanEnter: func(p *server.Player) (bool, protocol.Text) {
			return p.Name() == "vip", protocol.T("Só VIP")
		},
		Enter: func(p *server.Player) { p.Message(protocol.T("Bem-vindo à arena")) },
	})
}

// no Setup: set := regions.Attach(s)
```

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Tipos

#### Region

```go
type Region struct {
	Box world.AABB
	CanEnter, CanLeave func(p *server.Player) (ok bool, why protocol.Text)
	Enter, Leave       func(p *server.Player)
	Step func(p *server.Player, block protocol.BlockPos)
}
```

Uma caixa de um mundo; só `Box` é obrigatório e as funções rodam na goroutine do mundo. `CanEnter`/`CanLeave` recusam atravessar a borda andando (`why`, se não vazio, aparece acima da hotbar; teleportes nunca são recusados); `Enter`/`Leave` avisam a travessia; `Step` roda uma vez por bloco pisado dentro da região.

- `func (r *Region) Contains(v protocol.Vec3) bool`  
  Informa se `v` está na região.

#### Set

```go
type Set struct {
}
```

Guarda as regiões de um servidor.

- `func Attach(s *server.Server) *Set`  
  Registra os hooks; chame no `Setup`.
- `func (s *Set) Add(w *server.World, r Region) (remove func())`  
  Vigia uma região de `w` até `remove` ser chamado.
