# protocol/v763/table

Formato dos dados de uma versão 1.20, compartilhado entre o codec [v763](../) e o gerador `tools/gen120`.

## Exemplo

```go
import "github.com/ogudf/guilan/protocol/v763/table"

func estado(t *table.Table, st uint16) uint16 { return t.States[st] }
```

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Tipos

#### IDs

```go
type IDs struct{ Clientbound, Serverbound map[string]int32 }
```

Números dos pacotes de um estado por nome.

#### Table

```go
type Table struct {
	States                   []uint16
	Blocks                   map[int32]int32
	Items, Entities, Effects map[int32]int32
	Particles, BlockEntities map[string]int32
	Enchants                 map[string]int32
	Menus                    []int32
	Components, Attributes      map[string]int32
	Potions, Instruments        []string
	TrimMaterials, TrimPatterns []string
	BannerPatterns              []string
	Login, Config, Play IDs
	Codec      []byte
	Registries [][]byte
	Tags       []byte
	DirectBits int
	Plains, Generic, ChatType, Overworld int32
}
```

Uma release: mapas do conteúdo do motor para os números de rede, IDs de pacotes, registros, tags e constantes.
