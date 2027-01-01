# protocol/v47

Codec da Java Edition 1.8 – 1.8.9 (protocolo 47). Desce de [v110](../v110/): parte da 1.9 e desfaz o que ela mudou.

Coordenadas em ponto fixo, chunks e metadados próprios, sons com os nomes antigos e ovos de spawn pelo dano do item. Não há confirmação de teleporte: a posição que o cliente devolve faz esse papel.

Não existem barra de chefe, recarga de itens nem segunda mão, e cada veículo mostra um passageiro só.

Os codecs são registrados ao importar [protocol/all](../all/).

## Exemplo

```go
import (
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v47"
)

// base para um dialeto derivado da 1.8; para só atender clientes,
// basta importar protocol/all
func derivado() {
	d := v47.New()
	d.Read(protocol.StatePlay, "arm_animation", nil) // ignora esse pacote
}
```

## API

### Tipos

- `type Column struct { Mask uint16; Blocks [][4096]uint16; Light, Sky []p.LightArray; ... }` e `func NewColumn(c, chunk) *Column`  
  Um chunk com os códigos id e metadado destas versões.
- `type MetaIndexes struct`  
  Índice de cada campo de metadata.
- `type Pending struct`, `func Teleports(c) *Pending`  
  Teleportes sem resposta: `Sent` registra, `Answer` reconhece a posição devolvida.

### Funções

- `func New() *v110.Dialect` — o dialeto da 1.8.
- `func IDs() map[p.State]v110.PacketIDs` — números dos pacotes.
- `func Fixed(v float64) int32`, `func Vec(w, v)`, `func Velocity(w, v)` — coordenadas e velocidade.
- `func SpawnMob(c, v, layout) *p.Writer` — Spawn Mob, nil se não houver o mob.
- `func WriteMeta(c, w, kind, m, layout)` — lista de metadata.
- `func Riders(c, v) [][2]int32` — trocas de Attach Entity de um SetPassengers.
- `func EquipmentSlot(slot int) (int16, bool)` — slot do Entity Equipment.
- `func Place(pos, face, cursor) p.Packet` — o que um Block Place significa.
