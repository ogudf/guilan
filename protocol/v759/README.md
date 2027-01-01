# protocol/v759

Codec da Java Edition 1.19 – 1.19.4 (protocolo 759 a 762). Parte de [v757](../v757/).

O chat passa a ser assinado (o motor lê as assinaturas e as descarta), ações em blocos ganham número de sequência e todas as entidades são criadas por um único pacote. A 1.19.3 e a 1.19.4 mudam lista de jogadores, sons e dano.

Os codecs são registrados ao importar [protocol/all](../all/).

## Exemplo

```go
import (
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v759"
)

// base para um dialeto derivado da 1.19.4; para só atender clientes,
// basta importar protocol/all
func derivado() {
	d := v759.New()
	d.Read(protocol.StatePlay, "arm_animation", nil) // ignora esse pacote
}
```

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Funções

- `func With(t *Tables) *v110.Dialect`  
  Dialeto da 1.19.4 com outras tabelas, já completas.
- `func PlayIDs() v110.PacketIDs`  
  Números dos pacotes de jogo da 1.19.4.
- `func New() *v110.Dialect`  
  Devolve o dialeto da 1.19.4.
