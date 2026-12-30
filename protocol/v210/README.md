# protocol/v210

Codec da Java Edition 1.10 – 1.10.2 (protocolo 210). Parte de [v110](../v110/).

Os números de pacote são os da 1.9.4. Mudam: o tom dos sons vira float, os metadados ganham "sem gravidade" e há dois mobs novos, como variantes de antigos.

Os codecs são registrados ao importar [protocol/all](../all/).

## Exemplo

```go
import (
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v210"
)

// base para um dialeto derivado da 1.10; para só atender clientes,
// basta importar protocol/all
func derivado() {
	d := v210.New()
	d.Read(protocol.StatePlay, "arm_animation", nil) // ignora esse pacote
}
```

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Funções

- `func New() *v110.Dialect`  
  Devolve o dialeto da 1.10.
