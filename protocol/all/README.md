# protocol/all

Importar este pacote registra os codecs de todas as versões:

```go
import _ "github.com/ogudf/guilan/protocol/all"
```

É também onde ficam os testes que atravessam versões (login, registros, entidades, fuzz). `testdata/gen.py` gera os registros que eles comparam.

## API

O pacote não exporta nada: o efeito é o registro dos codecs, consultados por `protocol.NewCodec` e `protocol.Versions`.

```go
import (
	"github.com/ogudf/guilan/protocol"
	_ "github.com/ogudf/guilan/protocol/all"
)

func versoes() []string {
	var nomes []string
	for _, v := range protocol.Versions() {
		c, _ := protocol.NewCodec(v)
		nomes = append(nomes, c.VersionName())
	}
	return nomes
}
```
