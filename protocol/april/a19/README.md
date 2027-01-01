# protocol/april/a19

Codec do 3D Shareware v1.34, o snapshot de 1º de abril de 2019 (número 1 no handshake). Parte de [v498](../../v498/) como 1.14 (protocolo 477), de quem tem os blocos e os formatos de pacote. Nada do que o snapshot acrescentou é enviado.

Ele fica entre a 19w13b e a 19w14a: numera os pacotes em outra ordem e não tem Update View Position. O cliente centraliza os chunks onde o jogador está quando eles chegam, então os chunks de um lugar distante (e o que vem depois deles) só saem depois do pacote de posição.

Os testes conferem estados de bloco, itens, entidades e partículas com os relatórios do jar; o esquema e o resumo em `testdata/` saem de `tools/genapril/a19`.

## Exemplo

```go
import (
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/april/a19"
)

// base para um dialeto derivado; para só atender clientes, basta importar o pacote
func derivado() {
	d := a19.New()
	d.Read(protocol.StatePlay, "arm_animation", nil) // ignora esse pacote
}
```

## API

### Funções

- `func New() *v110.Dialect`  
  Dialeto do 3D Shareware v1.34.
