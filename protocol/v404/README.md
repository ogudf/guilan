# protocol/v404

Codec da Java Edition 1.13 – 1.13.2 (protocolo 393, 401 e 404). Parte de [v340](../v340/).

O "flattening": blocos viram estados e itens perdem o dano. Também mudam os metadados, as seções de chunk, times, objetivos, partículas e o autocompletar, e chegam as tags e a árvore de comandos. As tabelas saem de `tools/gen116`.

Os codecs são registrados ao importar [protocol/all](../all/).

## Exemplo

```go
import (
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v404"
)

// base para um dialeto derivado da 1.13; para só atender clientes,
// basta importar protocol/all
func derivado() {
	d := v404.New()
	d.Read(protocol.StatePlay, "arm_animation", nil) // ignora esse pacote
}
```

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Tipos

#### Content

```go
type Content struct {
	State    []uint16
	BlockID  []int32
	Item     []int32
	ItemBack map[int32]int32
	Tags     []byte
}
```

Números de uma release desde o flattening, por estado de bloco e ID de item 1.17, além do corpo do pacote Tags.

### Funções

- `func New() *v110.Dialect`  
  Dialeto da 1.13; conteúdo e formato de slot seguem o protocolo da conexão.
- `func SpawnEgg(items []int32, back map[int32]int32, wire int32)`  
  Dá ao ovo de piglin zumbificado o número que a release tem como o de zombie pigman.
- `func Use(d *v110.Dialect, content func(protocol int32) *Content)`  
  Faz `d` pegar blocos, itens e tags de `content`, chamado uma vez por protocolo.
