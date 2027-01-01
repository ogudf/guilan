# protocol/v4

Codec da Java Edition 1.7.2 – 1.7.10 (protocolos 4 e 5). Desce de [v47](../v47/).

IDs de entidade como inteiros, posições em coordenadas separadas, NBT e chunks comprimidos, jogadores listados pelo nome e nenhuma compressão de pacotes.

Não existem títulos, action bar, cabeçalho da tab, pacote de recursos nem modo espectador (aparece como aventura). Suportes de armadura aparecem como zumbis.

Em `testdata`, os registros do Multi Block Change seguem o cliente do jogo: o esquema do minecraft-data os traz na ordem inversa.

Os codecs são registrados ao importar [protocol/all](../all/).

## Exemplo

```go
import (
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v4"
)

// base para um dialeto derivado da 1.7; para só atender clientes,
// basta importar protocol/all
func derivado() {
	d := v4.New()
	d.Read(protocol.StatePlay, "arm_animation", nil) // ignora esse pacote
}
```

## API

- `func New() *v110.Dialect` — o dialeto da 1.7.
- `func IDs() map[p.State]v110.PacketIDs` — números dos pacotes.
