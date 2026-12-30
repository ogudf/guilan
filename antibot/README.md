# antibot

Segura enxurradas de conexões antes que cheguem ao jogo.

- limites de conexão por IP e globais, com modo de ataque e banimentos temporários em memória;
- verificação de queda: o jogador novo é solto no vazio e precisa cair como um cliente de verdade cairia (`Verifier`). Conta ticks do cliente, então lag não reprova ninguém;
- chat e comandos (menos login) só depois de andar um pouco (`Gate`);
- vigia de movimento o jogo inteiro (`Monitor`): no ar o jogador tem de cair com a gravidade do cliente, precisa continuar mandando a posição e, em ataque, obedecer a um empurrão leve (um pulinho visível);
- bloqueio do mesmo texto longo repetido por muitas contas.

`guilan.Start` usa o pacote quando `Config.AntiBot` é definido. `DefaultConfig` tem limites bem acima do que um jogador real faz, e ninguém fica isento: para liberar localhost e redes locais, use `c.Allow = antibot.DefaultAllow()`.

## Exemplo

Com o pacote raiz, basta `Config.AntiBot`:

```go
import (
	"github.com/ogudf/guilan"
	"github.com/ogudf/guilan/antibot"
)

func ligar(cfg *guilan.Config) {
	cfg.AntiBot = func() antibot.Config {
		c := antibot.DefaultConfig()
		c.Enabled = true
		c.ConnPerIP = 3
		c.Allow = antibot.DefaultAllow()
		return c
	}
}
```

Usando as peças direto:

```go
import (
	"net/netip"
	"time"

	"github.com/ogudf/guilan/antibot"
)

func pecas(ip netip.Addr, ys []float64) {
	guard := antibot.New(nil)
	guard.Ban(ip, time.Hour)
	guard.Unban(ip)

	var v antibot.Verifier
	for _, y := range ys {
		if v.Move(y) == antibot.Passed {
			guard.Verified(ip)
			break
		}
	}
}
```

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Tipos

#### Config

```go
type Config struct {
	Enabled bool
	ConnPerIP          int
	ConnRate           float64
	ConnBurst          float64
	StatusRate         float64
	StatusBurst        float64
	LoginRate          float64
	LoginBurst         float64
	GlobalLoginRate    float64
	GlobalLoginBurst   float64
	AttackLogins       int
	AttackWindow       time.Duration
	AttackCalm         time.Duration
	PingMemory         time.Duration
	ReconnectWindow    time.Duration
	Strikes            int
	BanTime            time.Duration
	RegistrationsPerIP int
	DuplicateAccounts  int
	DuplicateWindow    time.Duration
	MovementStrikes    int
	MovementWindow     time.Duration
	MovementSilence    time.Duration
	ProbeEvery         time.Duration
	Allow              []netip.Prefix
}
```

Os limites; valor numérico zero desliga o limite. Por IP: conexões simultâneas (`ConnPerIP`), conexões, pings e logins por segundo (`*Rate`/`*Burst`); `GlobalLogin*` soma todos os IPs. Modo ataque: `AttackLogins` tentativas em `AttackWindow` o ligam, `AttackCalm` de calma o desliga, `PingMemory` é quão recente precisa ser o ping e `ReconnectWindow` o prazo para entrar de novo. `Strikes` recusas em um minuto banem o IP por `BanTime`. `RegistrationsPerIP` é por hora; `DuplicateAccounts` contas mandando o mesmo texto em `DuplicateWindow` o bloqueiam. `MovementStrikes` quedas fora da gravidade em `MovementWindow`, ou `MovementSilence` sem mandar posição, removem o jogador; `ProbeEvery` é o intervalo do empurrão de teste em modo ataque. `Allow` isenta de tudo.

- `func DefaultConfig() Config`  
  Limites muito acima do que um jogador real faz.

#### Gate

```go
type Gate struct {
}
```

Bloqueia chat e comandos (menos o login) até o jogador andar. O valor zero está fechado. Não é seguro para uso concorrente.

- `func (g *Gate) Allows(line string) bool`  
  Informa se a linha pode ser processada.
- `func (g *Gate) IsOpen() bool`  
  Informa se o jogador já andou ou se chamaram `Open`.
- `func (g *Gate) Move(x, y, z float64)`  
  Alimenta uma posição; andar meio bloco na horizontal abre o portão.
- `func (g *Gate) Open()`  
  Dispensa a caminhada de quem já a fez.

#### Monitor

```go
type Monitor struct {
}
```

Vigia o movimento de um jogador durante toda a sessão. O valor zero está pronto. Não é seguro para uso concorrente.

- `func (m *Monitor) Check(c Config, now time.Time, ping time.Duration) Verdict`  
  Checagens por tempo (silêncio e sonda); chame a cada tique em que se espera movimento.
- `func (m *Monitor) Hold(until time.Time)`  
  Suspende a checagem de gravidade até lá.
- `func (m *Monitor) Idle(now time.Time)`  
  Não se espera movimento: montado, morto ou preso.
- `func (m *Monitor) Move(c Config, now time.Time, w Terrain, pos protocol.Vec3, free bool, held func() bool) Verdict`  
  Recebe uma posição aceita. `free` dispensa a física (voo, efeitos); `held` diz se algo que não é bloco segura o jogador.
- `func (m *Monitor) Probe(c Config, now time.Time, ping time.Duration, w Terrain) (protocol.Vec3, bool)`  
  Diz se é hora de empurrar o jogador, e com que velocidade.
- `func (m *Monitor) Push(now time.Time, ping time.Duration)`  
  Registra uma velocidade enviada pelo servidor.
- `func (m *Monitor) Reset()`  
  Esquece a trajetória, após teleporte ou set back.
- `func (m *Monitor) Seen(now time.Time)`  
  Registra que chegou um pacote de posição.

#### Terrain

```go
type Terrain interface {
	Block(protocol.BlockPos) uint16
	Collides(world.AABB) bool
}
```

O que o `Monitor` lê; `*world.World` implementa.

#### Verdict

```go
type Verdict int

const (
	Fine Verdict = iota
	Suspect
	Bot
)
```

Tudo certo, reenviar os blocos em volta (o cliente pode ver um que não existe) ou remover o jogador.

#### Guard

```go
type Guard struct {
}
```

Seguro para uso concorrente.

- `func New(cfg func() Config) *Guard`  
  Cria um `Guard`. `cfg` é lida a cada chamada (nil = padrão), então mudanças valem em execução.
- `func (g *Guard) Accept(ip netip.Addr) mcnet.Verdict`  
  Implementa `mcnet.Guard`. Cada permissão é compensada por `Closed`.
- `func (g *Guard) Attack() bool`  
  Informa se o modo ataque está ligado.
- `func (g *Guard) Exempt(ip netip.Addr) bool`  
  Informa que nenhuma checagem vale para o IP.
- `func (g *Guard) Failed(ip netip.Addr)`  
  Registra que o jogador não se moveu como um cliente real: conta uma recusa e exige a checagem de queda na volta.
- `func (g *Guard) Ban(ip netip.Addr, d time.Duration)`  
  Bloqueia um IP por `d`.
- `func (g *Guard) Chat(ip netip.Addr, name, msg string) bool`  
  Informa se a mensagem pode aparecer: o mesmo texto longo vindo de muitas contas é bloqueado. Saudações curtas nunca são.
- `func (g *Guard) Closed(ip netip.Addr)`  
  Implementa `mcnet.Guard`.
- `func (g *Guard) Joined(*mcnet.Session)`  
  Implementa `mcnet.Guard`. O jogo consulta `NeedsVerification` e alimenta um `Verifier`.
- `func (g *Guard) LoginStart(ip netip.Addr, _ string) mcnet.Verdict`  
  Implementa `mcnet.Guard`.
- `func (g *Guard) NeedsVerification(ip netip.Addr) bool`  
  Informa se quem acabou de entrar desse IP precisa passar pela checagem de queda antes do spawn.
- `func (g *Guard) Register(ip netip.Addr) bool`  
  Informa se o IP pode criar mais uma conta, e a conta.
- `func (g *Guard) SetMode(m Mode)`  
  Força ou libera o modo ataque (painel).
- `func (g *Guard) Stats() Stats`  
  Cópia dos contadores.
- `func (g *Guard) Status(ip netip.Addr) mcnet.Verdict`  
  Implementa `mcnet.Guard`.
- `func (g *Guard) Unban(ip netip.Addr)`  
  Remove um bloqueio.
- `func (g *Guard) Verified(ip netip.Addr)`  
  Registra que o IP passou na checagem.

#### Mode

```go
type Mode int
```

Força o modo ataque ligado ou desligado.

```go
const (
	Auto Mode = iota
	ForceOn
	ForceOff
)
```

`Auto` decide sozinho; `ForceOn` e `ForceOff` forçam.

#### Result

```go
type Result int
```

Resultado de um passo da verificação.

```go
const (
	Pending Result = iota
	Passed
	Failed
)
```

Ainda verificando, passou ou falhou.

#### Stats

```go
type Stats struct {
	Refused uint64
	Attack  bool
	Blocked map[netip.Addr]time.Time
}
```

Contadores do painel: recusas, se há ataque e IPs (ou /64) banidos com a expiração.

#### Verifier

```go
type Verifier struct {
}
```

Confere se quem entra cai como um cliente real. Teleporte o jogador para o alto de uma área vazia e passe cada posição recebida depois do `TeleportConfirm`, começando pela do próprio teleporte.

- `func (v *Verifier) Move(y float64) Result`  
  Consome o `y` de um pacote de posição. Conta ticks do cliente, não tempo de relógio, então lag não importa. O tempo limite é por sua conta.

### Funções

- `func DefaultAllow() []netip.Prefix`  
  Localhost e redes privadas.
