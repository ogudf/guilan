# protocol/v498

Codec da Java Edition 1.14 – 1.14.4 (protocolo 477 a 498). Parte de [v404](../v404/).

Posições de bloco mudam a ordem dos bits, a luz sai do chunk para um pacote próprio, chunks ganham mapas de altura, poses entram nos metadados e janelas passam a ser numeradas. A 1.14.4 acrescenta a confirmação de quebra.

Os codecs são registrados ao importar [protocol/all](../all/).

## Exemplo

```go
import (
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v498"
)

// base para um dialeto derivado da 1.14; para só atender clientes,
// basta importar protocol/all
func derivado() {
	d := v498.New()
	d.Read(protocol.StatePlay, "arm_animation", nil) // ignora esse pacote
}
```

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Funções

- `func New() *v110.Dialect`  
  Devolve o dialeto da 1.14. A confirmação de escavação segue o protocolo da conexão.
