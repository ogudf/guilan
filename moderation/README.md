# moderation

Cargos (console, admin, mod) e punições, ligados por padrão (`guilan.Config.NoModeration` desliga comandos e punições; os cargos seguem valendo). Ninguém pune um cargo igual ou acima do seu.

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

## Punições pelo código

`Punish` dá e aplica, `Revoke` retira, `Active` e `History` consultam. Com `Accounts` ou `Config.DB` o guilan grava sozinho. Para gravar no seu banco, use `Config.Save` e devolva os registros com `Load`:

```go
import (
	"context"
	"time"

	"github.com/ogudf/guilan"
	"github.com/ogudf/guilan/moderation"
)

func punicoes(cfg *guilan.Config, salvar func(moderation.PunishRow), salvas []moderation.PunishRow) {
	roles := moderation.New(moderation.Config{Save: salvar}) // salvar não pode bloquear
	cfg.Roles = roles
	roles.Load(salvas...)
}

func banir(ctx context.Context, h *guilan.Host) ([]moderation.PunishRow, error) {
	if _, err := h.Roles.Punish(moderation.KindBan, "ana", "uso de cheat", "anticheat", 24*time.Hour); err != nil {
		return nil, err
	}
	return h.Roles.History(ctx, "ana")
}
```

Identifique cada registro por `Nick`, `Kind` e `CreatedAt`: `Save` é chamado de novo quando a punição é retirada ou o aviso é visto.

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
	Save   func(PunishRow)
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
- `func (m *Roles) Punish(kind, nick, reason, by string, d time.Duration) (PunishRow, error)`  
  Dá e aplica uma punição; `d` é a duração de ban ou mute (0 = permanente). Não confere permissão.
- `func (m *Roles) Revoke(kind, nick, by string) bool`  
  Retira o ban ou mute; `false` se não havia.
- `func (m *Roles) Active(kind, nick string) (PunishRow, bool)`  
  O ban ou mute em vigor.
- `func (m *Roles) History(ctx context.Context, nick string) ([]PunishRow, error)`  
  Todas as punições do nick, da mais nova à mais antiga. Bloqueia.
- `func (m *Roles) Load(rows ...PunishRow)`  
  Devolve registros salvos pelo jogo (sem o banco do guilan). Chame no `Setup` ou depois.
- `func (m *Roles) Disable()`  
  Desliga a moderação; chame antes de `Options` e `Attach`.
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
var ErrDisabled = errors.New("moderação desligada")
var ErrInvalid = errors.New("punição inválida")
```

Banco indisponível, moderação desligada e punição inválida.
