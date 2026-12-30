# protocol/v755

Codec da Java Edition 1.17 – 1.17.1 (protocolo 755 e 756). Parte de [v754](../v754/).

Combate e ping viram pacotes próprios, máscaras viram bit sets e o clique em janela lista os slots alterados. Chegam cobre, deepslate, ametista, velas e axolotes. A numeração interna do motor para blocos, itens e entidades é a desta versão.

Os codecs são registrados ao importar [protocol/all](../all/).

## Exemplo

```go
import (
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v755"
)

// base para um dialeto derivado da 1.17; para só atender clientes,
// basta importar protocol/all
func derivado() {
	d := v755.New()
	d.Read(protocol.StatePlay, "arm_animation", nil) // ignora esse pacote
}
```

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Funções

- `func New() *v110.Dialect`  
  Devolve o dialeto da 1.17.
