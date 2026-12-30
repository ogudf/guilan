# protocol/v578

Codec da Java Edition 1.15 – 1.15.2 (protocolo 573, 575 e 578). Parte de [v498](../v498/).

Abelhas e mel. Os biomas saem dos dados do chunk, entra o hash da seed, posições de partícula viram double, pacotes de spawn perdem os metadados e um índice dos seres vivos muda.

Os codecs são registrados ao importar [protocol/all](../all/).

## Exemplo

```go
import (
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v578"
)

// base para um dialeto derivado da 1.15; para só atender clientes,
// basta importar protocol/all
func derivado() {
	d := v578.New()
	d.Read(protocol.StatePlay, "arm_animation", nil) // ignora esse pacote
}
```

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Funções

- `func New() *v110.Dialect`  
  Devolve o dialeto da 1.15.
