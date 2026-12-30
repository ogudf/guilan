# protocol/v763

Codec da Java Edition 1.20 – 1.20.6 (protocolo 763 a 766). Parte de [v759](../v759/).

A 1.20.2 traz a fase de configuração, a 1.20.3 passa o texto para NBT e a 1.20.5 troca o NBT dos itens por componentes. As tabelas saem de `tools/gen120`.

Os codecs são registrados ao importar [protocol/all](../all/).

## Exemplo

```go
import (
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v763"
)

// base para um dialeto derivado da 1.20.6; para só atender clientes,
// basta importar protocol/all
func derivado() {
	d := v763.New()
	d.Read(protocol.StatePlay, "arm_animation", nil) // ignora esse pacote
}
```

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Funções

- `func New() *v110.Dialect`  
  Dialeto da 1.20.6.
- `func TextNBT(t p.Text) p.Compound`  
  Converte um componente de texto para NBT (1.20.3+).
- `func With(t *table.Table, format int32, textNBT func(p.Text) p.Compound) *v110.Dialect`  
  `New` com as tabelas de uma release posterior (formatos 767-774); pacotes não cobertos são os da 1.20.6, para sobrescrever.
