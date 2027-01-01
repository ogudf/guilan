# protocol/v757

Codec da Java Edition 1.18 – 1.18.2 (protocolo 757 e 758). Parte de [v755](../v755/).

Chunk e luz viram um pacote só, com biomas em paleta. Entra a distância de simulação. Blocos e entidades são os da 1.17.

Os codecs são registrados ao importar [protocol/all](../all/).

## Exemplo

```go
import (
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v757"
)

// base para um dialeto derivado da 1.18; para só atender clientes,
// basta importar protocol/all
func derivado() {
	d := v757.New()
	d.Read(protocol.StatePlay, "arm_animation", nil) // ignora esse pacote
}
```

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Tipos

#### Chunks

```go
type Chunks struct {
	Biome      int32
	TrustEdges bool
	NoTrustEdges bool
	NetworkNBT bool
	BlockEntities map[string]int32
	Compact bool
	FluidCounts bool
	ByteMasks bool
	DirectBits int
}
```

O que o pacote de chunk de uma release numera por conta própria: bioma, flags, NBT de rede, block entities, forma compacta (1.21.5), contagem de fluidos (26.1), máscaras em bytes (26.3) e largura direta.

### Funções

- `func BlockEntities() map[string]int32`  
  Cópia dos tipos de block entity da 1.18.
- `func Content1182() *v404.Content`  
  Conteúdo da 1.18.2. É compartilhado: não altere.
- `func New() *v110.Dialect`  
  Dialeto da 1.18.
- `func UseChunks(d *v110.Dialect, o Chunks)`  
  Define o pacote de chunk da 1.18, suas seções e block entities.
