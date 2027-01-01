# protocol/v110/v110test

Apoio de teste para a cadeia de codecs. Um pequeno interpretador de ProtoDef lê o esquema do minecraft-data de cada versão (`testdata/RELEASE.json` do pacote que chama) e confere os pacotes gerados, sem depender dos próprios encoders.

Apoio para os testes dos codecs.

## Exemplo

```go
import (
	"math/rand/v2"
	"testing"

	"github.com/ogudf/guilan/protocol/v110/v110test"
)

func conferir(t *testing.T, path string) {
	s := v110test.LoadServerbound(t, path)
	rng := rand.New(rand.NewPCG(1, 2))
	if body, ok := s.Random(t, "arm_animation", rng); ok {
		t.Log(len(body))
	}
}
```

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Tipos

#### Serverbound

```go
type Serverbound struct {
}
```

Schema dos pacotes serverbound de jogo de uma release.

- `func LoadServerbound(t *testing.T, path string) Serverbound`  
  Lê um `protocol.json` do minecraft-data.
- `func (s Serverbound) Prefix(t *testing.T, slot []byte) []byte`  
  Converte um Slot 1.21.5 no Untrusted Slot do inventário criativo.
- `func (s Serverbound) Random(t *testing.T, name string, rng *rand.Rand) (body []byte, ok bool)`  
  Corpo de um pacote aleatório, pequeno e válido; false se a release não tem.

### Funções

- `func Older(t *testing.T, releases map[int32]string, lacks []p.Packet, extra ...p.Packet)`  
  `Schema` para versões sem os pacotes de `lacks`, que não podem gerar nada.
- `func Schema(t *testing.T, releases map[int32]string, extra ...p.Packet)`  
  Exige que um pacote de cada tipo seja lido pelo schema de cada release.
