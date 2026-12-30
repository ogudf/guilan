# combat

Regras de combate prontas: dano com armadura, empurrão, fogo, queda, desgaste e tempo de combate.

## Exemplo

```go
import (
	"github.com/ogudf/guilan/combat"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

func setup(s *server.Server) {
	fights := combat.Attach(s, combat.Options{
		FallDamage: true,
		Wear:       true,
		Died: func(v *server.Entity, killer *server.Player, shares map[protocol.UUID]float64) {
			if killer != nil {
				killer.Message(protocol.T("Você venceu a luta"))
			}
		},
	})
	_ = fights
}

// espinhos: na goroutine do mundo do jogador
func espinhos(fights *combat.Manager, p *server.Player) {
	fights.Hurt(p.Entity, combat.Hit{Amount: 2, From: p.Location().Vec3, Knockback: 0.4})
}
```

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Tipos

#### Hit

```go
type Hit struct {
	Amount    float64
	Source    *server.Entity
	Kind      items.DamageSource
	From      protocol.Vec3
	Knockback float64
	Fire      int
	Axe       bool
}
```

Uma aplicação de dano. `Amount` é antes da armadura; `Source` é nil para o ambiente; `Kind` é o tipo de dano; `From` é de onde veio (empurrão e escudo); `Knockback` é a força para longe de `From`; `Fire` são os ticks em chamas; `Axe` desativa o escudo.

#### Manager

```go
type Manager struct {
}
```

Cuida das lutas de um servidor.

- `func Attach(s *server.Server, opt Options) *Manager`  
  Registra os hooks. Chame no `Setup`, antes dos seus hooks de `Attack`. Passa a controlar o dano corpo a corpo nos mundos ativos.
- `func (c *Manager) Hurt(v *server.Entity, h Hit) bool`  
  Aplica um golpe pelas regras e informa se causou dano.
- `func (c *Manager) Ignite(e *server.Entity, ticks int)`  
  Põe a entidade em chamas por `ticks`; ela perde vida a cada segundo.
- `func (c *Manager) InCombat(p *server.Player) bool`  
  Informa se o jogador ainda está em combate.
- `func (c *Manager) Reset(e *server.Entity)`  
  Encerra a luta de uma entidade (após um respawn, por exemplo). Como os outros métodos, chame na goroutine do mundo da entidade.

#### Options

```go
type Options struct {
	Active func(*server.World) bool
	CanHurt func(attacker, victim *server.Entity) bool
	Dealt func(attacker, victim *server.Entity) float64
	Taken func(victim *server.Entity) float64
	FallDamage bool
	Wear bool
	Combat int
	Died func(victim *server.Entity, killer *server.Player, shares map[protocol.UUID]float64)
}
```

Tudo é opcional; as funções rodam na goroutine do mundo da luta. `Active` escolhe os mundos (nil = todos); `CanHurt` recusa lutas (times, zonas seguras); `Dealt` e `Taken` multiplicam o dano antes e depois da armadura (0 vale 1); `FallDamage` liga o dano de queda; `Wear` gasta armas e armaduras; `Combat` é por quantos ticks o jogador conta como em combate (0 = 5 s); `Died` avisa cada morte: `killer` é o último que acertou durante o combate (ou nil) e `shares` a fração do dano de cada atacante. Curar ou renascer é com o jogo.
