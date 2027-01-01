# protocol/v110

Codec da Java Edition 1.9 – 1.9.4 (protocolo 107 a 110).

É a raiz da cadeia ([v47](../v47/) e [v4](../v4/) descem dela). Uma versão é um `Dialect`: um valor com os handlers dos pacotes, os formatos e as tabelas. `New` devolve um novo, então quem deriva muda só o que difere sem afetar o anterior. O comentário em `dialect.go` mostra como escrever o próximo elo.

Também cuida dos itens "disfarçados": os que o cliente antigo não tem aparecem como outro item, assinado para ser reconhecido na volta. As tabelas saem de `tools/gen112`.

Os codecs são registrados ao importar [protocol/all](../all/).

## Exemplo

```go
import (
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
)

// base para um dialeto derivado da 1.9; para só atender clientes,
// basta importar protocol/all
func derivado() {
	d := v110.New()
	d.Read(protocol.StatePlay, "arm_animation", nil) // ignora esse pacote
}
```

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Tipos

#### Codec

```go
type Codec struct {
}
```

Atende uma conexão de uma versão.

- `func (c *Codec) CompressionAfterLoginAck() bool`  
  Regra da 26.4: Set Compression só anuncia o limiar.
- `func (c *Codec) Decode(state p.State, raw []byte) (p.Packet, error)`  
  Implementa `protocol.Codec`.
- `func (c *Codec) Dialect() *Dialect`  
  Dialeto da conexão.
- `func (c *Codec) Encode(state p.State, pk p.Packet) ([][]byte, error)`  
  Implementa `protocol.Codec`.
- `func (c *Codec) Effect(id int8) (int8, bool)`  
  Efeito mostrado para um do motor, false se a versão não tem.
- `func (c *Codec) EntityType(t int32) (int32, bool)`  
  Número de rede do mob mostrado para um tipo do motor.
- `func (c *Codec) HasConfigPhase() bool`  
  Implementa `protocol.Codec`.
- `func (c *Codec) Instrument(block string, a byte) byte`  
  Primeiro byte do Block Action de um note block, como um instrumento que o cliente tem; outros blocos mantêm `a`.
- `func (c *Codec) Item(id int32) (int32, int16)`  
  ID de rede e dano de um item do motor; 0 se não houver.
- `func (c *Codec) Local(key any, create func() any) any`  
  Valor por conexão de `key`, criado por `create` no primeiro uso; o valor se protege se as duas goroutines o usam.
- `func (c *Codec) OptionsApplied(frame []byte) bool`  
  Informa se um quadro de login confirma as chaves da troca.
- `func (c *Codec) Packet(name string) *p.Writer`  
  Começa um pacote clientbound de jogo.
- `func (c *Codec) PacketIn(state p.State, name string) *p.Writer`  
  Começa um pacote clientbound de um estado.
- `func (c *Codec) Protocol() int32`  
  Implementa `protocol.Codec`.
- `func (c *Codec) Release() *Release`  
  Release da conexão.
- `func (c *Codec) StartKeyExchange(name string, authenticate bool) ([]byte, KeyFinish, error)`  
  Começa a troca de chaves; o pedido é nil nas versões que usam Encryption Request.
- `func (c *Codec) State(s uint16) int32`  
  Estado de bloco de rede para um estado do motor.
- `func (c *Codec) Title(action int32, t *p.Text) ([][]byte, error)`  
  Escreve um pacote Title (sem texto se `t` nil).
- `func (c *Codec) VersionName() string`  
  Implementa `protocol.Codec`.
- `func (c *Codec) WriteMeta(w *p.Writer, kind p.EntityKind, m *p.Metadata)`  
  Escreve a lista de metadata, com a marca de fim.

#### Decoder

```go
type Decoder func(c *Codec, r *p.Reader) p.Packet
```

Lê o corpo de um pacote serverbound; nil = ignorado; erros vão em `r.Err`.

#### Dialect

```go
type Dialect struct {
	After func(c *Codec, pk p.Packet, out [][]byte) [][]byte
	ConfigPhase bool
	KeyExchange KeyExchange
	Text          func(t p.Text) string
	WritePosition func(w *p.Writer, v p.BlockPos)
	ReadPosition  func(r *p.Reader) p.BlockPos
	WriteSlot     func(c *Codec, w *p.Writer, s p.ItemStack)
	ReadSlot      func(c *Codec, r *p.Reader) p.ItemStack
	ItemTag       func(c *Codec, s p.ItemStack) p.Compound
	ReadCursor    func(r *p.Reader) p.Vec3
	WritePitch    func(w *p.Writer, pitch float32)
	WriteMobType  func(w *p.Writer, id int32)
	BlockData     func(state int32) int32
	SoundName     func(name string) string
	State func(c *Codec, state uint16) int32
	Item  func(c *Codec, id int32) (int32, int16)
	Section func(c *Codec, w *p.Writer, s *p.ChunkSection)
	Biomes  func(c *Codec, w *p.Writer)
	BlockEntity    func(c *Codec, state uint16, pos p.BlockPos) (p.Compound, byte)
	BlockEntityIDs map[string]string
	Meta          MetaLayout
	MetaTypes     MetaTypes
	WriteMetaName func(c *Codec, w *p.Writer, name *p.Text)
	MetaExtra     func(c *Codec, w *p.Writer, kind p.EntityKind, m *p.Metadata)
	Tables     *Tables
	Variants   map[string]Variant
	Objects    map[string]int32
	Particles  map[string]int32
	Enchants   map[string]int16
	Titles     TitleActions
	LastEffect int8
}
```

Tudo o que distingue uma versão; não mude depois de `Register`. Traz formatos (texto, posição, slot, NBT), conteúdo (estados, itens), chunks, metadata, tabelas e variantes; `ConfigPhase` é 1.20.2+ e `KeyExchange` é o login da 26.4.

- `func New() *Dialect`  
  O dialeto da 1.9.
- `func (d *Dialect) Decoder(state p.State, name string) Decoder`  
  Leitor atual de um pacote serverbound, nil se não houver.
- `func (d *Dialect) Read(state p.State, name string, f Decoder)`  
  Define como ler o pacote serverbound; nil ignora.
- `func (d *Dialect) Register(releases ...Release)`  
  Registra um codec do dialeto para cada release.

#### Encoder

```go
type Encoder func(c *Codec, pk p.Packet) ([][]byte, error)
```

Escreve um pacote semântico como zero ou mais pacotes crus.

- `func EncoderOf[T any](d *Dialect, state p.State) Encoder`  
  Handler atual de `*T`, para sobrescritas que usam o do pai.

#### KeyExchange

```go
type KeyExchange interface {
	Start(protocol int32, name string, authenticate bool) (request []byte, finish KeyFinish, err error)
	OptionsApplied(frame []byte) bool
}
```

Troca de chaves do login da 26.4.

#### KeyFinish

```go
type KeyFinish = func(response []byte) (digest string, keys SessionKeys, enable []byte, err error)
```

Consome o quadro Key do cliente e devolve o digest para hasJoined, as chaves e o quadro a enviar.

#### MetaLayout

```go
type MetaLayout struct {
	Flags, Name, NameVisible, Silent, NoGravity int
	HandState, Health, EffectColor, Arrows      int
	Mob                                         int
	Absorption, SkinParts, MainHand             int
	StandFlags                                  int
	Item                                        int
	Critical, Hooked, Fuse                      int
}
```

Índice de cada campo de metadata, negativo se a versão não tem.

- `func (m *MetaLayout) Insert(at int)`  
  Desloca em um os índices a partir de `at`, abrindo espaço.

#### MetaTypes

```go
type MetaTypes struct {
	Byte, VarInt, Float, Name, Slot, Bool byte
	Pose                                  byte
}
```

Números dos tipos de valor.

#### PacketIDs

```go
type PacketIDs struct{ Clientbound, Serverbound map[string]int32 }
```

Números dos pacotes de um estado por nome do minecraft-data.

#### Release

```go
type Release struct {
	Protocol int32
	Name     string
	IDs      map[p.State]PacketIDs
	ByteDimension bool
	NoChunkEntities bool
	Snapshot int32
}
```

Um número de protocolo de um `Dialect`. Com `Snapshot`, registra-se por esse número e `Protocol` é a versão em que o snapshot se baseia.

#### SessionKeys

```go
type SessionKeys = struct {
	DecryptKey, DecryptIV, EncryptKey, EncryptIV []byte
}
```

Chaves e IVs AES/CFB8, do ponto de vista do servidor.

#### Tables

```go
type Tables struct {
	State      []uint16
	Item       [][2]int16
	ItemBack   map[int32]int32
	Entity     map[int32]int32
	BlockOwner map[int32]string
	ItemOwner  map[int32]string
}
```

Traduzem o conteúdo do motor para os números pré-flattening (blocos id<<4|meta, itens id e dano).

#### TitleActions

```go
type TitleActions struct{ Times, Hide, Reset int32 }
```

Números das ações do pacote Title.

#### Variant

```go
type Variant struct {
	As     string
	Offset int
	Type   byte
	Value  int32
}
```

Mob que é um valor de metadata de outro tipo.

### Funções

- `func Affixes(prefix, suffix p.Text) (string, string)`  
  Divide o prefixo de um time entre os 16 caracteres do prefixo e do sufixo.
- `func ColorNumber(color string) (int8, bool)`  
  Número de uma cor antes da 1.13.
- `func MinecartData(entity string) int32`  
  Dado do Spawn Object que distingue um vagonete antes da 1.14.
- `func Short(t p.Text, n int) string`  
  Texto com códigos de cor num campo de até n caracteres.
- `func Disguise(s p.ItemStack, shown int32) (p.ItemStack, p.Compound)`  
  Prepara uma pilha enviada como o item de rede `shown`: cópia nomeada como o que é e tags a somar ao NBT.
- `func Drop[T any](d *Dialect, state p.State)`  
  Não envia nada para pacotes `*T`.
- `func F32(r *p.Reader) float32`  
  Lê float rejeitando NaN e infinito.
- `func F64(r *p.Reader) float64`  
  `F32` para double.
- `func HideEnchants(c *Codec, s p.ItemStack, tag p.Compound)`  
  Esconde encantamentos, para descendentes com outro formato de slot.
- `func IDs(release string) map[p.State]PacketIDs`  
  Números de pacotes de uma release pré-flattening (`1.9` a `1.12.2`).
- `func LoadMarkKey(path string) error`  
  Assina as marcas com a chave do arquivo (criado se não existir), para sobreviverem ao processo. Chame antes de conectar clientes.
- `func LookupItem(name string) int32`  
  ID do item no motor; 0 se não houver.
- `func On[T any](d *Dialect, state p.State, f func(c *Codec, v *T) ([][]byte, error))`  
  Define como escrever pacotes `*T` num estado.
- `func One(w *p.Writer) ([][]byte, error)`  
  Resultado de um `Encoder` que escreveu um só pacote.
- `func Unhide(s p.ItemStack, tag p.Compound) p.ItemStack`  
  Devolve à pilha lida do cliente os encantamentos escondidos.
- `func Unmask(s p.ItemStack, tag p.Compound, shown int32, wear func(id int32) int32) p.ItemStack`  
  Restaura uma pilha lida como o item `shown`; sem marca, volta como está.

### Constantes

```go
const (
	MetaByte   = 0
	MetaVarInt = 1
	MetaFloat  = 2
	MetaString = 3
	MetaSlot   = 5
	MetaBool   = 6
)
```

Tipos de metadata até a 1.12.

### Variáveis

```go
var LoginIDs PacketIDs
```

Pacotes de login até a 1.12.
