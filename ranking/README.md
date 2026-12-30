# ranking

Placares flutuantes no mundo.

## Exemplo

```go
import (
	"github.com/ogudf/guilan/format"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/ranking"
	"github.com/ogudf/guilan/server"
)

// na goroutine do mundo
func placar(w *server.World) {
	top := ranking.Top([]ranking.Entry{{Name: "ana", Score: 1500}, {Name: "bia", Score: 90}}, 10)
	linhas := ranking.Lines(protocol.T("Moedas"), top, 10, format.Short)
	b := ranking.NewBoard(w, protocol.Vec3{X: 0, Y: 68, Z: 0}, linhas...)
	b.Set() // sem linhas: remove
}
```

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Tipos

#### Board

```go
type Board struct {
}
```

Texto flutuante de várias linhas, uma entidade por linha, para toda versão de cliente enxergar. Métodos na goroutine do mundo.

- `func NewBoard(w *server.World, at protocol.Vec3, lines ...protocol.Text) *Board`  
  Mostra as linhas abaixo de `at`.
- `func (b *Board) Set(lines ...protocol.Text)`  
  Troca as linhas; sem linhas, remove o quadro.

#### Entry

```go
type Entry struct {
	Name  string
	Score int64
}
```

A pontuação de um jogador.

- `func Top(entries []Entry, n int) []Entry`  
  As `n` melhores entradas com pontuação acima de zero; empate por nome.

### Funções

- `func Lines(title protocol.Text, entries []Entry, rows int, score func(int64) string) []protocol.Text`  
  Monta o ranking: o título e `rows` linhas numeradas, "-" nas que faltam. `score` nil escreve o número.
