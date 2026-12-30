# net

A camada de rede (pacote `mcnet`): enquadramento, compressão, criptografia, handshake, ping da lista de servidores, login, anúncio na LAN e as goroutines de cada conexão. Não sabe nada de jogo.

O que é decidido fora entra por interfaces: `Authenticator` (como verificar um login), `Guard` (antibot) e `Backend` (o servidor de jogo). Conexões abusivas são isoladas numa thread de baixa prioridade, e um cliente lento demais para receber é desconectado.

## Exemplo

O pacote se chama `mcnet`. Normalmente quem o usa é o `server` e o `guilan`:

```go
import (
	"time"

	mcnet "github.com/ogudf/guilan/net"
	"github.com/ogudf/guilan/server"
)

func escuta(s *server.Server) error {
	l, err := mcnet.Listen(":25565", mcnet.Config{
		Backend: s,
		Options: func() mcnet.Options {
			return mcnet.Options{MOTD: "[green:Meu servidor]", MaxPlayers: 50, CompressionThreshold: 256}
		},
	})
	if err != nil {
		return err
	}
	defer l.Close(5 * time.Second)
	return nil
}
```

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Tipos

#### Action

```go
type Action int
```

Decisão de um `Guard`.

```go
const (
	Allow Action = iota
	Deny
	Reconnect
)
```

Permitir, negar, ou recusar pedindo para entrar de novo (`Reconnect`).

#### Authenticator

```go
type Authenticator interface {
	Begin(ctx context.Context, name string, ip netip.Addr) (online bool, err error)
	Verify(ctx context.Context, name, serverHash string, ip netip.Addr) (Profile, error)
}
```

Decide como cada login é verificado. Métodos rodam concorrentes nas goroutines de conexão e respeitam `ctx`. `Begin` diz se o nome precisa de verificação online (um `*KickError` recusa); `Verify` roda depois da criptografia e chama hasJoined.

#### Backend

```go
type Backend interface {
	Status() StatusInfo
	ReserveName(name string) (release func(), ok bool)
	Join(s *Session, p Profile, release func()) (Receiver, error)
}
```

O servidor do jogo. `ReserveName` reserva um nome até `release`; `Join` entrega a sessão logada, e em caso de sucesso o backend passa a dever chamar `release`.

#### Config

```go
type Config struct {
	Backend Backend
	Auth    Authenticator
	Guard   Guard
	Options func() Options
	Log     *slog.Logger
	ReusePort bool
	Listener net.Listener
	Resume func(ctx context.Context, name string, ip netip.Addr) (online, ok bool)
}
```

Liga um `Listener`: `Backend`, `Auth` (nil = `Offline`), `Guard` (nil = `NopGuard`), `Options`, `Log`, `ReusePort` (outro processo pode ouvir a mesma porta, Linux), `Listener` pronto, e `Resume` (avaliza quem chega transferido, sem os limites de login).

#### Guard

```go
type Guard interface {
	Accept(ip netip.Addr) Verdict
	Status(ip netip.Addr) Verdict
	LoginStart(ip netip.Addr, name string) Verdict
	Joined(s *Session)
	Closed(ip netip.Addr)
}
```

Hook do antibot; métodos concorrentes e baratos. `Accept` a cada conexão TCP, `Status` para pings, `LoginStart` antes de qualquer trabalho, `Joined` ao entrar, `Closed` para cada `Accept` permitido.

#### KickError

```go
type KickError struct{ Reason protocol.Text }
```

Erro cuja mensagem é mostrada ao jogador.

- `func (e *KickError) Error() string`  
  Texto do erro.

#### Listener

```go
type Listener struct {
}
```

Aceita conexões Minecraft.

- `func Listen(addr string, cfg Config) (*Listener, error)`  
  Começa a aceitar em `addr`.
- `func (l *Listener) Addr() net.Addr`  
  Endereço em uso.
- `func (l *Listener) Close(timeout time.Duration)`  
  Para de aceitar, espera as sessões escoarem até `timeout` e corta o resto.
- `func (l *Listener) StopAccepting()`  
  Fecha o socket de escuta; sessões continuam.
- `func (l *Listener) Threads() ThreadStats`  
  Estado das threads de grupo.

#### NopGuard

```go
type NopGuard struct{}
```

Permite tudo.

- `func (NopGuard) Accept(netip.Addr) Verdict`  
  Implementa `Guard`.
- `func (NopGuard) Closed(netip.Addr)`  
  Implementa `Guard`.
- `func (NopGuard) Joined(*Session)`  
  Implementa `Guard`.
- `func (NopGuard) LoginStart(netip.Addr, string) Verdict`  
  Implementa `Guard`.
- `func (NopGuard) Status(netip.Addr) Verdict`  
  Implementa `Guard`.

#### Offline

```go
type Offline struct{}
```

Aceita todos sem verificação.

- `func (Offline) Begin(context.Context, string, netip.Addr) (bool, error)`  
  Implementa `Authenticator`.
- `func (Offline) Verify(context.Context, string, string, netip.Addr) (Profile, error)`  
  Implementa `Authenticator`.

#### OfflineProfiler

```go
type OfflineProfiler interface {
	OfflineProfile(ctx context.Context, name string, ip netip.Addr) (Profile, error)
}
```

Fornece a identidade de quem não será verificado online; o perfil nunca é `Online`.

#### Options

```go
type Options struct {
	MOTD string
	TabAvatars           bool
	MaxPlayers           int
	OnePerIP             bool
	LAN                  bool
	CompressionThreshold int
}
```

Lidas a cada uso, podem mudar em execução: `MOTD` (marcação `[cor:texto]`), `TabAvatars` (criptografa também não verificados, para as cabeças no Tab, 1.20.5+), `MaxPlayers`, `OnePerIP`, `LAN` e `CompressionThreshold` (<0 desliga).

#### Profile

```go
type Profile struct {
	Name       string
	UUID       protocol.UUID
	Properties []protocol.Property
	Online     bool
}
```

Identidade autenticada ou offline; `Online` = verificada pela Mojang.

#### Receiver

```go
type Receiver interface {
	Filter(p protocol.Packet) bool
	Packet(p protocol.Packet) bool
	SetIsolated(bool)
	Closed()
}
```

Consome os pacotes de uma sessão, todos chamados na thread do grupo, sem bloquear. `Filter` roda por pacote (false descarta); `Packet` enfileira (false = fila cheia); `SetIsolated` avisa que está sendo limitado; `Closed` é chamado exatamente uma vez.

#### Session

```go
type Session struct {
}
```

Conexão em estado de jogo: uma goroutine lê, outra escreve, e codificação roda na thread do grupo.

- `func (s *Session) Address() (host string, port uint16)`  
  Endereço do servidor que o cliente usou.
- `func (s *Session) Close()`  
  Derruba a conexão; pode chamar várias vezes.
- `func (s *Session) Done() <-chan struct{}`  
  Fecha quando a sessão acaba.
- `func (s *Session) Encrypted() bool`  
  Conexão criptografada.
- `func (s *Session) IP() netip.Addr`  
  IP remoto.
- `func (s *Session) Isolated() bool`  
  Roda numa thread própria de baixa prioridade.
- `func (s *Session) Kick(reason protocol.Text)`  
  Desconecta com motivo.
- `func (s *Session) Penalize(points int)`  
  Conta abuso; pontos demais em um segundo isolam a sessão.
- `func (s *Session) Protocol() int32`  
  Versão de protocolo.
- `func (s *Session) Rebind(r Receiver)`  
  Passa os pacotes a outro `Receiver` (mudança de servidor). Confira `Done` depois.
- `func (s *Session) Resumed() bool`  
  Login avalizado por `Config.Resume`.
- `func (s *Session) Send(p protocol.Packet) bool`  
  Enfileira sem bloquear; cliente lento demais é desconectado. Seguro em concorrência.
- `func (s *Session) Transfer(kick protocol.Text) bool`  
  Manda o cliente ao mesmo endereço de novo; false para clientes antes de 1.20.5.
- `func (s *Session) TransferPort(port uint16, kick protocol.Text) bool`  
  `Transfer` para outra porta.
- `func (s *Session) TransferTo(host string, port uint16, kick protocol.Text) bool`  
  Para outro host e porta.

#### StatusInfo

```go
type StatusInfo struct {
	Online int
	Sample []Profile
}
```

Parte dinâmica do ping.

#### ThreadStats

```go
type ThreadStats struct {
	Groups, Isolated, Sessions int
}
```

Grupos, isolados e sessões.

#### UUIDBeginner

```go
type UUIDBeginner interface {
	BeginUUID(ctx context.Context, name string, ip netip.Addr, uuid protocol.UUID) (online bool, err error)
}
```

Substitui `Begin` recebendo o UUID que o cliente 1.19+ alega (não verificado).

#### Verdict

```go
type Verdict struct {
	Action Action
	Reason protocol.Text
}
```

O que um `Guard` devolve; `Reason` é mostrada em `Deny` e `Reconnect`.

### Funções

- `func Kick(msg string) error`  
  Cria um `KickError` com texto vermelho.
- `func LANMessage(motd string, port int) string`  
  Datagrama do "Abrir para LAN".
- `func ListenFrom(addr string, shared bool) (net.Listener, error)`  
  Ouve em `addr` ou na próxima porta livre. Com `shared`, usa SO_REUSEPORT, e porta assim ocupada por outro processo conta como livre.
- `func NewCFB8(b cipher.Block, iv []byte, decrypt bool) cipher.Stream`  
  O stream de cifra do protocolo.
- `func ReadFrame(r *bufio.Reader, threshold, limit int) ([]byte, error)`  
  Lê e descomprime um pacote de até `limit` bytes.
- `func ServerHash(serverID string, secret, pubDER []byte) string`  
  O SHA-1 hexadecimal com sinal usado por hasJoined.
- `func ValidName(n string) bool`  
  Informa se o nick é aceitável.
- `func WriteFrame(w io.Writer, data []byte, threshold int) error`  
  Escreve um pacote.

### Constantes

```go
const GroupSize = 6
```

Quantas sessões dividem uma thread.
