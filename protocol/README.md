# protocol

A fronteira entre o jogo e os clientes. Aqui ficam os pacotes em forma independente de versão (`BlockChange`, `ChatMessage`...), texto, NBT, itens, vetores e a interface `Codec`.

O jogo só lida com esses tipos. Cada pasta `vNNN` traduz para uma faixa de versões, partindo de uma vizinha e mudando apenas o que difere. A cadeia começa em `v110`: as mais novas partem da anterior, e `v47` e `v4` descem da seguinte:

| Pasta | Versões |
|---|---|
| [v4](v4/) | 1.7.2 – 1.7.10 |
| [v47](v47/) | 1.8 – 1.8.9 |
| [v110](v110/) | 1.9 – 1.9.4 |
| [v210](v210/) | 1.10 – 1.10.2 |
| [v316](v316/) | 1.11 – 1.11.2 |
| [v340](v340/) | 1.12 – 1.12.2 |
| [v404](v404/) | 1.13 – 1.13.2 |
| [v498](v498/) | 1.14 – 1.14.4 |
| [v578](v578/) | 1.15 – 1.15.2 |
| [v754](v754/) | 1.16 – 1.16.5 |
| [v755](v755/) | 1.17 – 1.17.1 |
| [v757](v757/) | 1.18 – 1.18.2 |
| [v759](v759/) | 1.19 – 1.19.4 |
| [v763](v763/) | 1.20 – 1.20.6 |
| [v767](v767/) | 1.21 – 1.21.11 |
| [v775](v775/) | 26.1 – 26.4.1 |

Os snapshots de 1º de abril ficam em `april/`. O cliente entra e joga como na versão em que o snapshot se baseia; o que ele acrescentou não tem suporte:

| Pasta | Snapshot | Conta como |
|---|---|---|
| [a15](april/a15/) | 15w14a | 1.8 |
| [a19](april/a19/) | 3D Shareware v1.34 | 1.14 |
| [a20](april/a20/) | 20w14infinite | 1.16.1 |
| [a22](april/a22/) | 22w13oneblockatatime | 1.18.2 |
| [a23](april/a23/) | 23w13a_or_b | 1.19.4 |
| [a24](april/a24/) | 24w14potato | 1.20.6 |
| [a25](april/a25/) | 25w14craftmine | 1.21.5 |
| [a26](april/a26/) | 26w14a | 26.1 |

`Codec.Protocol()` e `p.Protocol()` devolvem a versão da última coluna, não o número que o cliente manda. `Versions` não lista os snapshots; `Snapshots`, sim. A 2.0 (2013) e a 1.RV-Pre1 (2016) ficam de fora: a primeira é anterior ao protocolo da 1.7.2 e a segunda usa o mesmo número da 1.9.1.

O número no nome é o do protocolo. A regra é um pacote por versão cheia. Para registrar todas, importe [all](all/); o `guilan` já faz isso.

## Exemplo

```go
import (
	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	_ "github.com/ogudf/guilan/protocol/all"
)

func codifica() ([][]byte, error) {
	msg := protocol.ParseMarkup("[red:Aviso] leia isto").WithHover(protocol.T("detalhes"))
	espada := protocol.Stack(mcdata.ItemID("diamond_sword"), 1)
	espada.Name = &msg

	codec, ok := protocol.NewCodec(767)
	if !ok {
		return nil, protocol.ErrBad
	}
	return codec.Encode(protocol.StatePlay, &protocol.Chat{Message: msg})
}
```

Lendo e escrevendo tipos de rede:

```go
import "github.com/ogudf/guilan/protocol"

func tipos() (string, error) {
	var w protocol.Writer
	w.VarInt(300)
	w.String("oi")

	r := protocol.Reader{B: w.B}
	_ = r.VarInt()
	s := r.String(16)
	return s, r.Err
}
```

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Tipos

#### Abilities

```go
type Abilities struct {
	Invulnerable, Flying, AllowFlying, InstantBreak bool
	FlySpeed, WalkSpeed                             float32
}
```

Habilidades do próprio jogador (clientbound): invulnerável, voando, pode voar, quebra instantânea, velocidades.

#### Action

```go
type Action struct {
	Action string `json:"action"`
	Value  string `json:"value"`
}
```

Evento de clique: run_command, suggest_command, open_url.

#### ActionBar

```go
type ActionBar struct{ Message Text }
```

Texto acima da hotbar.

#### ActionKind

```go
type ActionKind int32
```

Ação do jogador (serverbound).

```go
const (
	StartSneaking ActionKind = iota
	StopSneaking
	LeaveBed
	StartSprinting
	StopSprinting
	StartHorseJump
	StopHorseJump
	OpenHorseInventory
	StartElytra
)
```

Agachar, levantar, sair da cama, correr, pulo do cavalo, inventário do cavalo, elytra.

#### Animation

```go
type Animation struct {
	EntityID int32
	Kind     byte
}
```

Animação de entidade: 0 braço principal, 2 sair da cama, 3 braço secundário, 4 crítico, 5 crítico mágico.

#### ArmSwing

```go
type ArmSwing struct{ Hand Hand }
```

O cliente balançou o braço.

#### Attribute

```go
type Attribute struct {
	Key       string
	Value     float64
	Modifiers []AttributeModifier
}
```

Atributo de entidade (`generic.movement_speed`...).

#### AttributeModifier

```go
type AttributeModifier struct {
	UUID      UUID
	Amount    float64
	Operation int8
}
```

Modificador de atributo.

#### BlockAction

```go
type BlockAction struct {
	Pos   BlockPos
	A, B  byte
	Block int32
}
```

Anima baús, note blocks etc.

#### BlockBreakAnimation

```go
type BlockBreakAnimation struct {
	EntityID int32
	Pos      BlockPos
	Stage    int8
}
```

Rachaduras num bloco (0-9; outros removem).

#### BlockChange

```go
type BlockChange struct {
	Pos   BlockPos
	State uint16
}
```

Um bloco mudou.

#### BlockPos

```go
type BlockPos struct{ X, Y, Z int32 }
```

Posição inteira de bloco.

- `func (p BlockPos) Add(dx, dy, dz int32) BlockPos`  
  Desloca.
- `func (p BlockPos) Center() Vec3`  
  Centro do bloco.
- `func (p BlockPos) Offset(f Face) BlockPos`  
  Vizinho pela face.

#### BossBar

```go
type BossBar struct {
	UUID     UUID
	Action   BossBarAction
	Title    Text
	Health   float32
	Color    int32
	Division int32
	Flags    byte
}
```

Pacote de boss bar (cores 0 rosa a 6 branco; divisões 0 a 4).

#### BossBarAction

```go
type BossBarAction int32
```

Operação da boss bar.

```go
const (
	BossAdd BossBarAction = iota
	BossRemove
	BossHealth
	BossTitle
	BossStyle
	BossFlags
)
```

Criar, remover, vida, título, estilo e flags.

#### Camera

```go
type Camera struct{ EntityID int32 }
```

Espectador vê através de uma entidade.

#### Chat

```go
type Chat struct {
	Message  Text
	Position int8
	Sender   UUID
}
```

Mensagem de chat (posição 0) ou sistema (1).

#### ChatMessage

```go
type ChatMessage struct{ Message string }
```

Linha enviada pelo cliente; começando com "/" é comando.

#### ChunkData

```go
type ChunkData struct {
	X, Z     int32
	Sections [16]*ChunkSection
	Light    *ChunkLight
}
```

Coluna de chunk completa (seções nil = ar). Sem `Light`, vai com luz de céu total.

- `func (d *ChunkData) Lighting() *ChunkLight`  
  A luz a enviar com o chunk.

#### ChunkLight

```go
type ChunkLight struct {
	Sky, Block [LightSections]*LightArray
}
```

Luz de uma coluna: índice 0 é a camada abaixo do mundo, a seção `i` fica em `i+1`; nil é escuro. Não mude depois de enviar.

- `func (l *ChunkLight) Section(i int) (sky, block *LightArray)`  
  Luz da seção `i`.
- `func (l *ChunkLight) Masks() (sky, block uint32)`  
  Bit `i` ligado quando a camada `i` tem dados.

- `func (l *ChunkLight) Equal(o *ChunkLight) bool`  
  Informa se as duas são iguais.

#### UpdateLight

```go
type UpdateLight struct {
	X, Z  int32
	Light *ChunkLight
}
```

Troca a luz de um chunk que o cliente tem (1.14+; antes disso não é enviado). Sem `Light`, céu pleno.

#### LightArray

```go
type LightArray [2048]byte
```

Um nível de 4 bits por bloco da seção. `LightSections` é 18; `FullSky` e `Dark` são matrizes uniformes compartilhadas; `WriteArrays` as grava num pacote.

#### ChunkSection

```go
type ChunkSection struct {
	Blocks [4096]uint16
	NonAir int
	Shared bool
}
```

16x16x16 estados de bloco, índice y<<8|z<<4|x; `Shared` = copie antes de escrever.

#### ClearTitles

```go
type ClearTitles struct{ Reset bool }
```

Limpa títulos.

#### ClickWindow

```go
type ClickWindow struct {
	WindowID byte
	StateID  int32
	Slot     int16
	Button   int8
	Mode     int32
	Changed  []SlotChange
	Cursor   ItemStack
}
```

Clique no inventário. Modo 0 clique, 1 shift, 2 número, 3 meio, 4 largar, 5 arrastar, 6 duplo.

#### ClientAbilities

```go
type ClientAbilities struct{ Flying bool }
```

O cliente começou ou parou de voar.

#### ClientCommand

```go
type ClientCommand struct{ Action int32 }
```

0 respawn, 1 estatísticas.

#### ClientSettings

```go
type ClientSettings struct {
	Locale       string
	ViewDistance int8
	ChatMode     int32
	ChatColors   bool
	SkinParts    byte
	MainHand     int32
}
```

Configurações do cliente.

#### CloseWindow

```go
type CloseWindow struct{ WindowID byte }
```

Servidor fecha uma janela.

#### ClosedWindow

```go
type ClosedWindow struct{ WindowID byte }
```

Cliente fechou uma janela.

#### Codec

```go
type Codec interface {
	Protocol() int32
	VersionName() string
	HasConfigPhase() bool
	Encode(state State, p Packet) ([][]byte, error)
	Decode(state State, data []byte) (Packet, error)
}
```

Traduz pacotes semânticos para o formato de rede de uma versão; um por conexão. `Encode` devolve zero ou mais pacotes crus; `Decode` devolve (nil, nil) para o que o servidor ignora; `HasConfigPhase` indica login 1.20.2+.

- `func NewCodec(protocol int32) (Codec, bool)`  
  Codec para um número de protocolo.

#### CollectItem

```go
type CollectItem struct{ Collected, Collector, Count int32 }
```

Animação de item coletado.

#### Compound

```go
type Compound = map[string]any
```

Tag compound de NBT.

- `func ClientTags(tag Compound) Compound`  
  O que guardar em `ItemStack.Extra` do NBT de um item lido do cliente.
- `func LegacyBannerColors(tags Compound) Compound`  
  Inverte os números de cor de estandartes (mudaram na 1.13); aplicar duas vezes desfaz.
- `func ReadNBT(b []byte, budget int) (Compound, error)`  
  Decodifica um compound raiz nomeado de arquivo, com orçamento de elementos; aceita entrada não confiável.

#### ConfigFinish

```go
type ConfigFinish struct{}
```

Fim da fase de configuração.

#### ConfigFinishAck

```go
type ConfigFinishAck struct{}
```

Cliente confirma o fim.

#### ConfigStart

```go
type ConfigStart struct{}
```

Faz o codec 1.20.2+ emitir registros, tags e feature flags.

#### CreativeSlot

```go
type CreativeSlot struct {
	Slot int16
	Item ItemStack
}
```

Item posto pelo inventário criativo.

#### DeathMessage

```go
type DeathMessage struct {
	PlayerID, KillerID int32
	Message            Text
}
```

Texto da tela de morte.

#### DeclareCommands

```go
type DeclareCommands struct{ Commands []string }
```

Lista os nomes de comandos para o autocompletar.

#### DestroyEntities

```go
type DestroyEntities struct{ IDs []int32 }
```

Remove entidades do cliente.

#### Difficulty

```go
type Difficulty struct {
	Level  byte
	Locked bool
}
```

Dificuldade.

#### DigAck

```go
type DigAck struct {
	Pos     BlockPos
	State   uint16
	Status  DigStatus
	Success bool
}
```

Confirmação de escavação.

#### DigStatus

```go
type DigStatus int32
```

Fase de escavar ou largar.

```go
const (
	DigStart DigStatus = iota
	DigCancel
	DigFinish
	DropStack
	DropItem
	ReleaseUse
	SwapHands
	Stab
)
```

Começar, cancelar, terminar, largar pilha ou item, soltar uso, trocar mãos e estocada de lança.

#### Disconnect

```go
type Disconnect struct{ Reason Text }
```

Expulsa o jogador.

#### DisplayObjective

```go
type DisplayObjective struct {
	Position int8
	Name     string
}
```

Onde mostrar um objetivo: 0 lista, 1 barra lateral, 2 abaixo do nome.

#### Enchant

```go
type Enchant struct {
	ID    string
	Level int16
}
```

Encantamento de um item.

#### EncryptionRequest

```go
type EncryptionRequest struct {
	ServerID    string
	PublicKey   []byte
	VerifyToken []byte
	SkipAuth bool
}
```

Pedido de criptografia; `SkipAuth` só criptografa (1.20.5+).

#### EncryptionResponse

```go
type EncryptionResponse struct{ SharedSecret, VerifyToken []byte }
```

Resposta do cliente.

#### EntityAction

```go
type EntityAction struct {
	Action ActionKind
	Data   int32
}
```

Ação do jogador.

#### EntityAttributes

```go
type EntityAttributes struct {
	EntityID   int32
	Attributes []Attribute
}
```

Atributos de uma entidade.

#### EntityEffect

```go
type EntityEffect struct {
	EntityID  int32
	Effect    int8
	Amplifier int8
	Ticks     int32
	Flags     int8
}
```

Adiciona efeito de poção (flags: 1 ambiente, 2 partículas, 4 ícone).

#### EntityEquipment

```go
type EntityEquipment struct {
	EntityID int32
	Items    []EquipmentItem
}
```

Equipamento visível.

#### EntityHeadLook

```go
type EntityHeadLook struct {
	EntityID int32
	Yaw      float32
}
```

Rotação da cabeça.

#### EntityHurt

```go
type EntityHurt struct{ EntityID, SourceID int32 }
```

Animação de dano; `SourceID` 0 se desconhecido.

#### EntityKind

```go
type EntityKind int
```

Diz ao codec qual layout de metadata usar.

```go
const (
	KindOther EntityKind = iota
	KindPlayer
	KindLiving
	KindArmorStand
	KindItem
	KindThrown
	KindArrow
	KindFishingHook
	KindTNT
	KindTextDisplay
	KindBoat
)
```

Outros, jogador, vivo, armor stand, item caído, arremessável, flecha, anzol, TNT, text display e barco.

#### EntityMetadata

```go
type EntityMetadata struct {
	EntityID int32
	Kind     EntityKind
	Meta     Metadata
}
```

Metadata de uma entidade.

#### EntityMove

```go
type EntityMove struct {
	EntityID       int32
	From, To       Vec3
	Yaw, Pitch     float32
	HasPos, HasRot bool
	OnGround       bool
}
```

Movimento relativo (até ±7,99 blocos).

#### EntityStatus

```go
type EntityStatus struct {
	EntityID int32
	Status   int8
}
```

Código de estado da entidade.

#### EntityTeleport

```go
type EntityTeleport struct {
	EntityID int32
	Loc      Location
	OnGround bool
}
```

Teleporte de entidade.

#### EntityVelocity

```go
type EntityVelocity struct {
	EntityID int32
	Velocity Vec3
}
```

Velocidade em blocos por tick.

#### EquipmentItem

```go
type EquipmentItem struct {
	Slot int
	Item ItemStack
}
```

Slot e item de equipamento.

#### Explosion

```go
type Explosion struct {
	Pos          Vec3
	Radius       float32
	Blocks       [][3]int8
	PlayerMotion Vec3
}
```

Explosão com blocos destruídos e empurrão.

#### Face

```go
type Face int32
```

Face de um bloco.

```go
const (
	FaceBottom Face = iota
	FaceTop
	FaceNorth
	FaceSouth
	FaceWest
	FaceEast
)
```

Baixo, cima, norte, sul, oeste e leste.

#### GameMode

```go
type GameMode int8
```

Modo de jogo.

```go
const (
	Survival GameMode = iota
	Creative
	Adventure
	Spectator
)
```

Sobrevivência, criativo, aventura e espectador.

#### GameState

```go
type GameState struct {
	Reason byte
	Value  float32
}
```

Mudança de estado do jogo (chuva, modo etc.).

#### Hand

```go
type Hand int32
```

Mão usada.

```go
const (
	MainHand Hand = iota
	OffHand
)
```

Principal e secundária.

#### HeldItemChange

```go
type HeldItemChange struct{ Slot int8 }
```

Servidor força o slot da hotbar.

#### HeldSlot

```go
type HeldSlot struct{ Slot int16 }
```

Cliente seleciona o slot 0-8.

#### Hover

```go
type Hover struct {
	Action   string `json:"action"`
	Contents Text   `json:"contents"`
}
```

Evento de hover (`show_text`).

#### ItemStack

```go
type ItemStack struct {
	ID          int32
	Count       int8
	Name        *Text
	Lore        []Text
	Enchants    []Enchant
	Damage      int32
	Unbreakable bool
	Instrument  string
	Color       *int32
	HideFlags   int32
	Charged     *ItemStack
	Glint       bool
	Tag         string
	Extra       Compound
}
```

Item independente de versão; `ID` do motor (`mcdata.ItemID`); o zero é slot vazio. Campos: nome, lore, encantamentos, dano, inquebrável, instrumento, cor de couro, flags de tooltip, projétil carregado, brilho, `Tag` do servidor e tags extras.

- `func Stack(id int32, count int) ItemStack`  
  Atalho para criar uma pilha.
- `func (s ItemStack) Empty() bool`  
  Slot vazio.

#### JoinGame

```go
type JoinGame struct {
	EntityID     int32
	GameMode     GameMode
	Worlds       []string
	World        string
	MaxPlayers   int32
	ViewDistance int32
	Flat         bool
	OnlineMode bool
}
```

Entrada no jogo; `OnlineMode` faz clientes 26.2+ desenharem cabeças no Tab.

#### KeepAlive

```go
type KeepAlive struct{ ID int64 }
```

Keep alive do servidor.

#### KeepAliveResponse

```go
type KeepAliveResponse struct{ ID int64 }
```

Resposta do cliente.

#### Location

```go
type Location struct {
	Vec3
	Yaw, Pitch float32
}
```

Posição mais ângulos em graus.

- `func At(x, y, z float64) Location`  
  Location olhando para o sul.
- `func (l Location) Direction() Vec3`  
  Vetor unitário do olhar.

#### LoginAcknowledged

```go
type LoginAcknowledged struct{}
```

Cliente confirma o login (1.20.2+).

#### LoginDisconnect

```go
type LoginDisconnect struct{ Reason Text }
```

Recusa no login.

#### LoginStart

```go
type LoginStart struct {
	Name string
	UUID UUID
}
```

Início do login; o UUID não é verificado.

#### LoginSuccess

```go
type LoginSuccess struct {
	UUID       UUID
	Name       string
	Properties []Property
}
```

Login aceito.

#### Metadata

```go
type Metadata struct {
	Flags       byte
	Pose        int32
	CustomName  *Text
	NameVisible bool
	Silent      bool
	NoGravity   bool
	HandState   byte
	Health      float32
	EffectColor int32
	Arrows      int32
	Absorption float32
	SkinParts  byte
	LeftHanded bool
	StandFlags byte
	Item       ItemStack
	Critical   bool
	Hooked     int32
	Fuse       int32
	Wood string
}
```

Estado semântico completo de uma entidade; o codec envia os campos relevantes ao `EntityKind`.

#### MultiBlockChange

```go
type MultiBlockChange struct{ Changes []BlockChange }
```

Várias mudanças numa seção 16x16x16.

#### OpenWindow

```go
type OpenWindow struct {
	WindowID byte
	Type     int32
	Title    Text
}
```

Abre uma janela.

#### Packet

```go
type Packet any
```

Qualquer pacote semântico (ponteiro para um struct daqui). Não altere depois de enviar.

#### Particles

```go
type Particles struct {
	Name    string
	Long    bool
	Pos     Vec3
	Offset  Vec3
	Speed   float32
	Count   int32
	Color   [3]float32
	ToColor [3]float32
	Scale   float32
	Block   uint16
	Item    ItemStack
}
```

Partículas por nome (`flame`, `dust`, `block`...).

#### Ping

```go
type Ping struct{ ID int32 }
```

Transação; o cliente responde `Pong` em ordem.

#### PlayerChat

```go
type PlayerChat struct {
	Sender  UUID
	Name    Text
	Message string
}
```

Chat de jogador sem assinatura (1.19+); o remetente precisa estar na lista do receptor.

#### PlayerDig

```go
type PlayerDig struct {
	Status DigStatus
	Pos    BlockPos
	Face   Face
}
```

Escavação enviada pelo cliente.

#### PlayerInfo

```go
type PlayerInfo struct {
	Action  PlayerInfoAction
	Entries []PlayerInfoEntry
}
```

Altera a lista de jogadores.

#### PlayerInfoAction

```go
type PlayerInfoAction int32
```

Operação da lista.

```go
const (
	InfoAdd PlayerInfoAction = iota
	InfoGameMode
	InfoLatency
	InfoDisplayName
	InfoRemove
)
```

Adicionar, modo, latência, nome exibido e remover.

#### PlayerInfoEntry

```go
type PlayerInfoEntry struct {
	UUID        UUID
	Name        string
	Properties  []Property
	GameMode    GameMode
	Ping        int32
	DisplayName *Text
}
```

Entrada da lista.

#### PlayerMove

```go
type PlayerMove struct {
	Pos            Vec3
	Yaw, Pitch     float32
	OnGround       bool
	HasPos, HasRot bool
}
```

Qualquer dos quatro pacotes de movimento.

#### PlayerPlace

```go
type PlayerPlace struct {
	Hand   Hand
	Pos    BlockPos
	Face   Face
	Cursor Vec3
	Inside bool
}
```

Clique direito num bloco.

#### PlayerPosition

```go
type PlayerPosition struct {
	Loc        Location
	TeleportID int32
}
```

Teleporta o cliente, que deve confirmar.

#### PluginMessage

```go
type PluginMessage struct {
	Channel string
	Data    []byte
}
```

Mensagem de plugin, nos dois sentidos.

#### Pong

```go
type Pong struct{ ID int32 }
```

Resposta de `Ping`, usada para compensar lag.

#### Property

```go
type Property struct{ Name, Value, Signature string }
```

Propriedade assinada de perfil (skin).

#### Reader

```go
type Reader struct {
	B   []byte
	Err error
}
```

Consome tipos de rede; o primeiro erro fica em `Err`.

- `func (r *Reader) Bool() bool`  
  Lê um bool.
- `func (r *Reader) Byte() byte`  
  Lê um byte.
- `func (r *Reader) ByteArray(max int) []byte`  
  Array de bytes com prefixo VarInt, até `max`.
- `func (r *Reader) Bytes(n int) []byte`  
  Próximos `n` bytes (apontam para a entrada).
- `func (r *Reader) Count(max int) int`  
  Contagem VarInt limitada por `max`.
- `func (r *Reader) F32() float32`  
  Lê float32.
- `func (r *Reader) F64() float64`  
  Lê float64.
- `func (r *Reader) I16() int16`  
  Lê int16.
- `func (r *Reader) I32() int32`  
  Lê int32.
- `func (r *Reader) I64() int64`  
  Lê int64.
- `func (r *Reader) I8() int8`  
  Lê int8.
- `func (r *Reader) NBT() Compound`  
  Compound raiz nomeado; TAG_End vira nil.
- `func (r *Reader) Position() BlockPos`  
  Posição de bloco compactada.
- `func (r *Reader) Rest() []byte`  
  Todos os bytes restantes.
- `func (r *Reader) String(max int) string`  
  String de até `max` caracteres.
- `func (r *Reader) U16() uint16`  
  Lê uint16.
- `func (r *Reader) UUID() (u UUID)`  
  Lê UUID.
- `func (r *Reader) VarInt() int32`  
  Lê VarInt.
- `func (r *Reader) VarLong() int64`  
  Lê VarLong.

#### RemoveEntityEffect

```go
type RemoveEntityEffect struct {
	EntityID int32
	Effect   int8
}
```

Remove um efeito.

#### ResourcePack

```go
type ResourcePack struct {
	ID       UUID
	URL      string
	Hash     string
	Required bool
	Prompt   *Text
}
```

Pede ao cliente um resource pack (`Required` e `Prompt` 1.17+). Veja `server.Player.RequirePack`.

#### ResourcePackRemove

```go
type ResourcePackRemove struct{ ID UUID }
```

Remove um pacote enviado (1.20.3+).

#### ResourcePackStatus

```go
type ResourcePackStatus struct {
	ID     UUID
	Status int32
}
```

Resposta do cliente sobre um pacote.

#### Respawn

```go
type Respawn struct {
	World              string
	GameMode, Previous GameMode
	Flat, KeepMeta     bool
}
```

Move o cliente a outro mundo (diferente do atual); ele descarta chunks, entidades e inventário.

#### ScoreboardObjective

```go
type ScoreboardObjective struct {
	Name   string
	Mode   int8
	Title  Text
	Hearts bool
	HideNumbers bool
}
```

Objetivo: 0 criar, 1 remover, 2 atualizar; `HideNumbers` 1.20.3+.

#### SetCompression

```go
type SetCompression struct{ Threshold int32 }
```

Liga a compressão.

#### SetCooldown

```go
type SetCooldown struct{ Item, Ticks int32 }
```

Acinzenta um tipo de item.

#### SetExperience

```go
type SetExperience struct {
	Bar          float32
	Level, Total int32
}
```

Barra e nível de experiência.

#### SetPassengers

```go
type SetPassengers struct {
	EntityID   int32
	Passengers []int32
}
```

Quem monta uma entidade.

#### SetSlot

```go
type SetSlot struct {
	WindowID int8
	StateID  int32
	Slot     int16
	Item     ItemStack
}
```

Um slot (janela -1 e slot -1 = cursor).

#### SlotChange

```go
type SlotChange struct {
	Slot int16
	Item ItemStack
}
```

Slot alterado num clique.

#### Sound

```go
type Sound struct {
	Name     string
	Category int32
	Pos      Vec3
	EntityID int32
	Volume   float32
	Pitch    float32
}
```

Som por nome, numa posição ou numa entidade.

#### SpawnEntity

```go
type SpawnEntity struct {
	EntityID int32
	UUID     UUID
	Type     int32
	Loc      Location
	Data     int32
	Velocity Vec3
}
```

Cria um objeto não vivo.

#### SpawnLiving

```go
type SpawnLiving struct {
	EntityID int32
	UUID     UUID
	Type     int32
	Loc      Location
	HeadYaw  float32
	Velocity Vec3
}
```

Cria mobs e armor stands.

#### SpawnPlayer

```go
type SpawnPlayer struct {
	EntityID int32
	UUID     UUID
	Loc      Location
}
```

Mostra um jogador (já adicionado com `PlayerInfo`).

#### SpawnPosition

```go
type SpawnPosition struct {
	Pos   BlockPos
	Angle float32
}
```

Ponto de spawn (bússola).

#### SpectateTeleport

```go
type SpectateTeleport struct{ Target UUID }
```

Espectador pede para ir até alguém.

#### State

```go
type State int
```

Estado da conexão.

```go
const (
	StateHandshake State = iota
	StateStatus
	StateLogin
	StateConfig
	StatePlay
)
```

Handshake, status, login, configuração (1.20.2+) e jogo.

#### StopSound

```go
type StopSound struct{ Name string }
```

Para sons; nome "" = todos.

#### Subtitle

```go
type Subtitle struct{ Text Text }
```

Subtítulo.

#### TabCompleteRequest

```go
type TabCompleteRequest struct {
	Transaction int32
	Text        string
}
```

Pedido de autocompletar.

#### TabCompleteResponse

```go
type TabCompleteResponse struct {
	Transaction   int32
	Start, Length int32
	Matches       []string
}
```

Sugestões.

#### TabHeader

```go
type TabHeader struct{ Header, Footer Text }
```

Cabeçalho e rodapé do Tab.

#### Teams

```go
type Teams struct {
	Name           string
	Mode           int8
	DisplayName    Text
	FriendlyFire   bool
	SeeInvisible   bool
	NameTag        string
	Collision      string
	Color          string
	Prefix, Suffix Text
	Members        []string
}
```

Time: modo 0 criar, 1 remover, 2 atualizar, 3 adicionar, 4 tirar membros.

#### TeleportConfirm

```go
type TeleportConfirm struct{ ID int32 }
```

Cliente confirma teleporte.

#### Text

```go
type Text struct {
	Text          string  `json:"text"`
	Color         string  `json:"color,omitempty"`
	Bold          bool    `json:"bold,omitempty"`
	Italic        bool    `json:"italic,omitempty"`
	Underlined    bool    `json:"underlined,omitempty"`
	Strikethrough bool    `json:"strikethrough,omitempty"`
	Obfuscated    bool    `json:"obfuscated,omitempty"`
	NoItalic      bool    `json:"-"`
	Extra         []Text  `json:"extra,omitempty"`
	Click         *Action `json:"clickEvent,omitempty"`
	Hover         *Hover  `json:"hoverEvent,omitempty"`
}
```

Componente de chat; cores com nomes vanilla; `NoItalic` força sem itálico.

- `func C(color, s string) Text`  
  Texto colorido.
- `func Join(parts ...Text) Text`  
  Concatena componentes sem herdar estilo.
- `func Linkify(t Text) Text`  
  Copia `t` com URLs sublinhadas e clicáveis.
- `func ParseMarkup(s string) Text`  
  Interpreta `[cor:texto]`; fora dos colchetes é branco; cor desconhecida fica literal.
- `func T(s string) Text`  
  Texto simples.
- `func (t Text) Inert() Text`  
  Sem eventos de clique e hover, para mostrar o que um cliente escreveu.
- `func (t Text) JSON() string`  
  JSON do componente.
- `func (t Text) Legacy() string`  
  Com códigos §.
- `func (t Text) MarshalJSON() ([]byte, error)`  
  Emite `italic:false` quando `NoItalic`.
- `func (t Text) Plain() string`  
  Sem formatação.
- `func (t Text) WithClick(action, value string) Text`  
  Com ação de clique.
- `func (t Text) WithHover(hover Text) Text`  
  Com texto ao passar o mouse.

#### TimeUpdate

```go
type TimeUpdate struct{ Age, Time int64 }
```

Hora do mundo; `Time` negativo congela o sol.

#### Title

```go
type Title struct{ Text Text }
```

Título.

#### TitleTimes

```go
type TitleTimes struct{ FadeIn, Stay, FadeOut int32 }
```

Tempos do título em ticks.

#### Transfer

```go
type Transfer struct {
	Host string
	Port int32
}
```

Manda um cliente 1.20.5+ reconectar em `Host:Port`.

#### UUID

```go
type UUID [16]byte
```

Identificador de 128 bits.

- `func OfflineUUID(name string) UUID`  
  UUID vanilla de jogador offline.
- `func ParseUUID(s string) (u UUID, ok bool)`  
  Aceita hex com ou sem traços.
- `func (u UUID) String() string`  
  Forma com traços.

#### UnloadChunk

```go
type UnloadChunk struct{ X, Z int32 }
```

Descarrega um chunk.

#### UpdateHealth

```go
type UpdateHealth struct {
	Health     float32
	Food       int32
	Saturation float32
}
```

Vida, fome e saturação.

#### UpdateScore

```go
type UpdateScore struct {
	Entry, Objective string
	Value            int32
	Remove           bool
}
```

Define ou remove uma entrada de placar.

#### UpdateTags

```go
type UpdateTags struct{}
```

Faz o codec enviar as tags da versão.

#### UpdateViewDistance

```go
type UpdateViewDistance struct{ Distance int32 }
```

Distância de visão.

#### UpdateViewPosition

```go
type UpdateViewPosition struct{ X, Z int32 }
```

Chunk central do cliente.

#### UseAction

```go
type UseAction int32
```

Tipo de interação com entidade.

```go
const (
	UseInteract UseAction = iota
	UseAttack
	UseInteractAt
)
```

Interagir, atacar e interagir num ponto.

#### UseEntity

```go
type UseEntity struct {
	Target   int32
	Action   UseAction
	Point    Vec3
	Hand     Hand
	Sneaking bool
}
```

Interação com entidade.

#### UseItem

```go
type UseItem struct{ Hand Hand }
```

Clique direito com o item na mão.

#### Vec3

```go
type Vec3 struct{ X, Y, Z float64 }
```

Posição, deslocamento ou velocidade.

- `func (a Vec3) Add(b Vec3) Vec3`  
  Soma.
- `func (a Vec3) Block() BlockPos`  
  Bloco que contém o ponto.
- `func (a Vec3) Distance(b Vec3) float64`  
  Distância.
- `func (a Vec3) Dot(b Vec3) float64`  
  Produto escalar.
- `func (a Vec3) Len() float64`  
  Comprimento.
- `func (a Vec3) Mul(s float64) Vec3`  
  Multiplica por escalar.
- `func (a Vec3) Normalize() Vec3`  
  Vetor unitário, ou zero.
- `func (a Vec3) Sub(b Vec3) Vec3`  
  Subtrai.

#### Waypoint

```go
type Waypoint struct {
	Action  WaypointAction
	UUID    UUID
	Pos     BlockPos
	Far     bool
	Azimuth float32
}
```

Ponto na barra localizadora (1.21.6+): aponta para `Pos`, ou com `Far` só para o azimute.

#### WaypointAction

```go
type WaypointAction int32
```

Operação do waypoint.

```go
const (
	WaypointTrack WaypointAction = iota
	WaypointUntrack
	WaypointUpdate
)
```

Rastrear, parar e atualizar.

#### WindowItems

```go
type WindowItems struct {
	WindowID byte
	StateID  int32
	Items    []ItemStack
	Cursor   ItemStack
}
```

Conteúdo inteiro de uma janela.

#### WindowProperty

```go
type WindowProperty struct {
	WindowID        byte
	Property, Value int16
}
```

Valor de uma janela aberta (progresso da fornalha).

#### WorldEvent

```go
type WorldEvent struct {
	Event  int32
	Pos    BlockPos
	Data   int32
	Global bool
}
```

Evento de mundo (efeitos).

#### Writer

```go
type Writer struct{ B []byte }
```

Acrescenta tipos de rede big-endian em `B`.

- `func (w *Writer) Angle(deg float32)`  
  Ângulo em 1/256 de volta.
- `func (w *Writer) Bool(v bool)`  
  Escreve bool.
- `func (w *Writer) Byte(v byte)`  
  Escreve byte.
- `func (w *Writer) Bytes(v []byte)`  
  Escreve bytes.
- `func (w *Writer) F32(v float32)`  
  Escreve float32.
- `func (w *Writer) F64(v float64)`  
  Escreve float64.
- `func (w *Writer) I16(v int16)`  
  Escreve int16.
- `func (w *Writer) I32(v int32)`  
  Escreve int32.
- `func (w *Writer) I64(v int64)`  
  Escreve int64.
- `func (w *Writer) I8(v int8)`  
  Escreve int8.
- `func (w *Writer) NBT(c Compound)`  
  Compound raiz de nome vazio (até 1.20.1); nil = TAG_End.
- `func (w *Writer) NetworkNBT(v any)`  
  Tag raiz sem nome (1.20.2+).
- `func (w *Writer) Position(p BlockPos)`  
  Posição compactada (1.14+).
- `func (w *Writer) String(s string)`  
  Escreve string.
- `func (w *Writer) U16(v uint16)`  
  Escreve uint16.
- `func (w *Writer) UUID(u UUID)`  
  Escreve UUID.
- `func (w *Writer) VarInt(v int32)`  
  Escreve VarInt.
- `func (w *Writer) VarLong(v int64)`  
  Escreve VarLong.

### Funções

- `func AppendVarInt(b []byte, v int32) []byte`  
  Acrescenta um VarInt.
- `func ColorCode(name string) byte`  
  Código legado de uma cor; `f` se desconhecida.
- `func ErrUnsupported(state State, p Packet) error`  
  Erro de `Encode` para pacote inválido no estado.
- `func HasLink(s string) bool`  
  Há algo que `Linkify` tornaria clicável.
- `func Register(protocol int32, factory func() Codec)`  
  Registra uma versão; chame em `init`.
- `func RegisterSnapshot(number int32, factory func() Codec)`  
  Registra um snapshot pelo número que o cliente manda; o `Protocol` do codec é o da versão em que ele se baseia.
- `func Snapshots() []int32`  
  Números dos snapshots registrados, em ordem.
- `func Versions() []int32`  
  Protocolos registrados, em ordem.

### Constantes

```go
const (
	EquipMainHand = iota
	EquipOffHand
	EquipFeet
	EquipLegs
	EquipChest
	EquipHead
	EquipBody
	EquipCount
)
```

Slots de equipamento.

```go
const (
	FlagFire      = 0x01
	FlagSneaking  = 0x02
	FlagSprinting = 0x08
	FlagSwimming  = 0x10
	FlagInvisible = 0x20
	FlagGlowing   = 0x40
	FlagElytra    = 0x80
)
```

Bits de flags de entidade.

```go
const (
	PoseStanding = 0
	PoseSleeping = 2
	PoseSwimming = 3
	PoseSneaking = 5
	PoseDying    = 7
)
```

Poses (numeração 1.17).

```go
const (
	StandSmall       = 0x01
	StandArms        = 0x04
	StandNoBaseplate = 0x08
	StandMarker      = 0x10
)
```

Bits do armor stand.

```go
const (
	HandActive  = 0x01
	HandOffhand = 0x02
	HandRiptide = 0x04
)
```

Bits de estado de mão.

```go
const (
	PackLoaded int32 = iota
	PackDeclined
	PackFailed
	PackAccepted
	PackDownloaded
	PackBadURL
	PackReloadFailed
	PackDiscarded
)
```

Respostas do cliente sobre resource pack.

```go
const (
	StatusDeath       = 3
	StatusUseFinished = 9
	StatusShieldBlock = 29
	StatusShieldBreak = 30
	StatusTotem       = 35
)
```

Códigos comuns de `EntityStatus`.

```go
const (
	GameStartRain      = 1
	GameStopRain       = 2
	GameChangeMode     = 3
	GameArrowHit       = 6
	GameImmediateSpawn = 11
)
```

Motivos de `GameState`.

```go
const (
	WindowGeneric9x1 = iota
	WindowGeneric9x2
	WindowGeneric9x3
	WindowGeneric9x4
	WindowGeneric9x5
	WindowGeneric9x6
	WindowGeneric3x3
	WindowAnvil
)
```

Tipos de janela (IDs 1.17).

```go
const (
	WindowBlastFurnace = 9
	WindowFurnace      = 13
	WindowHopper       = 15
	WindowSmoker       = 21
)
```

Outros tipos de janela.

```go
const (
	SoundMaster = iota
	SoundMusic
	SoundRecords
	SoundWeather
	SoundBlocks
	SoundHostile
	SoundNeutral
	SoundPlayers
	SoundAmbient
	SoundVoice
)
```

Categorias de som.

```go
const TagKey = "guilan:tag"
```

Chave NBT de `ItemStack.Tag`.

### Variáveis

```go
var ErrBad = errors.New("protocol: malformed packet")
```

Campo malformado.

```go
var ErrShort = errors.New("protocol: packet too short")
```

Pacote curto demais.
