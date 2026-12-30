# moderation

Cargos (console, admin, mod) e punições, sempre ligados. Ninguém pune um cargo igual ou acima do seu.

Comandos: `/banir`, `/desbanir`, `/kick`, `/warn`, `/mutar`, `/desmutar`, `/historico` para a equipe; `/setmod` para admins; `/setadmin` só no console.

Punições valem na hora e são gravadas quando o banco responde. Remover uma só a marca como removida, para continuar no histórico. Sem banco (nem `Accounts`, nem um configurado em `Config.Roles`), tudo se perde ao reiniciar.

No código, pergunte por `Host.Roles.IsAdmin` ou `IsStaff`.

## Exemplo

```go
import (
	"context"

	"github.com/ogudf/guilan"
	"github.com/ogudf/guilan/moderation"
)

func cargos(ctx context.Context, cfg *guilan.Config) error {
	cfg.Roles = moderation.New(moderation.Config{
		Operators: func() []string { return []string{"dono"} },
	})
	if cfg.Roles.Rank("dono") >= moderation.Admin {
		return cfg.Roles.SetRole(ctx, "ana", moderation.RoleMod, "dono")
	}
	return nil
}
```

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Tipos

#### Config

```go
type Config struct {
	Operators func() []string
	DB *auth.DBConfig
	Mute   func(nick string, d time.Duration, reason string, restored bool)
	Unmute func(nick string) bool
}
```

Tudo opcional. `Operators`: nicks sempre admin. `DB`: onde persistir quando o guilan não tem contas (com contas usa o banco delas; sem nenhum, fica em memória). `Mute`/`Unmute`: o jogo mostra o silenciado do seu jeito (`restored` = mute carregado na partida; sem `Mute` o chat é descartado).

#### PunishRow

```go
type PunishRow struct {
	ID        uint       `gorm:"column:id;primaryKey"`
	Nick      string     `gorm:"column:nick;size:16;not null;index"`
	Kind      string     `gorm:"column:kind;size:8;not null"`
	Reason    string     `gorm:"column:reason;size:256;not null"`
	By        string     `gorm:"column:issued_by;size:16;not null"`
	ByRank    int        `gorm:"column:issued_rank;not null"`
	CreatedAt time.Time  `gorm:"column:created_at;not null"`
	ExpiresAt *time.Time `gorm:"column:expires_at"`
	RevokedAt *time.Time `gorm:"column:revoked_at"`
	RevokedBy string     `gorm:"column:revoked_by;size:16;not null;default:''"`
	Seen      bool       `gorm:"column:seen;not null;default:false"`
}
```

Uma punição; revogar só a marca, então fica no histórico.

- `func (PunishRow) TableName() string`  
  Nome da tabela (gorm).

#### Rank

```go
type Rank int
```

Ordem de quem pode o quê. Ninguém pune cargo igual ou maior; o console está acima de todos.

```go
const (
	Player Rank = iota
	Mod
	Admin
	Console
)
```

Os cargos, do menor ao maior.

#### RoleRow

```go
type RoleRow struct {
	Nick      string    `gorm:"column:nick;size:16;primaryKey"`
	Role      string    `gorm:"column:role;size:8;not null"`
	By        string    `gorm:"column:granted_by;size:16;not null"`
	CreatedAt time.Time `gorm:"column:created_at;not null"`
}
```

O cargo salvo de um nick.

- `func (RoleRow) TableName() string`  
  Nome da tabela (gorm).

#### Roles

```go
type Roles struct {
}
```

Cargos, banimentos e mutes em memória, apoiados no banco. Punições valem na hora e são gravadas quando o banco responde. Seguro em qualquer goroutine.

- `func New(cfg Config) *Roles`  
  Cria os cargos; `guilan.Start` os anexa ao servidor.
- `func (m *Roles) Attach(srv *server.Server)`  
  Registra comandos e hooks; chame antes dos do jogo.
- `func (m *Roles) Close()`  
  Grava o que está na fila. Chame antes de fechar o banco.
- `func (m *Roles) Database() *auth.DBConfig`  
  `Config.DB`.
- `func (m *Roles) IsAdmin(p *server.Player) bool`  
  Admin ou acima (nil = console).
- `func (m *Roles) IsStaff(p *server.Player) bool`  
  Moderador ou acima (nil = console).
- `func (m *Roles) Options(opt server.Options) server.Options`  
  Completa as opções do servidor (admins viram operadores, nomes banidos são recusados). Chame antes de `server.New`.
- `func (m *Roles) Rank(name string) Rank`  
  Cargo de um nick; operadores fixos são admin.
- `func (m *Roles) RankOf(p *server.Player) Rank`  
  Cargo de um jogador; nil é o console.
- `func (m *Roles) Role(name string) string`  
  Cargo salvo de um nick: "mod", "admin" ou "".
- `func (m *Roles) SetRole(ctx context.Context, name, role, by string) error`  
  Salva um cargo ("" remove) e atualiza os comandos do jogador online. Bloqueia e não confere permissão.
- `func (m *Roles) Start(ready <-chan struct{}, db func() *gorm.DB)`  
  Carrega o estado salvo quando `ready` fechar; `db` é a conexão.

### Constantes

```go
const (
	RoleMod   = "mod"
	RoleAdmin = "admin"
)
```

Cargos salvos.

```go
const (
	KindBan  = "ban"
	KindMute = "mute"
	KindWarn = "warn"
	KindKick = "kick"
)
```

Tipos de punição.

### Variáveis

```go
var ErrNoDB = errors.New("banco indisponível, tente mais tarde")
```

Banco indisponível.
