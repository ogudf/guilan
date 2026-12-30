# store

Persistência de dados por jogador, com fila de escrita.

## Exemplo

```go
import (
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/store"
	"gorm.io/gorm"
)

type Perfil struct {
	Nick   string `gorm:"primaryKey;size:32"`
	Moedas int
}

func setup(s *server.Server, db *gorm.DB) (*store.Store[Perfil], error) {
	backend, err := store.Gorm[Perfil](db, "nick")
	if err != nil {
		return nil, err
	}
	st := store.Open(backend, nil) // st.Close() ao encerrar
	moedas := map[string]int{}     // só um mundo neste exemplo
	store.Bind(s, st, store.Binding[Perfil]{
		New:    func(p *server.Player) Perfil { return Perfil{Nick: p.Name()} },
		Loaded: func(p *server.Player, v Perfil) { moedas[p.Name()] = v.Moedas },
		Snapshot: func(p *server.Player) (Perfil, bool) {
			return Perfil{Nick: p.Name(), Moedas: moedas[p.Name()]}, true
		},
	})
	return st, nil
}
```

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Tipos

#### Backend

```go
type Backend[T any] interface {
	Get(key string) (v T, found bool, err error)
	Put(key string, v T) error
}
```

Onde os registros moram; o usual é `Gorm`. `Get` devolve `found` false para o que nunca foi escrito.

- `func Gorm[T any](db *gorm.DB, column string) (Backend[T], error)`  
  Guarda registros na tabela do modelo `T`, cuja `column` é a chave primária e recebe a chave dada a `Save`. Cria ou atualiza a tabela.

#### Binding

```go
type Binding[T any] struct {
	Key func(*server.Player) string
	New func(*server.Player) T
	Loaded func(*server.Player, T)
	Snapshot func(*server.Player) (T, bool)
	Busy func(*server.Player) bool
	World func(*server.World) bool
}
```

Liga um store aos jogadores. `Key` (nil = nick em minúsculas); `New` é o registro de quem nunca foi visto (nil = valor zero); `Loaded` entrega o registro, na goroutine do mundo do jogador; `Snapshot` monta o registro a partir do jogador agora, com slices e mapas novos (false não salva); `Busy` recusa passar o jogador a outro processo (em combate etc.); `World` escolhe os mundos do jogo: carrega ao entrar e salva ao sair (nil = todos menos os de login).

#### Players

```go
type Players[T any] struct {
}
```

Carrega o registro de cada jogador na chegada e salva na saída e de tempos em tempos.

- `func Bind[T any](s *server.Server, st *Store[T], b Binding[T]) *Players[T]`  
  Registra os hooks; chame no `Setup`.
- `func (m *Players[T]) Handover(p *server.Player) bool`  
  Grava o registro de `p` e para de salvá-lo, para outro processo assumir o jogador; false = agora não. Serve como `ready` de `guilan.Host.Drain`: não chame de uma goroutine de mundo.
- `func (m *Players[T]) Ready(p *server.Player) bool`  
  Informa se o registro de `p` já chegou.
- `func (m *Players[T]) Save(p *server.Player)`  
  Enfileira o registro agora (após uma compra, por exemplo). Goroutine do mundo do jogador.

#### Store

```go
type Store[T any] struct {
}
```

Enfileira as escritas de um `Backend`. Métodos seguros em qualquer goroutine.

- `func Open[T any](b Backend[T], log *slog.Logger) *Store[T]`  
  Inicia um store; `log` nil usa o padrão.
- `func (s *Store[T]) Close()`  
  Escreve o que sobrou, com algumas tentativas.
- `func (s *Store[T]) Flush() bool`  
  Tenta esvaziar a fila agora e informa se não sobrou nada.
- `func (s *Store[T]) Load(key string) (v T, found bool, err error)`  
  Lê um registro, preferindo um ainda na fila. Bloqueia: chame por `Player.Async` ou `Server.Async`.
- `func (s *Store[T]) Save(key string, v T)`  
  Enfileira `v`, a menos que seja igual ao último salvo. O store fica com `v`: não altere seus slices e mapas, crie novos.
