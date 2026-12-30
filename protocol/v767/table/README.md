# protocol/v767/table

Formato dos dados gerados por `tools/gen121` e `tools/gen26`, usados por [v767](../) e [v775](../../v775/).

## Exemplo

```go
import "github.com/ogudf/guilan/protocol/v767/table"

func packs(r *table.Release) []string { return r.Packs }
```

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Tipos

#### Release

```go
type Release struct {
	T     v763.Table
	Packs []string
	Names map[string][]string
	Synced map[string][]string
	Icicle uint16
}
```

Tabelas de uma release como geradas por `tools/gen121`: as de 1.20 com os números dela, mais packs conhecidos, registros e o estado do icicle.
