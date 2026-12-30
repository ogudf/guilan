# anticheat

Checagens no servidor contra clientes modificados. Nada que vem do cliente é aceito sem conferir: a resposta de cada checagem é aplicar, cancelar, devolver o jogador ou expulsar.

Cobre KillAura, alcance, autoclicker, voo, velocidade, step, timer/blink, noclip, anti-knockback, colocação e quebra rápidas e cliques de inventário.

Há um `Player` por conexão. O histórico de posições (`History`) serve para compensar o ping na hora de validar um golpe. `DefaultConfig` é tolerante a lag.

O motor faz a ligação sozinho com `Config.AntiCheat`. Se o seu jogo dá velocidade, voo ou ferramentas próprias, informe em `Config.Movement` e `Config.BreakTime`, senão o jogador honesto é punido.

## Exemplo

```go
import (
	"log"
	"time"

	"github.com/ogudf/guilan/anticheat"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/world"
)

func conexao(w *world.World, mv *protocol.PlayerMove) {
	ac := anticheat.NewPlayer(nil, func(v anticheat.Violation) {
		log.Println(v.Check, v.Level, v.Detail)
	})
	ac.Teleport(protocol.Vec3{Y: 64}, 1)
	ac.TeleportConfirm(1)

	res := ac.Move(time.Now(), w, mv)
	switch {
	case res.Ignore:
	case res.Action == anticheat.Kick:
		// desconectar
	case res.Action == anticheat.Correct:
		// teleportar para res.SetBack
	default:
		// aplicar o movimento, usando res.OnGround
	}
}
```

No servidor pronto, `guilan.Config.AntiCheat` faz essa ligação.

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Tipos

#### Action

```go
type Action int
```

O que quem chama deve fazer.

```go
const (
	OK Action = iota
	Correct
	Kick
)
```

`OK` segue; `Correct` cancela a ação (ou teleporta de volta, no movimento); `Kick` desconecta (e cancela).

#### Attack

```go
type Attack struct {
	Target        int32
	Eye           protocol.Vec3
	History       *History
	Width, Height float64
	Reach         float64
}
```

Descreve um ataque (`UseEntity`): alvo, olho do atacante no servidor, histórico de posições e hitbox do alvo, e alcance com folga (0 = `Config.MaxReach`).

#### Check

```go
type Check int
```

Identifica uma detecção.

```go
const (
	KillAura Check = iota
	Reach
	AutoClicker
	Fly
	Speed
	Step
	Timer
	NoClip
	AntiKnockback
	Place
	Break
	Inventory
)
```

As detecções: mira/visão/vários alvos (`KillAura`), alcance, autoclicker, voo (inclui planar, Jesus, spider), velocidade, degrau, timer (inclui blink), noclip, antiknockback, colocar (scaffold), quebrar (nuker) e inventário.

- `func (c Check) String() string`  
  Nome da detecção.

#### Config

```go
type Config struct {
	Enabled        bool
	MaxReach       float64
	MaxBlockReach  float64
	AimSlack       float64
	MaxCPS         float64
	MaxSpeed       float64
	MaxSpeedBurst  float64
	TimerSlack     time.Duration
	TimerCredit    time.Duration
	LagWindow      time.Duration
	MaxPing        time.Duration
	KnockbackGrace time.Duration
	Limits         [checkCount]Limit
}
```

Os limiares: alcances (`MaxReach` e `MaxBlockReach`, do olho à hitbox), folga da mira (`AimSlack`), `MaxCPS`, velocidade horizontal média (`MaxSpeed`) e de um tick (`MaxSpeedBurst`) em blocos por tick, folga e crédito do timer, janela extra de histórico (`LagWindow`), teto da compensação de ping (`MaxPing`), graça após empurrão e os `Limits` por detecção.

- `func DefaultConfig() Config`  
  Ajustada para tolerar lag.

#### History

```go
type History struct {
}
```

Posições recentes de uma entidade, para compensar lag. Pertence à goroutine dona da entidade.

- `func (h *History) Add(now time.Time, pos protocol.Vec3)`  
  Registra uma posição; chame uma vez por tick.
- `func (h *History) Since(t time.Time) []protocol.Vec3`  
  Posições válidas a partir de `t`.

#### Limit

```go
type Limit struct {
	Correct float64
	Alert   float64
	Kick    float64
	Decay   float64
}
```

Comportamento do nível de violação de uma detecção: a partir de quanto corrige, alerta e expulsa (`Kick` 0 = nunca), e quanto é perdoado por segundo (`Decay`).

#### MoveResult

```go
type MoveResult struct {
	Action  Action
	Ignore  bool
	SetBack protocol.Vec3
	Landed float64
	OnGround bool
	Hover bool
	Dropped bool
}
```

O que fazer com um pacote de movimento. `Ignore`: esperando confirmação de teleporte, não aplique. `SetBack`: para onde teleportar se `Action` não for `OK`. `Landed`: distância de queda ao pousar, para calcular o dano. `OnGround`: use no lugar da flag do cliente. `Hover`: está sobre bloco que só o cliente tem, reenvie os blocos em volta. `Dropped`: `SetBack` é o chão abaixo, não a última posição.

#### Movement

```go
type Movement struct {
	Flying      bool
	SpeedFactor float64
	JumpBoost   int
	SlowFall    bool
	Using       bool
	Gliding     bool
	Boosting    bool
	Levitating  bool
}
```

O que o servidor sabe das habilidades do jogador: voo (desliga a física), fator de velocidade (0 = 1), pulo (amplificador+1), queda lenta, usando item, planando, com foguete e levitando.

#### Player

```go
type Player struct {
}
```

Estado de uma conexão.

- `func NewPlayer(cfg func() Config, report func(Violation)) *Player`  
  Cria o estado. `cfg` nil usa o padrão; `report` nil descarta. `report` roda na goroutine que chamou, já destravado.
- `func (p *Player) Attack(now time.Time, w World, a Attack) Action`  
  Valida um golpe; aplique dano só se for `OK`.
- `func (p *Player) Click(now time.Time, click *protocol.ClickWindow) Action`  
  Valida um clique de inventário; reenvie a janela se não for `OK`.
- `func (p *Player) DigCancel()`  
  Encerra a mineração sem quebrar.
- `func (p *Player) DigFinish(now time.Time, w World, eye, look protocol.Vec3, pos protocol.BlockPos) Action`  
  Valida um bloco terminado; restaure se não for `OK`. A mira precisa estar no bloco.
- `func (p *Player) DigStart(now time.Time, w World, eye, look protocol.Vec3, pos protocol.BlockPos, need time.Duration) Action`  
  Registra o começo da mineração; `need` é o tempo vanilla com a ferramenta (0 = instantâneo), `look` a direção do olhar.
- `func (p *Player) Interact(now time.Time, w World, eye protocol.Vec3, target world.AABB) Action`  
  Valida um clique direito na entidade com essa hitbox.
- `func (p *Player) Level(c Check) float64`  
  Nível atual de violação.
- `func (p *Player) Move(now time.Time, w World, mv *protocol.PlayerMove) (res MoveResult)`  
  Confere um pacote de movimento. Os limites são por pacote (por tick do cliente), então rajadas após lag são julgadas como jogo normal.
- `func (p *Player) Place(now time.Time, w World, eye, look protocol.Vec3, pos protocol.BlockPos, face protocol.Face) Action`  
  Valida colocar ou usar um bloco contra a face `face` de `pos`.
- `func (p *Player) SetMovement(m Movement)`  
  Atualiza habilidades e efeitos; a inércia ao fim de um efeito é absorvida pelos limites.
- `func (p *Player) SetPing(d time.Duration)`  
  Define o ping medido.
- `func (p *Player) SetSprinting(v bool)`  
  Espelha o `EntityAction`.
- `func (p *Player) Swing(now time.Time) Action`  
  Registra um balanço de braço; o resultado só importa para cliques.
- `func (p *Player) Teleport(pos protocol.Vec3, id int32)`  
  Registra um teleporte do servidor: movimento é ignorado até `TeleportConfirm(id)`.
- `func (p *Player) TeleportConfirm(id int32)`  
  Encerra a espera iniciada por `Teleport`.
- `func (p *Player) Use(now time.Time) Action`  
  Valida o clique direito com o item na mão; descarte se não for `OK`.
- `func (p *Player) Velocity(now time.Time, v protocol.Vec3)`  
  Registra empurrão ou velocidade imposta pelo servidor (blocos/tick).

#### Violation

```go
type Violation struct {
	Check  Check
	Level  float64
	Detail string
	Alert  bool
	Kick   bool
}
```

O que é reportado aos operadores; `Alert` indica que o nível acabou de cruzar o limiar de alerta.

#### World

```go
type World interface {
	Block(protocol.BlockPos) uint16
	Collides(world.AABB) bool
	Raycast(from, dir protocol.Vec3, maxDist float64) (world.Hit, bool)
}
```

O que as checagens leem; `*world.World` implementa.

### Funções

- `func CanSee(w World, eye protocol.Vec3, b protocol.BlockPos, f protocol.Face) bool`  
  Informa se um olho em `eye` enxerga a face `f` do bloco `b` (ou qualquer face, se `f` for negativa).
