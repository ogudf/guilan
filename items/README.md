# items

O comportamento vanilla dos itens, como tabelas e funções puras: dano e armadura, encantamentos, poções, comida, projéteis, explosões, fluidos, colocação de blocos, tempo de quebra.

O pacote não guarda estado de jogo. Quem chama aplica o resultado e decide os limites, por exemplo onde uma explosão pode destruir ou até onde a água escorre.

O catálogo é fechado: `Sanitize` recusa o que vem do cliente e não está nele. A lista do que está coberto, completa ou parcialmente, fica em [COBERTURA.md](../guides/COBERTURA.md), gerada por `go test ./items -run Report -update`.

## Exemplo

```go
import (
	"github.com/ogudf/guilan/items"
	"github.com/ogudf/guilan/protocol"
)

func exemplos(armadura []protocol.ItemStack) float64 {
	espada := items.New("diamond_sword").
		Name(protocol.T("Lâmina")).
		Enchant("sharpness", 3).
		Unbreakable().
		Stack()

	golpe := items.Melee(items.MeleeInput{Weapon: espada, Charge: 1, OnGround: true})
	dano := items.Defend(armadura, golpe.Damage, items.DamageMelee, 0, golpe.ArmorBypass)

	salvo := items.Save(espada) // vai para o banco
	if it, ok := items.Load(salvo); ok {
		_ = items.Title(items.Name(it))
	}
	return dano
}
```

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Tipos

#### Action

```go
type Action uint8
```

O que o clique direito com um item faz.

```go
const (
	UseNone Action = iota
	UseEat
	UseDrink
	UseBow
	UseCharge
	UseBlock
	UseThrow
	UseTrident
	UseFish
	UsePlace
	UseBucket
	UseBoost
	UseCrystal
	UseIgnite
)
```

Comer e beber (segure `Ticks`, aplique `ConsumeEffects`), arco (solte para `ArrowShot`), besta (carregue; próximo clique atira), escudo (ativo após `Ticks`), arremesso (`Projectile`), tridente (`TridentThrow`), pesca (`HookPull`), colocar bloco (`PlaceBlock`), balde (`Fluids.Pour`/`Fill`), foguete planando (`Boost`), cristal do fim e isqueiro (`Ignite`).

#### ArmorStats

```go
type ArmorStats struct{ Points, Toughness, KnockbackResist float64 }
```

Atributos de uma peça de armadura.

- `func ArmorOf(name string) ArmorStats`  
  Atributos da peça pelo nome.

#### BlockSet

```go
type BlockSet struct {
	Pos   protocol.BlockPos
	State uint16
}
```

Um bloco a escrever.

- `func Ignite(g Grid, clicked protocol.BlockPos, face protocol.Face) (fire BlockSet, detonate, ok bool)`  
  Isqueiro (ou fire charge) numa face do bloco clicado. Em TNT detona na hora; senão devolve onde pôr fogo. Quem chama confere alcance e área e tira o fogo após `FireLifeTicks`.
- `func PlaceBlock(g Grid, it protocol.ItemStack, c PlaceContext) ([]BlockSet, bool)`  
  Calcula os blocos escritos ao colocar um bloco do catálogo; falha se não houver espaço. Quem chama ainda confere alcance, área e entidades, e acende TNT.

#### Builder

```go
type Builder struct {
}
```

Monta uma pilha com nome e descrição; veja `New`.

- `func New(name string) Builder`  
  Começa um item (1 unidade). Nome desconhecido dá panic.
- `func (b Builder) Clean() Builder`  
  Esconde as linhas de encantamento, atributo e inquebrável.
- `func (b Builder) Count(n int) Builder`  
  Quantidade.
- `func (b Builder) Enchant(id string, level int) Builder`  
  Adiciona um encantamento.
- `func (b Builder) Glint() Builder`  
  Brilha sem encantamento.
- `func (b Builder) Lore(lines ...protocol.Text) Builder`  
  Linhas de descrição.
- `func (b Builder) Name(t protocol.Text) Builder`  
  Nome exibido, sem o itálico de nomes personalizados.
- `func (b Builder) Stack() protocol.ItemStack`  
  O resultado.
- `func (b Builder) Tag(tag string) Builder`  
  Marca do jogo, guardada no servidor.
- `func (b Builder) Unbreakable() Builder`  
  Nunca se desgasta.

#### Class

```go
type Class uint8
```

Capacidades táticas (para um bot, por exemplo).

```go
const (
	ClassMelee Class = 1 << iota
	ClassRanged
	ClassHeal
	ClassBlock
	ClassMobility
	ClassControl
	ClassDefense
)
```

Corpo a corpo, distância, cura, bloqueio, mobilidade, controle e defesa (bits).

- `func ClassOf(it protocol.ItemStack) Class`  
  Capacidades de uma pilha, considerando a poção.
- `func (c Class) Has(q Class) bool`  
  Informa se todas as capacidades de `q` estão presentes.
- `func (c Class) String() string`  
  Nome das capacidades.

#### Cloud

```go
type Cloud struct {
	Radius float64
	Age    int
}
```

Área deixada por uma poção persistente.

- `func NewCloud() Cloud`  
  Nuvem nova.
- `func (c *Cloud) Tick() (apply, alive bool)`  
  Envelhece a nuvem e informa se existe e se deve aplicar (após 10 ticks, a cada 5, no máximo uma vez por segundo por alvo). Após afetar alguém, chame `Used`.
- `func (c *Cloud) Used()`  
  Encolhe a nuvem.

#### Coverage

```go
type Coverage uint8
```

Quanto do comportamento vanilla o pacote modela.

```go
const (
	CoverPartial Coverage = iota + 1
	CoverComplete
)
```

Parcial ou completo.

- `func (c Coverage) String() string`  
  Nome do nível.

#### DamageSource

```go
type DamageSource uint8
```

Causa do dano, para armadura e proteção.

```go
const (
	DamageMelee DamageSource = iota
	DamageProjectile
	DamageExplosion
	DamageFire
	DamageBurn
	DamageFall
	DamageMagic
	DamageFreeze
	DamageContact
	DamageDrown
	DamageSuffocation
)
```

Corpo a corpo, projétil, explosão, fogo/lava, queimadura, queda, magia, congelamento, contato (cacto, arbusto), afogamento e sufocamento. A armadura conta para os quatro primeiros e para o contato; os demais ignoram os pontos de armadura.

#### Effect

```go
type Effect struct {
	Name  string
	Level int
	Ticks int
}
```

Aplicação de efeito: nome, nível (1 = I) e ticks (0 = instantâneo).

- `func ConsumeEffects(it protocol.ItemStack) []Effect`  
  Efeitos de comer ou beber a pilha. Leite e mel limpam efeitos (veja `Use`).
- `func PotionEffects(it protocol.ItemStack) []Effect`  
  Efeitos de poção ou flecha, com a duração daquele item (persistente 1/4, flecha 1/8).
- `func Totem() []Effect`  
  O que o totem da imortalidade aplica ao morrer (vida vira 1 e os efeitos são substituídos).

#### Enchantment

```go
type Enchantment struct {
	Name     string
	MaxLevel int
	Target string
	Group string
}
```

Regras de um encantamento: nome, nível máximo, alvo (`armor`, `head`, `sword`, `digger`, `bow` etc.) e grupo (mutuamente exclusivos).

- `func Enchantments() []Enchantment`  
  Lista as regras.
- `func FindEnchantment(name string) (Enchantment, bool)`  
  Busca por qualquer nome vanilla.

#### FluidWorld

```go
type FluidWorld interface {
	Block(protocol.BlockPos) uint16
	SetBlock(protocol.BlockPos, uint16) bool
}
```

Mundo onde a simulação de fluidos escreve.

#### Fluids

```go
type Fluids struct {
	World FluidWorld
	Allow func(protocol.BlockPos) bool
	Changed func(protocol.BlockPos)
}
```

Água e lava derramadas por jogadores, uma por partida. Só escreve onde `Allow` permite e lembra seus blocos, então o mapa não muda. `Changed` é chamado após cada escrita. Não é seguro em concorrência.

- `func (f *Fluids) Fill(p protocol.BlockPos) (string, bool)`  
  Recolhe num balde um bloco fonte colocado por jogador.
- `func (f *Fluids) Owns(p protocol.BlockPos) bool`  
  Informa se o bloco foi escrito pela simulação (quebrável e explodível).
- `func (f *Fluids) Pour(p protocol.BlockPos, fluid string) bool`  
  Esvazia um balde de `water`, `lava` ou `powder_snow` em `p`.
- `func (f *Fluids) Tick()`  
  Avança o fluxo em um tick.
- `func (f *Fluids) Update(p protocol.BlockPos)`  
  Agenda os fluidos em volta de um bloco mudado.

#### FoodStats

```go
type FoodStats struct {
	Nutrition  int
	Saturation float64
	Ticks      int
	Always     bool
	Effects    []Effect
	Chance     float64
	Remainder  string
}
```

Atributos de um comestível: nutrição, saturação, ticks para comer, se pode sempre, efeitos com chance (0 = sempre) e o item que sobra.

- `func FoodOf(name string) (FoodStats, bool)`  
  Atributos pelo nome.

#### Grid

```go
type Grid interface {
	Block(protocol.BlockPos) uint16
}
```

Leitura de um mundo.

#### Info

```go
type Info struct {
	ID       int32
	Name     string
	Kind     Kind
	Class    Class
	MaxStack int
	Min      int32
	Coverage Coverage
	Note     string
}
```

Um item do catálogo: ID, nome, família, capacidades, pilha máxima, protocolo mínimo, cobertura e o que falta.

- `func ByName(name string) (Info, bool)`  
  Item do catálogo pelo nome.
- `func Editor() []Info`  
  O catálogo inteiro.
- `func Get(id int32) (Info, bool)`  
  Item do catálogo pelo ID.

#### Kind

```go
type Kind uint8
```

Família de um item.

```go
const (
	Block Kind = iota
	Weapon
	Tool
	Armor
	Food
	Potion
	Ammo
	Throwable
	Utility
	Misc
)
```

Bloco, arma, ferramenta, armadura, comida, poção, munição, arremessável, utilitário e outros (sem comportamento).

- `func (k Kind) String() string`  
  Nome da família.

#### MeleeInput

```go
type MeleeInput struct {
	Weapon             protocol.ItemStack
	Charge             float64
	Strength, Weakness int
	FallDistance       float64
	OnGround           bool
	Sprinting          bool
	Speed              float64
	Target             string
	TargetAquatic      bool
}
```

Descreve um golpe: arma, carga (0..1), níveis de força/fraqueza, distância de queda, no chão, correndo, velocidade (lanças), tipo do alvo e se é aquático.

#### MeleeResult

```go
type MeleeResult struct {
	Damage    float64
	Critical  bool
	Smash     bool
	WindBurst float64
	Sweep     float64
	Knockback float64
	FireTicks int
	BreakShield bool
	ArmorBypass float64
	SlowTicks   int
}
```

Resultado antes da armadura: dano, crítico, ataque de queda da maça, `WindBurst`, dano de varredura, empurrão extra, fogo, quebra de escudo (100 ticks), fração de armadura ignorada e lentidão.

- `func Melee(in MeleeInput) MeleeResult`  
  Resolve um golpe com as fórmulas vanilla.

#### PlaceContext

```go
type PlaceContext struct {
	Against protocol.BlockPos
	Face    protocol.Face
	Yaw     float32
}
```

O clique que coloca um bloco: bloco clicado, face e yaw.

#### ProjectileKind

```go
type ProjectileKind uint8
```

Tipo de coisa voando.

```go
const (
	ProjNone ProjectileKind = iota
	ProjArrow
	ProjSnowball
	ProjEgg
	ProjPearl
	ProjPotion
	ProjTrident
	ProjWind
	ProjIceBall
)
```

Flecha, bola de neve, ovo, pérola, poção, tridente, carga de vento e bola de gelo.

#### ProjectileStats

```go
type ProjectileStats struct {
	Entity        string
	Speed         float64
	Gravity, Drag float64
	Damage        float64
	Pitch         float32
}
```

Valores de voo e acerto: entidade, velocidade (blocos/tick), gravidade, arrasto, dano e ajuste de pitch.

- `func Projectile(k ProjectileKind) ProjectileStats`  
  Valores de um tipo.
- `func (s ProjectileStats) Step(pos, vel protocol.Vec3) (protocol.Vec3, protocol.Vec3)`  
  Avança o projétil um tick.

#### Saved

```go
type Saved struct {
	Item  string `json:"item"`
	Data  []byte `json:"data,omitempty"`
	Extra []byte `json:"extra,omitempty"`
}
```

Pilha inteira para guardar em banco: o item pelo nome (sobrevive a mudanças de ID), demais campos e NBT.

- `func Save(it protocol.ItemStack) Saved`  
  Converte uma pilha no que `Load` lê.

#### Shot

```go
type Shot struct {
	Speed     float64
	Damage    float64
	Critical  bool
	Punch     int
	FireTicks int
	Pierce    int
	Effects   []Effect
	KeepArrow bool
	Rocket    bool
	Yaws      []float64
}
```

Uma flecha saindo de arco ou besta: velocidade, dano por bloco/tick, crítico, punch, fogo, perfuração, efeitos, flecha mantida, foguete e desvios em graus (`Yaws`, uma flecha cada).

- `func ArrowShot(weapon, ammo protocol.ItemStack, ticks int) (Shot, bool)`  
  O tiro de um arco segurado por `ticks`, ou de uma besta carregada. Falha com puxada fraca ou outro item.
- `func (s Shot) HitDamage(speed float64) float64`  
  Dano ao acertar em `speed`, antes da armadura.

#### Trident

```go
type Trident struct {
	Loyalty   int
	Riptide   float64
	Lightning bool
}
```

Arremesso de tridente: lealdade, riptide (lança o próprio jogador) e raio (channeling).

- `func TridentThrow(it protocol.ItemStack, ticks int, inWater bool) (Trident, bool)`  
  Arremesso após `ticks`; riptide falha fora d'água.

#### Use

```go
type Use struct {
	Action        Action
	Ticks         int
	Cooldown      int
	Consumes      bool
	Remainder     string
	Projectile    ProjectileKind
	ClearsEffects bool
	ClearsPoison  bool
}
```

O clique direito de uma pilha: ação, ticks, cooldown, se consome, sobra, projétil e limpeza de efeitos ou veneno.

- `func UseOf(it protocol.ItemStack) Use`  
  Comportamento do clique direito.

#### WeaponStats

```go
type WeaponStats struct{ Damage, Speed float64 }
```

Dano e velocidade de ataque.

- `func WeaponOf(name string) WeaponStats`  
  Atributos do item; os demais batem como punho.

### Funções

- `func Activate(state uint16, held protocol.ItemStack) (next uint16, consumes, explodes bool)`  
  Clique direito numa âncora de respawn ou cama colocada: o bloco a escrever (carga) ou aviso de explosão.
- `func Allowed(id int32) bool`  
  Informa se o item está no catálogo.
- `func Blast(g Grid, center protocol.Vec3, power float64, roll func() float64, destroy func(protocol.BlockPos) bool) []protocol.BlockPos`  
  Blocos que uma explosão destrói (ray march vanilla). `destroy` só deve aceitar blocos colocados por jogadores; os outros ainda param os raios.
- `func BlastResistance(state uint16) float64`  
  Resistência a explosão dos blocos colocáveis.
- `func BlockOf(it protocol.ItemStack) (uint16, bool)`  
  Estado padrão do bloco que a pilha coloca.
- `func Boost(vel, look protocol.Vec3) protocol.Vec3`  
  Um tick de foguete empurrando quem plana.
- `func Bounce(state uint16, vy float64, sneaking bool) (float64, float64)`  
  Velocidade vertical após cair e fração do dano de queda.
- `func BowPower(ticks int) float64`  
  Força da puxada (0..1).
- `func BreakTicks(state uint16, tool protocol.ItemStack) int`  
  Ticks para quebrar o bloco com a ferramenta; -1 = inquebrável.
- `func Broken(g Grid, pos protocol.BlockPos, tool protocol.ItemStack) uint16`  
  Estado que sobra ao quebrar (gelo vira água).
- `func CanEnchant(item string, e Enchantment) bool`  
  Informa se o vanilla permite `e` no item.
- `func ChainFuse(roll float64) int`  
  Pavio de TNT acesa por outra explosão.
- `func Charge(ticks int, speed float64) float64`  
  Progresso do cooldown de ataque (0..1).
- `func Chicks(roll float64) int`  
  Quantos pintinhos um ovo gera.
- `func ChorusTeleport(g Grid, from protocol.Vec3, roll func() float64, allow func(protocol.Vec3) bool) (protocol.Vec3, bool)`  
  Para onde a fruta coral leva: até 8 blocos, em chão sólido e aceito por `allow`.
- `func Compatible(a, b Enchantment) bool`  
  Informa se dois encantamentos podem coexistir.
- `func CrystalBase(state uint16) bool`  
  Informa se o cristal do fim pode ser posto no bloco.
- `func Defend(armor []protocol.ItemStack, damage float64, src DamageSource, resistance int, breach float64) float64`  
  Aplica armadura, resistência e proteção; `breach` é `MeleeResult.ArmorBypass`.
- `func EffectMin(name string) int32`  
  Protocolo que introduziu um efeito.
- `func EnchantMin(name string) int32`  
  Protocolo que introduziu um encantamento.
- `func ExplosionDamage(power, dist, exposure float64) (damage, impact float64)`  
  Dano e empurrão de uma explosão a `dist`, com exposição 0..1.
- `func FrostWalkerRadius(level int) int`  
  Raio em que Frost Walker congela água.
- `func FuseLabel(ticksLeft int) protocol.Text`  
  Contagem sobre TNT acesa, de verde a vermelho.
- `func GlideStep(vel, look protocol.Vec3, pitch float32) protocol.Vec3`  
  Um tick de voo de elytra.
- `func Harvests(state uint16, tool protocol.ItemStack) bool`  
  Informa se quebrar o bloco com a ferramenta rende o item.
- `func HookPull(owner, target protocol.Vec3) protocol.Vec3`  
  Velocidade somada ao ser puxado pelo anzol.
- `func IceBallHit(speed float64) (damage, knock float64)`  
  Dano e empurrão da bola de gelo.
- `func Instant(name string) bool`  
  Efeito que age uma vez.
- `func InstantAmount(name string, level int) float64`  
  Vida curada (ou tirada, em `instant_damage`).
- `func KnockbackScale(armor []protocol.ItemStack) float64`  
  Fração do empurrão que passa pela armadura.
- `func Level(it protocol.ItemStack, name string) int`  
  Nível de um encantamento na pilha.
- `func Load(s Saved) (protocol.ItemStack, bool)`  
  Restaura uma pilha salva; false se vazia, desconhecida ou corrompida.
- `func LoadoutVersion(invs ...[]protocol.ItemStack) int32`  
  Protocolo mais antigo que tem todos os inventários.
- `func Lookup(name string, count int) (protocol.ItemStack, bool)`  
  Pilha por nome, sem panic (ao contrário de `mcdata.ItemID`), para nomes de banco ou configuração.
- `func MaxDurability(name string) int`  
  Durabilidade máxima; 0 se não desgasta.
- `func MaxLevelOn(stacks []protocol.ItemStack, name string) int`  
  Maior nível de um encantamento entre as pilhas.
- `func MinVersion(it protocol.ItemStack) int32`  
  Protocolo da coisa mais nova na pilha.
- `func Name(it protocol.ItemStack) string`  
  Nome vanilla; "" se vazia.
- `func PeriodicHealth(name string, level, tick int, health float64) float64`  
  Variação de vida do efeito neste tick. Veneno nunca tira o último ponto.
- `func PotionName(it protocol.ItemStack) string`  
  Poção da pilha sem namespace; "" se nenhuma.
- `func Potions() []string`  
  Nomes válidos de poção, com `long_` e `strong_`.
- `func Replaceable(state uint16) bool`  
  Bloco que colocação ou fluido podem sobrescrever.
- `func Report() string`  
  Gera o texto de `guides/COBERTURA.md`.
- `func ResetsFall(state uint16) bool`  
  Bloco que cancela a queda.
- `func Sanitize(in protocol.ItemStack) (protocol.ItemStack, bool)`  
  Reconstrói uma pilha vinda do cliente, mantendo só o permitido no vanilla; false se vazia ou fora do catálogo.
- `func SanitizeInventory(inv []protocol.ItemStack) []protocol.ItemStack`  
  `Sanitize` em cada slot, mantendo posições.
- `func SmashBonus(dist float64) float64`  
  Dano extra da maça após cair `dist`.
- `func Soup(name string) bool`  
  Ensopado, tomado com um clique.
- `func SpeedFactor(speed, slowness int) float64`  
  Multiplicador de velocidade de speed e slowness.
- `func SplashScale(dist float64) float64`  
  Força de uma poção arremessável à distância `dist`.
- `func ThornsDamage(armor []protocol.ItemStack, chance, amount float64) float64`  
  Dano refletido por thorns, com duas rolagens.
- `func Title(name string) string`  
  Nome do item para jogadores; sem tradução fica em inglês.
- `func Useful(e Enchantment) bool`  
  Informa se o encantamento muda algo numa partida.
- `func Wear(it *protocol.ItemStack, n int, roll float64) bool`  
  Soma desgaste; `roll` decide unbreaking; informa se quebrou.
- `func WindBurst(dist float64) float64`  
  Força do empurrão da carga de vento.

### Constantes

```go
const (
	LavaDamage      = 4.0
	LavaBurnTicks   = 15 * tps
	BurnDamage      = 1.0
	FreezeAfter     = 140
	FreezeDamage    = 1.0
	TurtleHelmetAir = 10 * tps
)
```

Dano ambiental (lava, queimadura, congelamento, ar do capacete de tartaruga).

```go
const (
	PowerTNT     = 4.0
	PowerCrystal = 6.0
	PowerAnchor  = 5.0
	FuseTicks    = 60
)
```

Potências de explosão e pavio.

```go
const (
	FireLifeTicks = 8 * tps
	FireDamage    = 1.0
	FireBurnTicks = 8 * tps
)
```

Fogo de isqueiro: contido, não se espalha e apaga sozinho.

```go
const (
	PearlDamage     = 5.0
	SnowballKnock   = .4
	IceFreezeTicks  = 100
	WindBurstRadius = 2.4
)
```

Outros efeitos de projéteis.

```go
const Oldest int32 = 107
```

Protocolo mais antigo suportado (1.9).

```go
const PotionKey = "Potion"
```

Tag de `ItemStack.Extra` com o nome da poção.

```go
const SoupHeal = 2
```

Vida dada por uma sopa.
