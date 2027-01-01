# protocol/v775

Codec da Java Edition 26.1 – 26.4.1 (protocolo 775 a 779). Parte de [v767](../v767/).

O último elo. A 26.1 muda relógio, ataques e pilhas de itens aninhadas; a 26.2, times; a 26.3, movimento de entidades e luz; a 26.4, login, explosões e parsers de comando. As tabelas saem de `tools/gen26`.

Os codecs são registrados ao importar [protocol/all](../all/).

## Exemplo

```go
import (
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v775"
)

// base para um dialeto derivado da 26.4.1; para só atender clientes,
// basta importar protocol/all
func derivado() {
	d := v775.New()
	d.Read(protocol.StatePlay, "arm_animation", nil) // ignora esse pacote
}
```

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Funções

- `func With(r *table.Release, version int32) *v110.Dialect`  
  Dialeto com os formatos de um protocolo e as tabelas de `r`, para os snapshots baseados nele; os estados, blocos e itens de `r` já devem estar estendidos.
- `func New() *v110.Dialect`  
  Devolve o dialeto da 26.4.1.
