# auth

Login e contas, em modo híbrido: originais e não originais no mesmo servidor.

- Quem tem conta original é verificado na Mojang. Depois que o dono de um nick original joga uma vez, o nick fica protegido (a não ser que ele crie uma senha).
- Os demais usam `/registrar` e `/login`, numa sala separada, com 60 segundos.
- Skins: busca a do nick original e atende `/skin`.
- `Handoff`: passa um jogador já logado de um processo para outro numa atualização.

As contas ficam no PostgreSQL. A conexão é feita em segundo plano, então o servidor sobe mesmo com o banco fora do ar. Sem resposta da Mojang, um login original é recusado em vez de entrar sem verificação.

Liga-se por `guilan.Config.Accounts`. As linhas de comando carregam senha: não registre nem ecoe.

## Exemplo

Login híbrido e skins pelo pacote raiz:

```go
import (
	"github.com/ogudf/guilan"
	"github.com/ogudf/guilan/auth"
)

func contas(cfg *guilan.Config) {
	cfg.Accounts = &guilan.Accounts{DB: auth.DefaultDB(), Online: true}
}
```

Usando o serviço direto (chame fora das goroutines do jogo):

```go
import (
	"context"
	"log/slog"

	"github.com/ogudf/guilan/auth"
)

func login(ctx context.Context, log *slog.Logger) {
	store := auth.OpenStore(auth.DefaultDB(), log)
	defer store.Close()
	<-store.Ready()

	accounts := auth.NewAccounts(store, auth.NewMojang(auth.MojangConfig{}), log)
	gate := accounts.Gate("ana")
	_ = gate.Prompt(ctx)
	if r := gate.Command(ctx, "/registrar segredo123 segredo123"); r.Authenticated {
		log.Info("liberado")
	}
}
```

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Tipos

#### Account

```go
type Account struct {
	ID        uint      `gorm:"primaryKey"`
	Nick      string    `gorm:"column:nick;size:16;not null;uniqueIndex"`
	Hash      string    `gorm:"column:hash;size:100;not null"`
	PremiumID string    `gorm:"column:premium_id;size:32;not null;default:''"`
	CreatedAt time.Time `gorm:"column:criado_em;not null"`
}
```

Um login salvo: nick em minúsculas, hash bcrypt e `PremiumID` (UUID Mojang do dono original que criou a conta; vazio para não premium).

- `func (Account) TableName() string`  
  Nome da tabela (gorm).

#### Accounts

```go
type Accounts struct {
}
```

Implementa `/registrar`, `/login` e `/senha`.

- `func NewAccounts(store *Store, mojang *Mojang, log *slog.Logger) *Accounts`  
  Cria o serviço; `log` pode ser nil.
- `func (a *Accounts) Gate(nick string) *Gate`  
  Inicia a janela de 60 s de login do nick.
- `func (a *Accounts) Invite(ctx context.Context, p mcnet.Profile) (bool, error)`  
  Informa se `p` é um original verificado sem senha, que deve ser convidado a registrar a cada entrada.
- `func (a *Accounts) Owner(ctx context.Context, p mcnet.Profile, line string) Reply`  
  Trata `/registrar` e `/senha` de um jogador verificado pela Mojang. Bloqueia; nunca registre a linha em log.

#### Authenticator

```go
type Authenticator struct {
}
```

Modo online híbrido: depois que o dono de um nick original joga aqui, o nick precisa ser verificado pela Mojang, a menos que o dono tenha definido senha. Até lá, e para outros nomes, clientes não premium entram offline e fazem `/login`.

- `func NewAuthenticator(m *Mojang, store *Store, log *slog.Logger) *Authenticator`  
  Cria o autenticador híbrido; `store` nil desliga o login por senha de nicks originais.
- `func (a *Authenticator) Begin(ctx context.Context, name string, ip netip.Addr) (bool, error)`  
  Implementa `mcnet.Authenticator`, para clientes sem UUID.
- `func (a *Authenticator) BeginUUID(ctx context.Context, name string, ip netip.Addr, hint protocol.UUID) (bool, error)`  
  `Begin` com o UUID do LoginStart 1.19+ (zero se ausente). Sem resposta da Mojang o login é recusado.
- `func (a *Authenticator) OfflineProfile(ctx context.Context, name string, _ netip.Addr) (mcnet.Profile, error)`  
  Identidade de um login que não foi para verificação online. Um nick original mantém UUID e skin; `Online` fica false, então ainda precisa de `/login`.
- `func (a *Authenticator) Verify(ctx context.Context, name, serverHash string, ip netip.Addr) (mcnet.Profile, error)`  
  Implementa `mcnet.Authenticator`.

#### DBConfig

```go
type DBConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Database string
}
```

Onde fica o PostgreSQL.

- `func DefaultDB() DBConfig`  
  O banco local do projeto.

#### Gate

```go
type Gate struct {
}
```

Estado de login de um jogador não autenticado. Seguro em concorrência; `Prompt` e `Command` bloqueiam (banco, bcrypt) e rodam fora da goroutine do jogo.

- `func (g *Gate) Command(ctx context.Context, line string) Reply`  
  Trata uma linha digitada na sala de login. Contém a senha: nunca registre nem ecoe.
- `func (g *Gate) Prompt(ctx context.Context) protocol.Text`  
  Diz ao jogador qual comando usar.
- `func (g *Gate) Remaining() time.Duration`  
  Tempo restante para autenticar; em zero, expulse.

#### Handoff

```go
type Handoff struct {
	Server  string `gorm:"primaryKey"`
	Nick    string `gorm:"primaryKey;size:16"`
	IP      string `gorm:"not null"`
	Online  bool   `gorm:"not null"`
	Expires time.Time
}
```

Um jogador logado que um processo está enviando ao que o substitui.

#### Mojang

```go
type Mojang struct {
}
```

Cliente das APIs da Mojang, com cache e limite de taxa. Seguro em concorrência; não chame de goroutine de jogo.

- `func NewMojang(cfg MojangConfig) *Mojang`  
  Cria o cliente.
- `func (m *Mojang) Textures(ctx context.Context, name string) ([]protocol.Property, error)`  
  A skin assinada da conta original de `name`, ou nil. Bloqueia.

#### MojangConfig

```go
type MojangConfig struct {
	ProfileURLs []string
	SessionURL  string
	HTTP        *http.Client
}
```

Endpoints; valores zero são os oficiais (`ProfileURLs` tentadas em ordem, com o nome anexado).

#### Original

```go
type Original struct {
	Nick      string    `gorm:"column:nick;size:16;primaryKey"`
	PremiumID string    `gorm:"column:premium_id;size:32;not null"`
	CreatedAt time.Time `gorm:"column:criado_em;not null"`
}
```

Registra que o dono verificado de um nick já jogou aqui; a partir daí o nick é protegido.

- `func (Original) TableName() string`  
  Nome da tabela (gorm).

#### Reply

```go
type Reply struct {
	Message       protocol.Text
	Authenticated bool
	Kick          bool
	Registered    bool
}
```

Resultado de um comando: `Message` (vazia se não há o que dizer), `Authenticated` (libera da sala), `Kick` e `Registered` (senha salva, tire o convite).

#### SkinResult

```go
type SkinResult struct {
	Apply      bool
	Properties []protocol.Property
	Message    protocol.Text
}
```

Resultado do `/skin`; `Apply` manda trocar a aparência por `Properties` (nil = skin padrão).

#### Skins

```go
type Skins struct {
}
```

Restaurador de skins. Escolhas ficam só em memória; métodos bloqueiam na Mojang.

- `func NewSkins(m *Mojang, log *slog.Logger) *Skins`  
  Cria o restaurador; `log` pode ser nil.
- `func (s *Skins) Command(ctx context.Context, player string, own []protocol.Property, arg string) SkinResult`  
  Executa `/skin <arg>`: um nick, `reset` ou `atualizar`.
- `func (s *Skins) Resolve(ctx context.Context, player string, own []protocol.Property) []protocol.Property`  
  As propriedades de skin que o jogador deve usar; `own` são as do perfil de login. Em falha devolve `own`.

#### Store

```go
type Store struct {
}
```

Guarda as contas. Conecta em segundo plano com tentativas, então o servidor sobe mesmo sem PostgreSQL.

- `func OpenStore(cfg DBConfig, log *slog.Logger) *Store`  
  Começa a conectar; `log` pode ser nil.
- `func (s *Store) Close()`  
  Para de conectar e fecha o pool.
- `func (s *Store) DB() *gorm.DB`  
  O pool de conexões; nil até `Ready`.
- `func (s *Store) HandOff(ctx context.Context, server, nick string, ip netip.Addr, online bool) error`  
  Registra que `nick`, logado de `ip`, vai chegar em `server`.
- `func (s *Store) Ready() <-chan struct{}`  
  Fecha quando o banco e a tabela existem.
- `func (s *Store) TakeHandOff(ctx context.Context, server, nick string, ip netip.Addr) (online, ok bool)`  
  Consome o registro de `HandOff`; `ok` false se não houver um válido.

### Constantes

```go
const (
	LoginTimeout = 60 * time.Second
	MaxAttempts = 5
)
```

Tempo máximo na sala de login e número de tentativas erradas que desconecta.

```go
const FallbackWindow = 60 * time.Second
```

Por quanto tempo, após um login original falho, o mesmo nome e IP recebem a tela de senha.

```go
const SkinCooldown = 10 * time.Second
```

Intervalo mínimo entre trocas de `/skin`.

### Variáveis

```go
var (
	ErrUnavailable = errors.New("auth: database unavailable")
	ErrExists = errors.New("auth: account already exists")
)
```

Banco inacessível agora, e nick já registrado.
