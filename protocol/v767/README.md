# protocol/v767

Codec da Java Edition 1.21 – 1.21.11 (protocolo 767 a 774). Parte de [v763](../v763/).

A 1.21.2 muda teleporte, movimento e cursor; a 1.21.5, itens, chunks e times; a 1.21.6, o agachar; a 1.21.9, velocidades e explosões. As tabelas saem de `tools/gen121`.

Os codecs são registrados ao importar [protocol/all](../all/).

## Exemplo

```go
import (
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v767"
)

// base para um dialeto derivado da 1.21.11; para só atender clientes,
// basta importar protocol/all
func derivado() {
	d := v767.New()
	d.Read(protocol.StatePlay, "arm_animation", nil) // ignora esse pacote
}
```

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Funções

- `func New() *v110.Dialect`  
  Dialeto da 1.21.11.
- `func Table(version int32) *table.Release`  
  Cópia das tabelas de uma release. Os mapas e listas são compartilhados: troque-os, não os altere.
- `func TextNBT(t p.Text) p.Compound`  
  Componente da 1.21.5, com eventos renomeados e argumentos achatados.
- `func With(r *table.Release, version int32) *v110.Dialect`  
  `New` com as tabelas de outra release; os estados, blocos e itens de `r.T` já devem estar estendidos (`mcdata.ExtendStates` e afins).
