# mobs

Comportamentos prontos para entidades: perseguir, seguir um caminho, renascer e mostrar vida.

## Exemplo

```go
import (
	"github.com/ogudf/guilan/mobs"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

// na goroutine do mundo
func zumbi(w *server.World) (stop func()) {
	return mobs.Respawn(w, 100, func() *server.Entity {
		e := w.Spawn(server.NewEntity("zombie", protocol.At(0, 64, 0)))
		mobs.Chaser{
			Speed:   0.2,
			Name:    protocol.T("Zumbi"),
			Recover: true,
			Hit: func(mob *server.Entity, t *server.Player) {
				t.Damage(2, mob)
			},
		}.Start(e)
		return e
	})
}
```

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Tipos

#### Chaser

```go
type Chaser struct {
	Area  world.AABB
	Home  protocol.Vec3
	Sight float64
	Speed float64
	Reach float64
	Every int
	Target func(*server.Player) bool
	Hit func(mob *server.Entity, target *server.Player)
	Recover bool
	Name protocol.Text
}
```

Persegue o jogador mais próximo na sua área e o ataca. `Area` vazia = qualquer lugar dentro de `Sight` (0 = 16 blocos); `Home` é para onde volta se sair da área; `Speed` em blocos por tick; `Reach` 0 = 1,8; `Every` ticks entre golpes (0 = 1 s); `Target` filtra quem é caçado (nil = sobrevivência ou aventura); `Hit` (obrigatório) fere o alvo; `Recover` recupera a vida sem alvo; `Name` mostra nome e vida acima do mob.

- `func (c Chaser) Start(e *server.Entity)`  
  Faz `e` se comportar assim, substituindo o `Tick`. Precisa de física; recebe `server.MobPhysics` se não tiver.

### Funções

- `func Follow(e *server.Entity, speed float64, points []protocol.Vec3, done func())`  
  Move `e` pelos pontos em linha reta, ignorando paredes, a `speed` blocos por tick, e chama `done`. Substitui o `Tick` da entidade, que é devolvido no fim.
- `func HealthTag(e *server.Entity, name protocol.Text)`  
  Escreve "nome · vida❤" sobre uma entidade.
- `func Respawn(w *server.World, ticks int, spawn func() *server.Entity) (stop func())`  
  Cria um mob e outro `ticks` depois que cada um morre, até `stop`.
