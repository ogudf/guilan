# teams

Os times do Minecraft (o mesmo do `/team`): cor, prefixo e sufixo do nome, visibilidade, colisão e fogo amigo.

`teams.Attach` antes de o servidor iniciar e antes dos seus hooks de ataque: golpes entre companheiros sem fogo amigo já chegam cancelados. Para projéteis e explosões, consulte `CanHurt`.

Não misture com pacotes `Teams` montados à mão para os mesmos jogadores, porque o cliente só aceita um time por membro.

## Exemplo

```go
import (
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/teams"
)

func setup(s *server.Server) error {
	t := teams.Attach(s)
	if err := t.Create("azul", teams.Options{Color: "blue", NameTag: teams.NameTagHideForOtherTeams}); err != nil {
		return err
	}
	if err := t.Join("azul", "ana", "bia"); err != nil {
		return err
	}
	_ = t.CanHurt("ana", "bia") // false: sem fogo amigo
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

Os times de um servidor. Todo método é seguro em qualquer goroutine. Times e membros permanecem quando os jogadores saem. Membros são nicks (diferenciam maiúsculas) ou, para outras entidades, o UUID em texto.

- `func Attach(srv *server.Server) *Manager`  
  Adiciona times a `srv`. Chame uma vez, antes de iniciar e antes dos seus hooks de `Attack`: golpes entre membros sem fogo amigo chegam a eles com `Cancelled` ligado.
- `func (m *Manager) All() []Team`  
  Todos os times, por nome.
- `func (m *Manager) CanHurt(attacker, target string) bool`  
  False para dois membros de um time sem fogo amigo. Ataques já são conferidos; use para projéteis e explosões. Dá para ferir a si mesmo.
- `func (m *Manager) Create(name string, o Options) error`  
  Cria um time vazio; o nome é o identificador (até 16 bytes).
- `func (m *Manager) Get(name string) (Team, bool)`  
  Um time; `ok` false se não existir.
- `func (m *Manager) Join(name string, members ...string) error`  
  Põe membros num time, tirando-os do anterior.
- `func (m *Manager) Leave(members ...string)`  
  Tira membros do time em que estiverem.
- `func (m *Manager) Of(member string) (Team, bool)`  
  O time de um membro.
- `func (m *Manager) Remove(name string) bool`  
  Apaga um time e informa se existia.
- `func (m *Manager) Update(name string, o Options) error`  
  Troca as opções de um time.

#### Options

```go
type Options struct {
	DisplayName    protocol.Text
	Prefix, Suffix protocol.Text
	Color          string
	NameTag        string
	Collision      string
	FriendlyFire   bool
	SeeInvisible   bool
}
```

Aparência e comportamento; o valor zero é um time simples sem fogo amigo. `DisplayName` (zero = nome do time), `Prefix`/`Suffix` em volta dos nomes, `Color` ("" = nenhuma), `NameTag` e `Collision` ("" = sempre), `FriendlyFire`, `SeeInvisible` (ver colegas invisíveis translúcidos).

#### Team

```go
type Team struct {
	Name    string
	Options Options
	Members []string
}
```

Uma foto de um time (`Members` ordenados).

### Constantes

```go
const (
	NameTagAlways            = "always"
	NameTagNever             = "never"
	NameTagHideForOtherTeams = "hideForOtherTeams"
	NameTagHideForOwnTeam    = "hideForOwnTeam"
)
```

Valores de `Options.NameTag`: quem vê o nome sobre a cabeça.

```go
const (
	CollisionAlways         = "always"
	CollisionNever          = "never"
	CollisionPushOtherTeams = "pushOtherTeams"
	CollisionPushOwnTeam    = "pushOwnTeam"
)
```

Valores de `Options.Collision`: quem o membro empurra.
