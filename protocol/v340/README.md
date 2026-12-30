# protocol/v340

Codec da Java Edition 1.12 – 1.12.2 (protocolo 335, 338 e 340). Parte de [v316](../v316/).

Pacotes renumerados na 1.12 e de novo na 1.12.1, camas com cor e block entity, alguns sons renomeados e, na 1.12.2, keep alive como long.

Os codecs são registrados ao importar [protocol/all](../all/).

## Exemplo

```go
import (
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v340"
)

// base para um dialeto derivado da 1.12; para só atender clientes,
// basta importar protocol/all
func derivado() {
	d := v340.New()
	d.Read(protocol.StatePlay, "arm_animation", nil) // ignora esse pacote
}
```

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Funções

- `func New() *v110.Dialect`  
  Devolve o dialeto da 1.12. O Keep Alive é long a partir do protocolo 340.
