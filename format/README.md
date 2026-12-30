# format

Formatação curta de tempos e números para a interface.

## Exemplo

```go
import (
	"fmt"
	"time"

	"github.com/ogudf/guilan/format"
)

func mostra() {
	fmt.Println(format.Clock(65 * time.Second)) // 1:05
	fmt.Println(format.Short(1500))             // 1.5K
	fmt.Println(format.Span(4*time.Hour + 15*time.Minute)) // 4h15
}
```

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Funções

- `func Clock(d time.Duration) string`  
  Escreve uma contagem regressiva como `1:05` ou `1:00:00`, arredondando os segundos para cima.
- `func Short(v int64) string`  
  Escreve `950`, `1.5K`, `12M`: uma casa decimal, cortada e não arredondada.
- `func Span(d time.Duration) string`  
  Escreve uma duração como `45min`, `3h` ou `4h15`.
