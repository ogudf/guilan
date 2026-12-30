# mcdata

Registro de blocos, itens, entidades, efeitos, encantamentos, sons e partículas. O jogo se refere a tudo por nome (`mcdata.State(data.BlockRedWool)`, com as constantes de [`data`](../data/)); os números são internos, e cada codec traduz para os da versão do cliente.

Cada versão declara o que trouxe e o que mostrar a quem não tem (`Step`), para um cliente antigo ver um substituto parecido.

Os nomes são sempre os da versão mais nova (`short_grass`, `iron_chain`); os antigos continuam aceitos, e quem joga numa versão anterior recebe o nome e o número que ela conhece.

Os itens que as tabelas dos codecs não têm ficam em `items.json.gz`. Para atualizar, junte os relatórios do gerador de dados de cada `server.jar` (ver [gen/main.go](gen/main.go)) e rode `go run ./gen pasta/dos/relatorios`. O substituto de um item novo é declarado em [added.go](added.go).

Para gravar blocos em arquivo, use `Spec` e `ParseSpec` em vez do número do estado. `State` e `ItemID` entram em pânico com nome desconhecido; para texto digitado por alguém, use `LookupState`.

## Receitas e conquistas

Receitas, conquistas e tags de itens da última versão suportada, tiradas do jar oficial do cliente. O motor envia e verifica as conquistas (veja [server](../server/README.md#conquistas)); as receitas por enquanto são só dados.

Para atualizar, depois de acrescentar a versão em [data](../data/), rode `go run ./gen caminho/do/client.jar` nesta pasta. O gerador recusa um jar que não seja da versão mais nova, e o teste falha se os dados ficarem para trás.

Ficam de fora as receitas especiais (tingimento, fogos, reparo, poções, enfeites e cópias), que não têm ingredientes e resultado fixos.

`RecipesFor(protocolo)` devolve as receitas do livro de um cliente. Se ele não tem o resultado, ou nenhum item aceito em alguma casa, a receita fica de fora: nada de substituto no livro. Importe [protocol/all](../protocol/all/) para que as versões declarem seus itens.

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

#### Added

```go
type Added struct {
	Items []AddedItem
	IDs   map[int32]map[string]int32
}
```

Formato de `items.json.gz`, compartilhado com o gerador: os itens e o número de cada um por protocolo.

#### AddedItem

```go
type AddedItem struct {
	Name  string
	Since int32
	Max   int
}
```

Item acrescentado: protocolo que o trouxe e pilha máxima.

#### Advancement

```go
type Advancement struct {
	ID, Parent string
	Display    *Display // nil: never shown, such as the recipe unlocks
	Criteria   map[string]Criterion
	// Requirements is met when every group has one criterion done.
	Requirements [][]string
	Recipes      []string // recipes it unlocks
	Experience   int
}
```

Uma conquista do jogo.

#### Box

```go
type Box struct{ MinX, MinY, MinZ, MaxX, MaxY, MaxZ float64 }
```

Caixa de colisão relativa à origem do bloco.

- `func Collision(state uint16) []Box`  
  Caixas de um estado. Não modifique.

#### Criterion

```go
type Criterion struct {
	Trigger    string          `json:"trigger"`
	Conditions json.RawMessage `json:"conditions"`
}
```

Algo a fazer; as condições são as dos arquivos do jogo.

#### Display

```go
type Display struct {
	Icon string
	// Components are those of the icon, as in the game's files.
	Components         map[string]json.RawMessage
	Title, Description string // translation keys
	Frame              string // "task", "goal" or "challenge"
	Background         string // texture, only on the root of a tab
	Toast, Chat        bool
	Hidden             bool
}
```

Como uma conquista é desenhada.

#### Ingredient

```go
type Ingredient []string
```

Itens aceitos em uma casa; vazio é casa vazia.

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

#### Recipe

```go
type Recipe struct {
	ID              string // "minecraft:stick"
	Type            string
	Group, Category string
	// Width and Height are the size of a Shaped pattern.
	Width, Height int
	// Ingredients are row by row when Shaped (Width*Height of them), and
	// template, base and addition when Smithing.
	Ingredients []Ingredient
	Result      string
	Count       int
	Time        int // ticks of cooking
	Experience  float64
}
```

Uma receita do jogo.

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

- `func Advancements() []Advancement`  
  Conquistas, por ID. Não modifique.
- `func BlockID(state uint16) int32`  
  ID de registro do bloco de um estado.
- `func BlockName(state uint16) string`  
  Nome do bloco de um estado.
- `func BlockNames() []string`  
  Todos os blocos, ordenados.
- `func BookVersion() string`  
  Versão de onde vêm receitas e conquistas.
- `func Current(name string) string`  
  Nome que o conteúdo tem na versão mais nova.
- `func Former(protocol int32, name string) string`  
  Nome que um cliente do protocolo conhece.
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
- `func ItemTag(name string) []string`  
  Itens de uma tag, como `planks`; nil se não existe.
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
- `func Recipes() []Recipe`  
  Todas as receitas, por ID. Não modifique.
- `func RecipesFor(protocol int32) []Recipe`  
  Receitas do livro de um cliente do protocolo.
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
	Shaped       = "crafting_shaped"
	Shapeless    = "crafting_shapeless"
	Transmute    = "crafting_transmute"
	Stonecutting = "stonecutting"
	Smelting     = "smelting"
	Blasting     = "blasting"
	Smoking      = "smoking"
	Campfire     = "campfire_cooking"
	Smithing     = "smithing_transform"
)
```

Tipos de receita.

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
