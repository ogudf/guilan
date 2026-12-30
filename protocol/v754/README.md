# protocol/v754

Codec da Java Edition 1.16 – 1.16.5 (protocolo 735 a 754). Parte de [v578](../v578/).

A atualização do Nether: netherita e madeiras novas, dimensões descritas no Join Game e no Respawn, UUID de login binário, atributos renomeados. A 1.16.2 muda dimensão, bioma e mudança de vários blocos, resolvidos pelo número de protocolo da conexão.

Os codecs são registrados ao importar [protocol/all](../all/).

## Exemplo

```go
import (
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v754"
)

// base para um dialeto derivado da 1.16; para só atender clientes,
// basta importar protocol/all
func derivado() {
	d := v754.New()
	d.Read(protocol.StatePlay, "arm_animation", nil) // ignora esse pacote
}
```

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Funções

- `func New() *v110.Dialect`  
  Devolve o dialeto da 1.16.
