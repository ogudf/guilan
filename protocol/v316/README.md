# protocol/v316

Codec da Java Edition 1.11 – 1.11.2 (protocolo 315 e 316). Parte de [v210](../v210/).

A action bar vira uma ação de título, o pacote de coletar item ganha quantidade, o tipo do mob passa a VarInt, o cursor de colocar bloco vira float e mobs que eram variantes ganham tipo próprio.

Os codecs são registrados ao importar [protocol/all](../all/).

## Exemplo

```go
import (
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v316"
)

// base para um dialeto derivado da 1.11; para só atender clientes,
// basta importar protocol/all
func derivado() {
	d := v316.New()
	d.Read(protocol.StatePlay, "arm_animation", nil) // ignora esse pacote
}
```

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Funções

- `func New() *v110.Dialect`  
  Devolve o dialeto da 1.11.
