# mcdata

Registro de blocos, itens, entidades, efeitos, encantamentos, sons e partículas. O jogo se refere a tudo por nome (`mcdata.State(data.BlockRedWool)`, com as constantes de [`data`](../data/)); os números são internos, e cada codec traduz para os da versão do cliente.

Cada versão declara o que trouxe e o que mostrar a quem não tem (`Step`), para um cliente antigo ver um substituto parecido.

Para gravar blocos em arquivo, use `Spec` e `ParseSpec` em vez do número do estado. `State` e `ItemID` entram em pânico com nome desconhecido; para texto digitado por alguém, use `LookupState`.

## Exemplo

```go
import (
	"fmt"

	"github.com/ogudf/guilan/mcdata"
)

func exemplos() error {
	escada := mcdata.StateWith("oak_stairs", "facing", "east")
	fmt.Println(mcdata.BlockName(escada), mcdata.Property(escada, "facing"))

	spec := mcdata.Spec(escada) // para salvar em arquivo
	st, err := mcdata.ParseSpec(spec)
	if err != nil {
		return err
	}
	fmt.Println(mcdata.Hardness(st), mcdata.Collision(st))

	if id, ok := mcdata.LookupItem("diamond"); ok {
		fmt.Println(mcdata.MaxStack(id))
	}
	return nil
}
```

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Tipos

#### Box

```go
type Box struct{ MinX, MinY, MinZ, MaxX, MaxY, MaxZ float64 }
```

Caixa de colisão relativa à origem do bloco.

- `func Collision(state uint16) []Box`  
  Caixas de um estado. Não modifique.

#### Kind

```go
type Kind int
```

Tipo de conteúdo, um campo de `Step`.

```go
const (
	BlockContent Kind = iota
	ItemContent
	EntityContent
	EffectContent
	EnchantContent
	ParticleContent
	SoundContent
)
```

Bloco, item, entidade, efeito, encantamento, partícula e som.

#### NewBlock

```go
type NewBlock struct {
	Name     string
	Props    []Property2
	Default  int
	Fallback []uint16
}
```

Formato de arquivo dos blocos novos, compartilhado com o gerador.

#### Newer

```go
type Newer struct {
	Blocks   []NewBlock
	Items    []string
	Versions map[int32]Release
}
```

Formato de arquivo do conteúdo novo, compartilhado com o gerador.

#### Property2

```go
type Property2 struct {
	Name   string
	Values []string
}
```

Propriedade de bloco no formato de arquivo.

#### Release

```go
type Release struct {
	States map[string][]int
	Blocks map[string]int32
	Items  map[string]int32
}
```

IDs de rede dos blocos novos de um protocolo.

#### Step

```go
type Step struct {
	Blocks    map[string]string
	Items     map[string]string
	Entities  map[string]string
	Effects   map[string]string
	Enchants  map[string]string
	Particles map[string]string
	Sounds    map[string]string
}
```

Conteúdo que uma versão introduziu: nome → o que a anterior mostra no lugar ("" = nada).

### Funções

- `func BlockID(state uint16) int32`  
  ID de registro do bloco de um estado.
- `func BlockName(state uint16) string`  
  Nome do bloco de um estado.
- `func BlockNames() []string`  
  Todos os blocos, ordenados.
- `func EffectID(name string) int8`  
  ID do efeito; desconhecido dá panic.
- `func EffectName(id int8) string`  
  Nome do efeito; "" se desconhecido.
- `func EffectNames() []string`  
  Todos os efeitos.
- `func EnchantID(name string) int32`  
  ID do encantamento; desconhecido dá panic.
- `func EnchantName(id int32) string`  
  Inverso de `EnchantID`.
- `func EnchantNames() []string`  
  Todos os encantamentos.
- `func EntityFallback(id int32) (int32, bool)`  
  Tipo mostrado a uma versão sem `id`.
- `func EntityHealth(id int32) (health float32, ok bool)`  
  Vida máxima de um mob; `ok` false para objetos.
- `func EntityID(name string) int32`  
  ID do tipo de entidade; desconhecido dá panic.
- `func EntityName(id int32) string`  
  Inverso de `EntityID`.
- `func EntityNames() []string`  
  Todos os tipos conhecidos.
- `func EntitySize(id int32) (w, h float64)`  
  Largura e altura.
- `func ExtendBlocks(m map[int32]int32, protocol int32) map[int32]int32`  
  Completa um mapa de IDs 1.17 para o registro de um protocolo.
- `func ExtendItems(m map[int32]int32, protocol int32) map[int32]int32`  
  Acrescenta os itens dos blocos novos a um mapa de IDs; faltantes viram o substituto.
- `func ExtendStates[T ~uint16 | ~uint32 | ~int32](table []T, protocol int32) []T`  
  Completa uma tabela de estados 1.17 para um protocolo com blocos novos.
- `func Hardness(state uint16) float64`  
  Dureza; negativa = inquebrável.
- `func HasValue(state uint16, name, value string) bool`  
  Informa se a propriedade aceita `value`.
- `func Introduce(protocol int32, s Step)`  
  Declara o que um protocolo adicionou. Chame em `init`.
- `func ItemBlock(id int32) (uint16, bool)`  
  Bloco que um item coloca.
- `func ItemID(name string) int32`  
  ID do item; desconhecido dá panic.
- `func ItemName(id int32) string`  
  Inverso de `ItemID`.
- `func ItemNames() []string`  
  Todos os itens.
- `func Legacy(state uint16) uint16`  
  Estado 1.17 mostrado no lugar de um mais novo.
- `func LegacyBlockID(id int32) int32`  
  `Legacy` para IDs de bloco.
- `func LegacyItem(id int32) int32`  
  Item 1.17 mostrado no lugar do item de um bloco novo.
- `func LegacyName(state uint16) string`  
  Nome do bloco 1.17 equivalente.
- `func LookupEntity(name string) (int32, bool)`  
  `EntityID` para entrada externa.
- `func LookupItem(name string) (int32, bool)`  
  `ItemID` para nomes externos.
- `func LookupState(name string) (uint16, bool)`  
  Estado padrão de um bloco, sem panic.
- `func MaxStack(id int32) int`  
  Pilha máxima.
- `func Origin(kind Kind, name string) int32`  
  Protocolo que introduziu o nome; 0 se nenhuma versão declarou.
- `func ParseSpec(spec string) (uint16, error)`  
  Inverso de `Spec`; propriedades omitidas usam o padrão; aceita `minecraft:`.
- `func ParticleID(name string) (int32, bool)`  
  ID de uma partícula.
- `func ParticleNames() []string`  
  Todas as partículas.
- `func Property(state uint16, name string) string`  
  Valor de uma propriedade; "" se não houver.
- `func PropertyValues() map[string][]string`  
  Cada propriedade e seus valores possíveis.
- `func ResolveEntity(id int32, table func(int32) (int32, bool)) (int32, bool)`  
  ID de rede de um tipo, tentando substitutos.
- `func Show(kind Kind, protocol int32, name string) string`  
  O que um cliente do protocolo vê no lugar de `name`; "" se nada.
- `func ShowState(protocol int32, state uint16) uint16`  
  Estado mostrado a um cliente do protocolo.
- `func SoundID(name string) (int32, bool)`  
  ID de um som.
- `func SoundNames() []string`  
  Todos os sons do motor.
- `func Spec(state uint16) string`  
  Nome independente de versão de um estado (`oak_stairs[facing=east,...]`). Guarde isso em arquivos, não IDs.
- `func StandIn(state uint16) (uint16, bool)`  
  Bloco mostrado a uma versão sem esse estado; `ok` false para os invisíveis.
- `func State(name string) uint16`  
  Estado padrão de um bloco (`red_wool`). Desconhecido dá panic: para entrada externa use `LookupState`.
- `func StateWith(name string, kv ...string) uint16`  
  `State` com pares propriedade/valor.
- `func States() int`  
  Número de estados.
- `func States117() int`  
  Número de estados 1.17; os novos vêm depois.
- `func With(state uint16, name, value string) uint16`  
  Muda uma propriedade; inválidos deixam como está.

### Constantes

```go
const (
	EntityWindCharge int32 = ExtBase + iota
	EntityBreezeWindCharge
	EntityIceBall
)
```

Entidades que não existem na 1.17.

```go
const (
	ExtEffectBase       = 100
	EffectDarkness int8 = ExtEffectBase
	EffectFreezing int8 = ExtEffectBase + 1
	EffectWindCharged int8 = ExtEffectBase + 2
	EffectWeaving     int8 = ExtEffectBase + 3
	EffectOozing      int8 = ExtEffectBase + 4
	EffectInfested    int8 = ExtEffectBase + 5
)
```

IDs de efeitos que não existem na 1.17.

```go
const ExtBase = 0x4000
```

Início dos IDs de itens e entidades inexistentes na 1.17.

```go
const StateIcicle uint16 = 0xf000
```

Único estado inexistente na 1.17, fora de `States()`.
