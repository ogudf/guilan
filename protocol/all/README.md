# protocol/all

Importar este pacote registra os codecs de todas as versões:

```go
import _ "github.com/ogudf/guilan/protocol/all"
```

É também onde ficam os testes que atravessam versões (login, registros, entidades, fuzz). `testdata/gen.py` gera os registros que eles comparam.
