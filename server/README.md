# server

O coração do motor: mundos, jogadores, entidades, inventário, comandos, eventos, boss bar, hologramas, manequins, física e o console.

Cada `World` roda na própria goroutine a 20 ticks por segundo e é dono do que está nele. Um coordenador cuida de entradas e saídas, e tudo conversa por mensagens que não bloqueiam. Para tocar num jogador de fora, use `Player.Do`; para trabalho lento, `Async`.

O jogo estende o comportamento registrando funções em `Server.Hooks` (ver [Hook](#hook)). Jogadores virtuais, sem conexão, servem para bots.

O pacote não envia lista de jogadores, times nem scoreboard: isso é da interface do seu jogo, e um jogador precisa estar na lista antes de a entidade dele aparecer.

## Exemplos

Criar e iniciar um servidor sem rede (com rede, use `guilan.Start`):

```go
import (
	"time"

	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/world"
)

func roda() error {
	s := server.New(server.Options{ViewDistance: 6})
	w, err := s.NewWorld("lobby", world.NewFlat(32, 63))
	if err != nil {
		return err
	}

	s.Hooks.Join.Add(server.Pass(func(p *server.Player) {
		s.Broadcast(protocol.T(p.Name() + " entrou"))
	}))
	s.Commands.Register(server.Command{
		Name:       "voar",
		PlayerOnly: true,
		Run: func(c *server.CommandContext) {
			c.Player.SetFlight(true, true)
			c.Reply(protocol.T("voando"))
		},
	})

	if err := s.Start(); err != nil {
		return err
	}
	defer s.Stop(protocol.T("até logo"), 5*time.Second)

	w.Post(func() {
		w.Spawn(server.NewHologram(protocol.Vec3{Y: 66}, protocol.T("Olá")))
	})
	_, err = s.AddVirtualPlayer("bot", nil, w, protocol.At(0, 64, 0), protocol.Survival)
	return err
}
```

Entidades, boss bar e trabalho lento:

```go
import (
	"context"

	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

// na goroutine do mundo do jogador
func extras(p *server.Player, bar *server.BossBar) {
	bar.Add(p)
	bar.SetProgress(0.5)

	porco := p.World().Spawn(server.NewEntity("pig", p.Location()))
	porco.MoveTo(protocol.Vec3{X: 10, Y: 64}, 0.2)

	if p.Cooldown("moedas", 20*5) {
		p.Async(func(context.Context) func() {
			saldo := "10" // aqui iria o banco
			return func() { p.Message(protocol.T("Saldo: " + saldo)) }
		})
	}
}
```

## Fome

Ligada por padrão, com as regras do jogo: correr, nadar, pular, quebrar blocos, atacar, levar dano e regenerar dão exaustão; a cada 4 pontos cai a saturação e, sem ela, a comida. Barra cheia regenera a vida (mais rápido com saturação) e barra vazia tira vida. Nada gasta em criativo, espectador ou sala restrita.

O servidor também termina a refeição: comidas (com seus efeitos), leite, mel, fruta do coro e fatias de bolo. Bolo não é comido em mundo `Protected`. Os efeitos das comidas seguem [Efeitos](#efeitos).

Desligada por padrão: ligue no servidor inteiro com `Options.Hunger` ou num mundo com `World.Hunger`. Sem ela, a barra aparece cheia, nada é gasto e comer fica por conta do jogo; ao voltar a um mundo com fome o jogador recebe a barra que tinha. Mundos `Manual` não têm fome.

```go
func mundos(lobby, survival *server.World) {
	survival.Hunger = true
	survival.Rules.Starvation = server.StarveHard // morre de fome
}
```

| Ajuste | Efeito |
|---|---|
| `Rules.Starvation` | `StarveNormal` (padrão, para em meio coração), `StarveEasy` (5 corações), `StarveHard` (mata), `StarveNever` |
| `Rules.NoNaturalRegen` | barra cheia não cura |

Eventos (em `server.Hooks` e, nos plugins, `OnEat` etc.). Todos aceitam `SetCancelled`:

| Hook | Quando | O que dá para mudar |
|---|---|---|
| `Eat` | antes de a refeição terminar (`Cake` preenchido no bolo) | `Food`: nutrição, saturação, efeitos e sobra |
| `FoodChange` | antes de as regras mudarem comida ou saturação | `Food`, `Saturation` |
| `Exhaust` | antes de somar exaustão, com o motivo em `Reason` | `Amount` |
| `Regen` | antes da regeneração natural | `Amount` |
| `Starve` | antes do dano de fome | `Damage` |

Para impedir que alguém comece a comer, cancele o `Use`. `SetFood`, `SetSaturation` e `SetHealth` não disparam eventos. `Food`, `Saturation` e `Exhaustion` leem os valores, para salvar no seu banco, e `AddExhaustion` cansa o jogador. Voltar à vida com `SetHealth` enche a barra.

## Redstone

Desligado por padrão. Ligue no servidor inteiro com `Options.Redstone` ou num mundo com `World.Redstone`. Mundos `Manual` não têm redstone.

```go
cfg := guilan.Config{Server: server.Options{Redstone: true}} // todos os mundos

func mundos(redstone *server.World) {
	redstone.Redstone = true // só este
}
```

O motor segue o modelo do jogo (26.4): a ordem das atualizações de vizinho e de forma, os ticks agendados com prioridade, os eventos de bloco e o pistão em movimento. Circuitos que dependem disso (quase-conectividade, pulsos curtos, travas, ordem do fio) se comportam como no vanilla.

- **Fontes**: alavanca, botões, placas de pressão, bloco de redstone, tocha (com queima), sensor de luz solar, observador, armadilha de fio e gancho, baú com armadilha, alvo, para-raios, trilho detector e sensores sculk.
- **Circuito**: fio (em cruz ou ponto), repetidor e comparador.
- **Acionados**: lâmpada, lâmpada de cobre, portas, alçapões, portões, pistões (quase-conectividade, slime e mel), bloco musical, sino, TNT, trilhos, estante (`_shelf`), dripleaf grande e, com o pacote [containers](../containers/), ejetor, liberador, fabricador e funil (travado por sinal).
- **Com a mão**: alavancas, botões, repetidores, comparadores, sensor de luz, bloco musical, sino, fio, e portas, alçapões e portões de madeira. Não em mundo `Protected` nem como espectador.

O que o circuito quebra vira item com o pacote [drops](../drops/).

`World.SetBlock` age como o jogo: o bloco avisa os vizinhos na hora. Mudanças por `World.Blocks.SetBlock` (as ferramentas de construção) só são processadas no tick seguinte. Um mapa carregado fica como foi salvo até algo mudar perto; a força de saída dos comparadores não é salva.

### O que ainda difere do jogo

- Não há física de carrinho: o trilho detector percebe o carrinho, mas os trilhos motorizados e ativadores não agem sobre ele.
- O ejetor só tem comportamento próprio para TNT, isqueiro, baldes, caixa de shulker, flechas, bolas de neve e ovos; o resto é cuspido como item.
- Não há toca-discos, tela do atril (use `PulseLectern`), comandos em blocos de comando nem espaços desativados no fabricador.
- O comparador não lê molduras, estantes, vasos, blocos de comando e estátuas: responda pelo `ComparatorSignal`.
- O sculk só ouve colocar, quebrar, usar, pisar e projéteis; lã não abafa, ametista não ressoa e não há shrieker.
- O minério de redstone apaga por um tempo sorteado, não por tick aleatório.

Para o que o jogo não faz sozinho há `World.UpdateRedstone(pos)` (releia o que mudou sem ser um bloco), `World.PrimeTNT(pos)`, `World.Vibrate(pos, frequência)`, `World.PulseLectern(pos)` e `World.SetChestViewers(pos, n)`.

| Hook | Quando | O que dá para mudar |
|---|---|---|
| `Redstone` | antes de um sinal mudar um bloco | `New`; cancelar mantém `Old` |
| `Piston` | antes de o pistão estender ou recolher | cancelar segura o pistão |
| `NoteBlock` | antes de o bloco musical tocar | `Instrument`, `Note` |
| `RedstoneUse` | antes de o jogador usar alavanca, botão etc. | `New`; cancelar recusa |
| `ComparatorSignal` | quando um comparador lê um bloco | `Found`, `Signal` |
| `Dispense` | antes de ejetor, liberador ou fabricador agir | cancelar impede (ou faça você) |
| `TNT` | antes de a TNT acender | `Fuse`; cancelar mantém o bloco |
| `BlockDrop` | antes de o bloco quebrado pelo circuito virar item | devolver `false` impede o item |

Nos plugins são `OnRedstone`, `OnPiston`, `OnNoteBlock`, `OnRedstoneUse`, `OnComparatorSignal`, `OnDispense`, `OnTNT` e `OnBlockDrop`.

```go
func eventos(s *server.Server) {
	s.Hooks.Piston.Add(func(e *server.PistonEvent) bool {
		e.Cancelled = e.World.Name() == "guilan:spawn"
		return true
	})
	s.Hooks.ComparatorSignal.Add(func(e *server.ComparatorEvent) bool {
		if mcdata.BlockName(e.World.Block(e.Pos)) == "gold_block" {
			e.Found, e.Signal = true, 15
		}
		return true
	})
}
```

## Efeitos

`Player.AddEffect` mostra o efeito no cliente e o servidor faz o que o cliente não faz sozinho. `ticks` 0 ou menos dura até ser removido, e morrer encerra todos.

| Efeitos | O que acontece |
|---|---|
| `speed`, `slowness`, `haste`, `mining_fatigue`, `jump_boost`, `levitation`, `slow_falling`, `dolphins_grace`, `nausea`, `blindness`, `night_vision`, `darkness` | o próprio cliente aplica |
| `poison`, `wither`, `freezing` | dano periódico (veneno não mata) |
| `regeneration`, `instant_health`, `instant_damage` | cura ou dano; os instantâneos não ficam ativos |
| `hunger`, `saturation` | mexem na barra de fome |
| `absorption`, `health_boost` | vida extra |
| `invisibility`, `glowing` | marcam a entidade para os outros jogadores |
| `fire_resistance`, `resistance`, `strength`, `weakness`, `jump_boost`, `slow_falling` | regras de [combat](../combat/): fogo, dano, golpe e queda |
| `infested`, `oozing`, `weaving`, `wind_charged` | peixes-prateados ao levar dano; slimes, teias (fora de área protegida) ou rajada de vento ao morrer |
| `water_breathing`, `conduit_power`, `luck`, `bad_luck`, `bad_omen`, `hero_of_the_village` | o motor só mostra: não tem loot nem invasões, e o afogamento que as duas primeiras evitam é de [combat](../combat/README.md#blocos) |

Em mundo `Manual` o servidor só mostra o efeito. Dois hooks (`OnEffect` e `OnEffectAction` nos plugins) permitem recusar:

| Hook | Quando | O que dá para mudar |
|---|---|---|
| `Effect` | antes de o jogador receber um efeito (`AddEffect` devolve false se recusado) | nome, amplificador, duração e partículas |
| `EffectAction` | antes de cada ação de um efeito ativo, como um dano de veneno | `Amount`; cancelar pula só aquela vez |

Efeitos que só o cliente aplica não passam por `EffectAction`. A vida extra de `health_boost` só aparece em clientes anteriores à 1.20.5 e nas 1.20.5/1.20.6: nas mais novas o atributo ainda não é enviado.

## Conquistas

Desligadas por padrão. Ligue no servidor inteiro com `Options.Advancements` ou num mundo com `World.Advancements`; só clientes 1.12 ou mais novos as têm. Num mundo sem elas a tela fica vazia e nada é ganho. Quem completa uma é anunciado no chat com a tradução do próprio jogo (`chat.type.advancement.*`) e recebe a experiência dela.

O servidor verifica sozinho o que consegue ver: itens no inventário, blocos colocados e mortes (de outros ou do jogador). Comida e leite o servidor termina e conta; poções, e toda refeição com a fome desligada, quem termina é o jogo, que avisa com `Player.Consumed`. O resto (biomas, dimensões, domesticar, fabricar...) só é ganho com `Player.Grant` ou `Player.GrantAdvancement`.

O progresso é `AdvancementProgress`, uma linha por critério, que serve de modelo GORM para o seu PostgreSQL:

```go
import (
	"context"

	"github.com/ogudf/guilan/server"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func guardaConquistas(s *server.Server, db *gorm.DB) error {
	if err := db.AutoMigrate(&server.AdvancementProgress{}); err != nil {
		return err
	}
	s.Hooks.Join.Add(server.Pass(func(p *server.Player) {
		var rows []server.AdvancementProgress
		if err := db.Where("player = ?", p.UUID().String()).Find(&rows).Error; err != nil {
			s.Log().Error("conquistas", "erro", err)
		}
		p.LoadAdvancements(rows)
	}))
	s.Hooks.Criterion.Add(server.Pass2(func(p *server.Player, row server.AdvancementProgress) {
		p.Async(func(ctx context.Context) func() {
			if err := db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&row).Error; err != nil {
				s.Log().Error("conquistas", "erro", err)
			}
			return nil
		})
	}))
	return nil
}
```

`Join` roda no coordenador: a consulta ali segura as outras entradas enquanto dura. Para não segurar, carregue com `Player.Async`, sabendo que algo ganho nesse intervalo pode ser anunciado de novo.

## Luz, dia e chuva

Cada mundo calcula a própria luz (céu e blocos), tem um dia de 20 minutos que começa ao meio-dia e um ciclo de chuva e tempestade, com raios. A luz vem calculada; o sol e o clima ficam parados até o mundo ligar os ciclos em `Rules`:

```go
import "github.com/ogudf/guilan/server"

// no Setup, ou na goroutine do mundo
func lobbyParado(w *server.World) {
	w.Rules.DayCycle = true     // o sol anda
	w.Rules.WeatherCycle = true // o tempo muda sozinho
	w.Rules.FullBright = true     // sem cálculo de luz: tudo claro

	w.SetTime(server.Midnight) // o jogo continua podendo mudar a hora
	w.SetWeather(server.Thunder) // e o tempo: Clear, Rain ou Thunder
}
```

Mundos `Manual` não recebem nada disso: quem os opera envia. Lajes e escadas barram a luz pelas faces que preenchem. Quando um bloco muda, a luz nova vai aos clientes 1.14+ (os mais antigos a calculam sozinhos).

`SetWeather(server.Rain, 20*60)` faz chover por um minuto e depois limpa; sem a duração, fica até o ciclo virar. `Strike` solta um raio. Os raios são só visuais: não queimam nem ferem.

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Tipos

#### BarColor

```go
type BarColor int32
```

Cor de uma boss bar.

```go
const (
	BarPink BarColor = iota
	BarBlue
	BarRed
	BarGreen
	BarYellow
	BarPurple
	BarWhite
)
```

Cores disponíveis.

#### BarFlags

```go
type BarFlags byte
```

Efeitos da boss bar no céu e na música de quem a vê.

```go
const (
	BarDarkenSky BarFlags = 1 << iota
	BarBossMusic
	BarFog
)
```

Escurecer o céu, música de chefe e névoa.

#### BarStyle

```go
type BarStyle int32
```

Como a barra é dividida.

```go
const (
	BarSolid BarStyle = iota
	BarNotched6
	BarNotched10
	BarNotched12
	BarNotched20
)
```

Lisa ou com 6, 10, 12 ou 20 divisões.

#### BlockContactEvent

```go
type BlockContactEvent struct {
	Cancel
	Entity    *Entity
	Pos       protocol.BlockPos
	State     uint16
	Damage    float32
	Kind      items.DamageSource
	Fire      int
	Effect    string
	Amplifier int8
	Ticks     int32
}
```

Bloco prestes a agir em quem encosta nele; cancele para poupar a entidade desta vez, ou mude o que acontece. `Damage` é antes da armadura (0 = nenhum), `Fire` são os ticks em chamas e `Effect`, com `Amplifier` e `Ticks`, é o efeito de poção dado a um jogador ("" = nenhum).

#### BossBar

```go
type BossBar struct {
}
```

Barra no topo da tela, compartilhada pelos jogadores adicionados: uma mudança chega a todos. Sobrevive a respawn e troca de mundo e descarta quem desconecta. Todos os métodos são seguros em qualquer goroutine.

- `func NewBossBar(title protocol.Text, color BarColor) *BossBar`  
  Barra cheia e lisa que ninguém vê ainda.
- `func (b *BossBar) Add(p *Player)`  
  Mostra a barra ao jogador. Chame a partir de `Hooks.Join`. Não faz nada se já vê ou desconectou.
- `func (b *BossBar) Color() BarColor`  
  Cor.
- `func (b *BossBar) Flags() BarFlags`  
  Flags.
- `func (b *BossBar) Has(p *Player) bool`  
  Informa se o jogador vê a barra.
- `func (b *BossBar) Progress() float32`  
  Preenchimento, de 0 a 1.
- `func (b *BossBar) Remove(p *Player)`  
  Esconde a barra do jogador.
- `func (b *BossBar) RemoveAll()`  
  Esconde de todos; pode ser reutilizada.
- `func (b *BossBar) SetColor(color BarColor)`  
  Muda a cor.
- `func (b *BossBar) SetFlags(flags BarFlags)`  
  Troca as flags.
- `func (b *BossBar) SetProgress(progress float32)`  
  Preenche a barra; fora de 0..1 é limitado.
- `func (b *BossBar) SetStyle(style BarStyle)`  
  Muda as divisões.
- `func (b *BossBar) SetTitle(title protocol.Text)`  
  Muda o texto. Como os outros setters, não envia nada se o valor não mudou.
- `func (b *BossBar) Style() BarStyle`  
  Divisões.
- `func (b *BossBar) Title() protocol.Text`  
  Título.
- `func (b *BossBar) Viewers() []*Player`  
  Quem vê a barra, sem ordem.

#### Cancel

```go
type Cancel struct{ Cancelled bool }
```

Embutido em eventos que podem ser recusados.

#### ChatEvent

```go
type ChatEvent struct {
	Cancel
	Player  *Player
	Message string
}
```

Uma linha de chat; cancele para entregá-la você mesmo.

#### Command

```go
type Command struct {
	Name    string
	Aliases []string
	Help    string
	OpOnly  bool
	PlayerOnly bool
	Secret     bool
	Allow func(*Player) bool
	Run   func(*CommandContext)
	Complete func(*CommandContext) []string
}
```

Um comando com barra. `Run` roda na goroutine do mundo de quem enviou, ou no coordenador para o console. `OpOnly`, `PlayerOnly` (recusa o console), `Secret` (argumentos nunca vão a log), `Allow` (esconde de quem recusar; o console sempre pode; qualquer goroutine), `Complete` (sugestões para o último argumento).

#### CommandContext

```go
type CommandContext struct {
	Server *Server
	Player *Player
	Name   string
	Args   []string
	Line   string
}
```

Uma invocação. `Player` é nil no console; `Line` é o texto depois do nome.

- `func (c *CommandContext) Reply(t protocol.Text)`  
  Responde a quem enviou.

#### Commands

```go
type Commands struct {
}
```

Registro de comandos, seguro em concorrência.

- `func (c *Commands) List() []*Command`  
  Comandos por nome.
- `func (c *Commands) Refresh(p *Player)`  
  Reenvia a lista após mudarem as permissões do jogador (qualquer goroutine).
- `func (c *Commands) Register(cmd Command)`  
  Adiciona ou substitui um comando.
- `func (c *Commands) Add(cmd Command, names ...string) (added []string, remove func())`  
  Registra só nos nomes livres, sem substituir nada.

#### CommandEvent

```go
type CommandEvent struct {
	Cancel
	Player  *Player
	Name    string
	Command string
	Line    string
}
```

Comando prestes a rodar; `Line` fica vazia nos comandos `Secret`.

#### DamageEvent

```go
type DamageEvent struct {
	Cancel
	Entity *Entity
	Source *Entity
	Amount float32
}
```

Dano prestes a ser aplicado; cancele ou mude `Amount`. `Source` pode ser nil.

#### EatEvent

```go
type EatEvent struct {
	Cancel
	Player *Player
	Item   protocol.ItemStack
	Hand   protocol.Hand
	Food   items.FoodStats
	Cake   *protocol.BlockPos
}
```

Refeição prestes a terminar; cancele para manter o item ou mude `Food`. No bolo, `Item` vem vazio e `Cake` diz onde ele está.

#### EffectActionEvent

```go
type EffectActionEvent struct {
	Cancel
	Player *Player
	Name   string
	Level  int // 1 = I
	Amount float32
}
```

Um efeito ativo prestes a agir; cancele para pular essa vez. O sentido de `Amount` depende do efeito (dano, cura, comida, vida extra, nível, quantidade de criaturas).

#### EffectEvent

```go
type EffectEvent struct {
	Cancel
	Player    *Player
	Name      string
	Amplifier int8
	Ticks     int32
	Particles bool
}
```

Efeito prestes a ser dado; cancele para recusar.

#### ComparatorEvent

```go
type ComparatorEvent struct {
	Cancel
	World  *World
	Pos    protocol.BlockPos
	Signal int
	Found  bool
}
```

Um comparador lendo o bloco em `Pos`; responda com `Found` e `Signal` (0 a 15).

#### NoteEvent

```go
type NoteEvent struct {
	Cancel
	World      *World
	Pos        protocol.BlockPos
	Instrument string
	Note       int
}
```

Um bloco musical prestes a tocar; `Note` vai de 0 a 24.

#### DispenseEvent

```go
type DispenseEvent struct {
	Cancel
	World  *World
	Pos    protocol.BlockPos
	Block  string
	Facing protocol.Face
}
```

Um ejetor, liberador ou fabricador (`Block`) prestes a agir para o lado `Facing`.

#### TNTEvent

```go
type TNTEvent struct {
	Cancel
	World *World
	Pos   protocol.BlockPos
	Fuse  int
}
```

TNT prestes a acender; `Fuse` em ticks.

#### PistonEvent

```go
type PistonEvent struct {
	Cancel
	World          *World
	Pos            protocol.BlockPos
	Facing         protocol.Face
	Extend, Sticky bool
	Blocks, Broken []protocol.BlockPos
}
```

Um pistão prestes a se mover; `Blocks` são os que vão junto, do mais perto ao mais longe.

#### RedstoneEvent

```go
type RedstoneEvent struct {
	Cancel
	World    *World
	Pos      protocol.BlockPos
	Old, New uint16
}
```

Um sinal prestes a mudar um bloco (lâmpada, porta, fio, placa); cancele para manter `Old`.

#### RedstoneUseEvent

```go
type RedstoneUseEvent struct {
	Cancel
	Player     *Player
	Pos        protocol.BlockPos
	State, New uint16
}
```

Um jogador prestes a mudar com a mão uma alavanca, botão, repetidor, porta etc.; cancele para recusar.

#### DigEvent

```go
type DigEvent struct {
	Cancel
	Player *Player
	Pos    protocol.BlockPos
	State  uint16
	Status protocol.DigStatus
}
```

Início ou fim de escavação; cancele para manter o bloco.

#### Entity

```go
type Entity struct {
	Type  int32
	Kind  protocol.EntityKind
	Data  int32
	Value any
	Tick func(*Entity)
	Physics      *Physics
	Lifetime     int
	Invulnerable bool
	KeepPassengers bool
	VisibleTo func(*Player) bool
	OnAttack   func(*InteractEvent)
	OnInteract func(*InteractEvent)
	OnClick     func(*InteractEvent)
	OnDamage    func(*DamageEvent)
	OnDeath     func(e, source *Entity)
	OnHitBlock  func(*Entity, world.Hit)
	OnHitEntity func(e, target *Entity)
	OnTouch     func(e *Entity, p *Player)
	OnRemove    func(*Entity)
}
```

Qualquer coisa visível num mundo (jogadores embutem uma). Todos os métodos são da goroutine do mundo. `Type` é o tipo (1.17 ou estendido do mcdata), `Data` o dado de spawn, `Value` é livre; `Tick` é o comportamento próprio, após a física; `Physics` nil deixa o movimento com o jogo; `Lifetime` em ticks (0 = sempre); `Invulnerable`; `KeepPassengers` impede descer com shift; `VisibleTo` escolhe quem vê. Callbacks opcionais: `OnAttack`/`OnInteract` (após os hooks, se não cancelados; `OnInteract` pode rodar uma vez por mão), `OnClick` (uma vez por clique, qualquer botão), `OnDamage`, `OnDeath` (source pode ser nil), `OnHitBlock` (precisa de física), `OnHitEntity` (projétil), `OnTouch` (cada tick em sobreposição), `OnRemove`.

- `func NewEntity(typ string, loc protocol.Location) *Entity`  
  Cria uma entidade pelo nome (`"zombie"`, `"arrow"`; veja `mcdata.EntityNames`). Nome desconhecido dá panic: para entrada externa use `World.SpawnType`.
- `func NewHologram(pos protocol.Vec3, text protocol.Text) *Entity`  
  Texto flutuante: text display para 1.19.4+, armor stand invisível com nome para versões antigas (e para o servidor). Mude com `SetText`.
- `func NewMannequin(loc protocol.Location, name string, props []protocol.Property) *Entity`  
  Figura parada que parece um jogador com a skin de `props` (veja `auth.Mojang.Textures`; nil = padrão). Não é jogador: sem eventos nem contagem.
- `func (e *Entity) AddPassenger(r *Entity) bool`  
  Faz `r` montar `e` (mesmo mundo). Jogador montado não anda e desce com shift, salvo `KeepPassengers`.
- `func (e *Entity) Age() int`  
  Ticks desde o spawn.
- `func (e *Entity) Alive() bool`  
  False depois de morrer ou ser removida.
- `func (e *Entity) Box() world.AABB`  
  Hitbox na posição atual.
- `func (e *Entity) Damage(amount float32, source *Entity) bool`  
  Fere: `OnDamage` pode recusar; a vida zerada roda `OnDeath` e remove não jogadores. Jogadores só perdem vida (respawn é do jogo). Informa se houve dano.
- `func (r *Entity) Dismount()`  
  Sai do veículo.
- `func (e *Entity) EntityID() int32`  
  ID de entidade do protocolo.
- `func (e *Entity) Equipment(slot int) protocol.ItemStack`  
  Equipamento de um slot (`protocol.EquipMainHand`...).
- `func (e *Entity) Eye() protocol.Vec3`  
  De onde a entidade olha.
- `func (e *Entity) Follow(target *Entity, speed, distance float64)`  
  Persegue um alvo, parando a `distance`, até `StopMoving` ou o alvo sumir/morrer.
- `func (e *Entity) Health() float32`  
  Vida em meios corações; 0 para objetos.
- `func (e *Entity) Hide(p *Player)`  
  Tira da tela de um jogador até `Show`.
- `func (e *Entity) Kill()`  
  Mata um não jogador agora, mesmo invulnerável.
- `func (e *Entity) Knockback(from protocol.Vec3, strength float64)`  
  Empurra para longe de um ponto.
- `func (e *Entity) Living() bool`  
  Mobs, armor stands e jogadores: o que tem vida e equipamento.
- `func (e *Entity) Location() protocol.Location`  
  Posição e rotação.
- `func (e *Entity) LookAt(at protocol.Vec3)`  
  Vira um não jogador para um ponto.
- `func (e *Entity) MaxHealth() float32`  
  Vida máxima.
- `func (e *Entity) Meta() protocol.Metadata`  
  Cópia do metadata.
- `func (e *Entity) MoveTo(point protocol.Vec3, speed float64)`  
  Anda em linha reta até um ponto, pulando obstáculos de um bloco. Sem pathfinding. Sem física, recebe `MobPhysics`.
- `func (e *Entity) Moving() bool`  
  Há `MoveTo` incompleto ou `Follow` ativo.
- `func (e *Entity) OnGround() bool`  
  Último valor reportado.
- `func (e *Entity) Passengers() []*Entity`  
  Quem está montado.
- `func (e *Entity) Player() *Player`  
  O jogador por trás da entidade, ou nil.
- `func (e *Entity) Remove()`  
  Remove um não jogador.
- `func (e *Entity) SetCustomName(name protocol.Text, always bool)`  
  Nomeia; `always` mostra mesmo sem mirar. Text zero remove. Ignorado em jogadores.
- `func (e *Entity) SetEquipment(slot int, it protocol.ItemStack)`  
  Equipamento de um não jogador (jogadores espelham o inventário).
- `func (e *Entity) SetGlowing(on bool)`  
  Contorno visível através de paredes.
- `func (e *Entity) SetHealth(h float32)`  
  Muda a vida sem eventos; em 0, não jogador morre.
- `func (e *Entity) SetInvisible(on bool)`  
  Esconde o modelo (não o equipamento).
- `func (e *Entity) SetMaxHealth(h float32)`  
  Muda o máximo de um não jogador e cura; dá vida também a objetos.
- `func (e *Entity) SetNoGravity(on bool)`  
  Desliga a gravidade no cliente e na física.
- `func (e *Entity) SetOnFire(on bool)`  
  Mostra chamas, sem dano.
- `func (e *Entity) SetPose(pose int32)`  
  Muda a pose (`protocol.PoseSleeping`...).
- `func (e *Entity) SetPosition(l protocol.Location)`  
  Move um não jogador (para jogador, `Player.Teleport`).
- `func (e *Entity) SetRotation(yaw, pitch float32)`  
  Gira um não jogador, em graus.
- `func (e *Entity) SetSilent(on bool)`  
  Silencia os sons que o cliente faz para ela.
- `func (e *Entity) SetText(text protocol.Text)`  
  Muda o texto de um holograma, ou o nome de outra entidade.
- `func (e *Entity) SetVelocity(v protocol.Vec3)`  
  Envia velocidade (blocos/tick).
- `func (e *Entity) Shooter() *Entity`  
  Quem lançou o projétil, ou nil.
- `func (e *Entity) Show(p *Player)`  
  Desfaz `Hide`; `VisibleTo` e `Hooks.CanSee` continuam valendo.
- `func (e *Entity) Size() (w, h float64)`  
  Largura e altura da hitbox.
- `func (e *Entity) StopMoving()`  
  Encerra `MoveTo` e `Follow`.
- `func (e *Entity) Teleport(loc protocol.Location)`  
  Move dentro do mundo; passageiro desmonta antes. Para jogadores, `Entity.Player().Teleport`.
- `func (e *Entity) TypeName() string`  
  Nome do tipo.
- `func (e *Entity) UUID() protocol.UUID`  
  UUID, imutável.
- `func (e *Entity) UpdateMeta(f func(*protocol.Metadata))`  
  Altera o metadata; quem vê é avisado no fim do tick.
- `func (e *Entity) Vehicle() *Entity`  
  O que ela monta, ou nil.
- `func (e *Entity) Velocity() protocol.Vec3`  
  Última velocidade definida, ou a atual se tem física.
- `func (e *Entity) World() *World`  
  Mundo atual, nil depois de removida.

#### Event

```go
type Event struct {
	Time    time.Time
	Kind    string
	Channel string
	Player  string
	UUID    protocol.UUID
	World   string
	Message string
}
```

Algo que observadores (log, ponte Discord, console) acompanham. `Channel`: "global", "room", "team", "spectator" ou ""; `Player` "" para eventos de sistema.

#### ExhaustEvent

```go
type ExhaustEvent struct {
	Cancel
	Player *Player
	Amount float32
	Reason ExhaustReason
}
```

Exaustão prestes a ser somada; cancele ou mude `Amount`.

#### ExhaustReason

```go
type ExhaustReason uint8
```

O que cansou o jogador.

```go
const (
	ExhaustSprint ExhaustReason = iota
	ExhaustSwim
	ExhaustJump
	ExhaustMine
	ExhaustAttack
	ExhaustHurt
	ExhaustRegen
	ExhaustEffect
	ExhaustOther
)
```

Motivos: correr, nadar, pular, quebrar bloco, atacar, levar dano, regenerar, o efeito `hunger` e `AddExhaustion`.

#### FoodCause

```go
type FoodCause uint8
```

Por que a barra está mudando.

```go
const (
	FoodExhausted FoodCause = iota
	FoodEaten
	FoodSaturationEffect
)
```

Exaustão, refeição ou o efeito `saturation`.

#### FoodChangeEvent

```go
type FoodChangeEvent struct {
	Cancel
	Player     *Player
	Food       int32
	Saturation float32
	Cause      FoodCause
}
```

Mudança de comida ou saturação pelas regras (não por `SetFood` nem `SetSaturation`). `Food` e `Saturation` são os novos valores; mude-os ou cancele para manter os atuais.

#### Hook

```go
type Hook[F any] struct{ /* ... */ }

func (h *Hook[F]) Add(fn F, at ...Priority) (remove func())
func (h *Hook[F]) Always(fn F)
func (h *Hook[F]) AlwaysFirst(fn F)
func (h *Hook[F]) Default(fn F)
func (h *Hook[F]) All() []F
func (h *Hook[F]) Run(call func(F) bool) bool
```

As funções de um ponto de extensão. Cada uma devolve `true` para seguir e `false` para parar: as seguintes não rodam e o que o gancho trata é recusado (evento cancelado, clique tratado). A ordem é:

1. as de `Always`, que o jogo não pula (salvar dados, anticheat, login);
2. as de `Add`, plugins incluídos, de `Max` a `Lowest` (o padrão) e, no mesmo nível, a última registrada primeiro;
3. as de `Default`, o comportamento do motor (dano do combate, baús, drops).

`Add` vale a qualquer momento e devolve a função que o desfaz.

#### Hooks

```go
type Hooks struct {
	PreJoin Hook[func(*JoinEvent) bool]
	Join    Hook[func(*Player) bool]
	Quit    Hook[func(*Player) bool]
	Inbound Hook[func(*Player, protocol.Packet) bool]
	EnterWorld Hook[func(*Player, *World) bool]
	LeaveWorld Hook[func(*Player, *World) bool]
	Packet     Hook[func(*Player, protocol.Packet) bool]
	Activity Hook[func(*Player) bool]
	Listed     Hook[func(viewer, other *Player) bool]
	Move       Hook[func(*MoveEvent) bool]
	Redstone         Hook[func(*RedstoneEvent) bool]
	Piston           Hook[func(*PistonEvent) bool]
	NoteBlock        Hook[func(*NoteEvent) bool]
	RedstoneUse      Hook[func(*RedstoneUseEvent) bool]
	ComparatorSignal Hook[func(*ComparatorEvent) bool]
	Dispense         Hook[func(*DispenseEvent) bool]
	TNT              Hook[func(*TNTEvent) bool]
	BlockDrop        Hook[func(*World, protocol.BlockPos, uint16) bool]
	Teleport   Hook[func(*Player, protocol.Location) bool]
	Velocity   Hook[func(*Player, protocol.Vec3) bool]
	Attack     Hook[func(*InteractEvent) bool]
	Interact   Hook[func(*InteractEvent) bool]
	Swing      Hook[func(*Player, protocol.Hand) bool]
	Stab       Hook[func(*Player) bool]
	Dig        Hook[func(*DigEvent) bool]
	Broken     Hook[func(p *Player, pos protocol.BlockPos, state uint16) bool]
	Place      Hook[func(*PlaceEvent) bool]
	Use        Hook[func(*UseEvent) bool]
	ReleaseUse Hook[func(*Player) bool]
	HeldSlot   Hook[func(*Player, int) bool]
	Action     Hook[func(*Player, protocol.ActionKind) bool]
	Item       Hook[func(*ItemEvent) bool]
	Chat       Hook[func(*ChatEvent) bool]
	Command    Hook[func(*CommandEvent) bool]
	Click Hook[func(*Player, *protocol.ClickWindow) bool]
	Closed        Hook[func(*Player, byte) bool]
	ClientCommand Hook[func(*Player, int32) bool]
	SkinChanged   Hook[func(*Player) bool]
	Tick          Hook[func(*World) bool]
	WorldRemoved Hook[func(*World) bool]
	CanSee Hook[func(viewer *Player, target *Entity) bool]
	WorldPanic Hook[func(*World, any) bool]
	Eat        Hook[func(*EatEvent) bool]
	FoodChange Hook[func(*FoodChangeEvent) bool]
	Exhaust    Hook[func(*ExhaustEvent) bool]
	Regen      Hook[func(*RegenEvent) bool]
	Starve     Hook[func(*StarveEvent) bool]
	BlockContact Hook[func(*BlockContactEvent) bool]
}
```

Pontos de extensão. Cada um é um [Hook](#hook): registre com `Add`, e a função devolve `true` para seguir ou `false` para parar. `Join`/`PreJoin` rodam no coordenador (`Join` antes do primeiro mundo); `Inbound` na thread do grupo do jogador, antes da fila do mundo (false descarta; use só métodos seguros); os demais na goroutine do mundo. `Packet` false descarta; `Activity` indica que o jogador fez algo; `Listed` esconde das sugestões; `Click` false = tratado, senão o inventário é restaurado; `CanSee` false esconde a entidade; `WorldPanic` roda após panic. `Eat`, `FoodChange`, `Exhaust`, `Regen` e `Starve` são da [fome](#fome): devolver false cancela. `BlockContact` roda antes de um bloco machucar, queimar ou dar efeito (publicado por [combat](../combat/README.md#blocos)).

#### InteractEvent

```go
type InteractEvent struct {
	Cancel
	Player *Player
	Target *Entity
	Hand   protocol.Hand
	Sweep bool
}
```

Ataque ou clique direito numa entidade. `Sweep` marca o golpe extra da varredura de espada; cancelar poupa só aquela entidade.

#### Inventory

```go
type Inventory struct {
}
```

Inventário do jogador, autoritativo no servidor. Menus de baú são da camada de UI (`Hooks.Click`/`Closed`).

- `func (i *Inventory) Add(it protocol.ItemStack) protocol.ItemStack`  
  Guarda na hotbar e depois no inventário, juntando pilhas iguais; devolve o que não coube.
- `func (i *Inventory) Clear()`  
  Esvazia tudo.
- `func (i *Inventory) Count(match func(protocol.ItemStack) bool) (n int)`  
  Soma os itens que casam, cursor incluído.
- `func (i *Inventory) Cursor() protocol.ItemStack`  
  Pilha presa ao mouse numa janela aberta.
- `func (i *Inventory) Get(slot int) protocol.ItemStack`  
  Um slot.
- `func (i *Inventory) Hand(h protocol.Hand) (protocol.ItemStack, int)`  
  Item de uma mão e seu slot.
- `func (i *Inventory) Held() int`  
  Índice selecionado na hotbar (0-8).
- `func (i *Inventory) HeldItem() protocol.ItemStack`  
  Item da mão principal.
- `func (i *Inventory) Set(slot int, it protocol.ItemStack)`  
  Muda um slot e avisa o cliente.
- `func (i *Inventory) SetCursor(it protocol.ItemStack)`  
  Muda o cursor e avisa o cliente.
- `func (i *Inventory) SetHeld(n int)`  
  Seleciona um slot da hotbar.
- `func (i *Inventory) Take(n int, match func(protocol.ItemStack) bool) bool`  
  Remove `n` itens que casam, ou nenhum (false) se faltarem.

#### ItemEvent

```go
type ItemEvent struct {
	Cancel
	Player *Player
	Status protocol.DigStatus
}
```

Largar ou trocar de mão. Largar começa cancelado.

#### JoinEvent

```go
type JoinEvent struct {
	Player     *Player
	World      *World
	Location   protocol.Location
	GameMode   protocol.GameMode
	Restricted bool
	Allowed    []string
}
```

Os hooks escolhem onde e como o jogador entra. `Location` zero = spawn do mundo; `Restricted` = sala de login; `Allowed` = comandos permitidos nela.

#### MoveEvent

```go
type MoveEvent struct {
	Cancel
	Player   *Player
	From, To protocol.Location
	OnGround bool
}
```

Movimento do cliente; cancelar puxa o jogador de volta.

#### Options

```go
type Options struct {
	HideSample   bool
	Redstone     bool // liga o redstone em todos os mundos
	MaxPlayers   func() int
	ViewDistance int
	IsOp         func(name string) bool
	Refuse  func(name string) string
	Threads func() mcnet.ThreadStats
	Log     *slog.Logger
	ReservedNames []string
	IdleKick time.Duration
	PackTimeout time.Duration
	Claim func(name string) (release func(), ok bool)
	EntityIDs *atomic.Int32
	Route func(*Player) (*Server, Passport)
	Hunger bool
}
```

Configuração do `Server`. `HideSample` (sem nicks no ping), `MaxPlayers` (0/nil = ilimitado), `ViewDistance` (padrão 8), `IsOp`, `Refuse` (motivo para recusar, "" = pode; não bloqueie), `Threads`, `Log`, `ReservedNames`, `IdleKick` (0 = nunca), `PackTimeout` (0 = 2 min), `Claim` (reserva o nick fora deste servidor), `EntityIDs` (compartilhado entre servidores), `Route` (outro servidor assume o jogador com um `Passport`), `Hunger` (liga a [fome](#fome)), `Advancements` (liga as [conquistas](#conquistas)).

#### Passport

```go
type Passport struct {
	Home   string
	Verify bool
	Walked bool
}
```

O que o jogador leva de servidor a servidor: quem o enviou (`Home`), se ainda precisa passar numa checagem (`Verify`) e se já andou (`Walked`).

#### Physics

```go
type Physics struct {
	Gravity    float64
	Drag       float64
	GroundDrag float64
	Jump       float64
	Projectile bool
}
```

Faz o servidor mover um não jogador (blocos por tick): gravidade, arrasto no ar e no chão, impulso de pulo e `Projectile` (para no primeiro bloco ou ser vivo).

- `func FlyingPhysics() *Physics`  
  Flutua e navega em três dimensões.
- `func ItemPhysics() *Physics`  
  Cai e desliza.
- `func MobPhysics() *Physics`  
  Anda e pula um bloco.
- `func ProjectilePhysics(gravity, drag float64) *Physics`  
  Voa em arco e acerta coisas.

#### PlaceEvent

```go
type PlaceEvent struct {
	Cancel
	Player       *Player
	Pos, Against protocol.BlockPos
	State        uint16
	Hand         protocol.Hand
	Item         protocol.ItemStack
}
```

Bloco prestes a ser colocado; `State` pode ser mudado.

#### PluginInfo

```go
type PluginInfo struct {
	Name, Version, Description string
	Authors                    []string
}
```

O que `/plugins` e `/version` mostram. `Server.SetPlugins` troca a lista e `Server.Plugins` a lê; o pacote [plugin](../plugin/) cuida disso.

#### Player

```go
type Player struct {
	*Entity
}
```

Jogador online. Métodos marcados "qualquer goroutine" são seguros; os demais (e os da `Entity` embutida) são da goroutine do mundo atual. De fora, use `Do`.

- `func (p *Player) Absorption() float32`  
  Vida extra das maçãs douradas, em meios corações.
- `func (p *Player) ActionBar(t protocol.Text)`  
  Texto acima da hotbar (qualquer goroutine).
- `func (p *Player) AddEffect(name string, amplifier int8, ticks int32, particles bool) bool`  
  Efeito de poção por nome, por `ticks`; false se um hook recusou. Ver [Efeitos](#efeitos).
- `func (p *Player) AddExhaustion(amount float32)`  
  Cansa o jogador, se a [fome](#fome) vale para ele agora.
- `func (p *Player) AddExperience(n int)`  
  Dá (ou tira, com `n` < 0) pontos e mostra a barra. Não use se o jogo envia o próprio `SetExperience`.
- `func (p *Player) Address() (host string, port uint16)`  
  Host e porta que o cliente digitou ("" e 0 para virtuais). Qualquer goroutine.
- `func (p *Player) After(ticks int, fn func()) (cancel func())`  
  Roda `fn` após `ticks` se o jogador continuou neste mundo.
- `func (p *Player) Async(work func(ctx context.Context) (then func())) bool`  
  Roda `work` no pool e depois a função devolvida no mundo do jogador (qualquer goroutine).
- `func (p *Player) CanFly() bool`  
  Voo permitido.
- `func (p *Player) CanTransfer() bool`  
  Cliente 1.20.5+ (pode ser mandado a outro endereço). Qualquer goroutine.
- `func (p *Player) ClearEffects()`  
  Remove todos os efeitos.
- `func (p *Player) ClearFakeBlock(at protocol.BlockPos)`  
  Volta a mostrar o bloco real.
- `func (p *Player) Closed()`  
  Implementa `mcnet.Receiver`; o mundo percebe no tick.
- `func (p *Player) Cooldown(key string, ticks int) bool`  
  Arma o cooldown `key` e devolve true, salvo se ainda está rodando.
- `func (p *Player) CooldownLeft(key string) int`  
  Ticks restantes.
- `func (p *Player) Do(fn func())`  
  Roda `fn` na goroutine do mundo dono do jogador, seguindo trocas de mundo. Antes do primeiro mundo fica retido; se saiu, é descartado. Qualquer goroutine.
- `func (p *Player) Effect(name string) (int8, bool)`  
  Amplificador de um efeito ativo.
- `func (p *Player) Exhaustion() float32`  
  Exaustão acumulada; a cada 4 custa um ponto.
- `func (p *Player) Experience() (total, level int)`  
  Total de pontos e nível.
- `func (p *Player) Eye() protocol.Vec3`  
  Posição dos olhos.
- `func (p *Player) Filter(pk protocol.Packet) bool`  
  Implementa `mcnet.Receiver`.
- `func (p *Player) Flying() bool`  
  Está voando.
- `func (p *Player) Food() int32`  
  Barra de fome, de 0 a 20.
- `func (p *Player) GameMode() protocol.GameMode`  
  Modo de jogo (qualquer goroutine).
- `func (p *Player) HasMoved() bool`  
  O cliente já mandou movimento após o primeiro teleporte.
- `func (p *Player) Health() float32`  
  Vida (0-20).
- `func (p *Player) HungerEnabled() bool`  
  Se a [fome](#fome) vale no mundo do jogador.
- `func (p *Player) ID() protocol.UUID`  
  UUID da conta (qualquer goroutine). O de entidade é `EntityID`.
- `func (p *Player) IP() string`  
  IP, "" para virtuais (qualquer goroutine).
- `func (p *Player) IdleExempt() bool`  
  Resultado de `SetIdleExempt`. Qualquer goroutine.
- `func (p *Player) Input(pk protocol.Packet) bool`  
  Injeta um pacote serverbound como se o cliente enviasse, com as mesmas validações e hooks no próximo tick. Qualquer goroutine; false se a fila está cheia.
- `func (p *Player) Inventory() *Inventory`  
  O inventário.
- `func (p *Player) ItemCooldown(item string, ticks int)`  
  Deixa um item acinzentado no cliente por `ticks`.
- `func (p *Player) Kick(reason protocol.Text)`  
  Desconecta com motivo (qualquer goroutine).
- `func (p *Player) Message(t protocol.Text)`  
  Mensagem de sistema (qualquer goroutine).
- `func (p *Player) MoveTo(to *Server) error`  
  Leva o jogador ao servidor `to` logo após o handler atual. Goroutine do mundo do jogador; o erro pode ser mostrado a ele.
- `func (p *Player) Moved() bool`  
  Veio de outro servidor deste processo (qualquer goroutine).
- `func (p *Player) Name() string`  
  Nick (qualquer goroutine).
- `func (p *Player) Notice(key string, ticks int, t protocol.Text)`  
  Envia a mensagem, salvo se outra com a mesma chave saiu há menos de `ticks`.
- `func (p *Player) Online() bool`  
  Conta verificada pela Mojang (qualquer goroutine).
- `func (p *Player) Op() bool`  
  Operador (qualquer goroutine).
- `func (p *Player) Packet(pk protocol.Packet) bool`  
  Implementa `mcnet.Receiver`; false com a fila cheia.
- `func (p *Player) Passport() *Passport`  
  O passaporte; só altere na goroutine dona.
- `func (p *Player) Penalize(points int)`  
  Conta abuso; o bastante isola a conexão numa thread de baixa prioridade (qualquer goroutine).
- `func (p *Player) Ping() int`  
  Ping em ms (qualquer goroutine).
- `func (p *Player) PlaySound(name string, pos protocol.Vec3, volume, pitch float32)`  
  Som que só este jogador ouve (qualquer goroutine).
- `func (p *Player) Properties() []protocol.Property`  
  Propriedades assinadas do perfil (skin) (qualquer goroutine).
- `func (p *Player) Protocol() int32`  
  Versão de protocolo, 0 para virtuais (qualquer goroutine).
- `func (p *Player) Reconnect(kick protocol.Text) bool`  
  Faz o cliente reconectar ao mesmo endereço, mostrando `kick` se não sair. False (sem efeito) para clientes antes de 1.20.5 e virtuais. Qualquer goroutine.
- `func (p *Player) Redirect(port uint16, kick protocol.Text) bool`  
  `Reconnect` para outra porta do mesmo host.
- `func (p *Player) RedirectTo(host string, port uint16, kick protocol.Text) bool`  
  `Redirect` também para outro host ("" = o usado pelo cliente).
- `func (p *Player) RemoveEffect(name string)`  
  Encerra um efeito.
- `func (p *Player) RemovePack(id protocol.UUID)`  
  Deixa de exigir o pacote e manda o cliente removê-lo (1.20.3+). Qualquer goroutine.
- `func (p *Player) RequirePack(pack protocol.ResourcePack, why protocol.Text)`  
  Envia um resource pack e expulsa, com `why`, quem recusar, falhar ou não responder em `Options.PackTimeout`. Vale em todas as versões; nova chamada substitui o anterior. Qualquer goroutine.
- `func (p *Player) ResetCooldown(key string)`  
  Encerra um cooldown agora.
- `func (p *Player) Restricted() bool`  
  Está no estado de sala de login.
- `func (p *Player) Resumed() bool`  
  Entregue por outro servidor já logado (qualquer goroutine).
- `func (p *Player) Saturation() float32`  
  Reserva escondida, gasta antes da comida; no máximo `Food`.
- `func (p *Player) Sees(e *Entity) bool`  
  Informa se a entidade está criada neste cliente.
- `func (p *Player) Send(pk protocol.Packet)`  
  Enfileira um pacote; nunca bloqueia (qualquer goroutine).
- `func (p *Player) SentSettings() bool`  
  O cliente já enviou as configurações.
- `func (p *Player) Server() *Server`  
  Servidor do jogador (qualquer goroutine).
- `func (p *Player) SetFakeBlock(at protocol.BlockPos, state uint16)`  
  Mostra só a este jogador um bloco que o mundo não tem, até `ClearFakeBlock` ou sair do mundo. O movimento é conferido contra o mundo real.
- `func (p *Player) SetFlight(allow, flying bool)`  
  Permite (e opcionalmente inicia) voo fora de criativo/espectador.
- `func (p *Player) SetFood(f int32)`  
  Barra de fome (correr exige mais de 6).
- `func (p *Player) SetGameMode(m protocol.GameMode)`  
  Muda o modo e as habilidades.
- `func (p *Player) SetHealth(h float32)`  
  Atualiza a vida; em 0 o cliente mostra a tela de morte.
- `func (p *Player) SetIdleExempt(exempt bool)`  
  Dá ou tira a proteção contra `IdleKick` enquanto conectado. Qualquer goroutine.
- `func (p *Player) SetInfo(key, value string)`  
  Rótulo mostrado em snapshots (qualquer goroutine).
- `func (p *Player) SetIsolated(v bool)`  
  Implementa `mcnet.Receiver`.
- `func (p *Player) SetRestricted(on bool, allowed ...string)`  
  Congela e esconde o jogador; só os comandos permitidos funcionam.
- `func (p *Player) SetSaturation(s float32)`  
  Muda a saturação, sem eventos.
- `func (p *Player) SetSkin(props []protocol.Property)`  
  Troca as texturas assinadas e atualiza todos, mantendo posição e inventário. Os hooks `SkinChanged` atualizam o Tab.
- `func (p *Player) SetValue(key, value any)`  
  Guarda dado por jogador para outros pacotes (qualquer goroutine).
- `func (p *Player) Sneaking() bool`  
  Agachado.
- `func (p *Player) Sprinting() bool`  
  Correndo.
- `func (p *Player) StopUsing()`  
  Interrompe comer, mirar ou bloquear.
- `func (p *Player) SyncInventory()`  
  Reenvia o inventário.
- `func (p *Player) TriggerEffect(name string, amount float32) (float32, bool)`  
  Passa a ação de um efeito ativo pelos hooks; false sem o efeito ou se recusada.
- `func (p *Player) Teleport(w *World, loc protocol.Location)`  
  Move o jogador, até para outro mundo (`w` nil = atual). A troca ocorre logo após o handler.
- `func (p *Player) Title(title, sub protocol.Text, fadeIn, stay, fadeOut int32)`  
  Título e subtítulo com tempos em ticks (qualquer goroutine).
- `func (p *Player) Transfer(w *World, loc protocol.Location)`  
  `Teleport` chamável de qualquer goroutine.
- `func (p *Player) Using() bool`  
  Comendo, mirando ou bloqueando.
- `func (p *Player) UsingItem() (bool, int)`  
  Clique direito segurado e há quanto tempo.
- `func (p *Player) Value(key any) any`  
  Lê o que `SetValue` guardou (qualquer goroutine).
- `func (p *Player) Virtual() bool`  
  Jogador controlado pelo servidor (qualquer goroutine).
- `func (p *Player) World() *World`  
  Mundo dono do jogador, nil antes do primeiro e depois de sair (qualquer goroutine).

#### PlayerInfo

```go
type PlayerInfo struct {
	Name     string
	UUID     protocol.UUID
	IP       string
	World    string
	Ping     int
	GameMode protocol.GameMode
	Protocol int32
	Virtual  bool
	Isolated bool
	Info     map[string]string
}
```

Jogador online para painéis; `Info` vem de `Player.SetInfo`.

#### Priority

```go
type Priority int

const (
	Lowest Priority = iota // o padrão
	VeryLow
	Low
	BelowNormal
	Normal
	AboveNormal
	High
	VeryHigh
	Highest
	Max
)
```

Os 10 níveis de um [Hook](#hook): o mais alto roda primeiro.

#### RegenEvent

```go
type RegenEvent struct {
	Cancel
	Player *Player
	Amount float32
}
```

Regeneração natural prestes a curar; cancele ou mude `Amount`.

#### Rules

```go
type Rules struct {
	Void float64
	OnVoid func(*Player)
	Protected bool
	Regen int
	NoNaturalRegen bool
	Starvation Starvation
	FullBright bool
	DayCycle bool
	WeatherCycle bool
}
```

Limites de um mundo (zero mantém o padrão): `Void` (altura de queda no vazio, 0 = -64), `OnVoid` (decide o que acontece; senão volta ao spawn), `Protected` (sem quebrar/colocar, até em criativo), `Regen` (meio coração a cada N ticks), `NoNaturalRegen` e `Starvation` (ver [Fome](#fome)), `FullBright` (chunks com luz total), `DayCycle` (o sol anda), `WeatherCycle` (o tempo muda sozinho).

#### Server

```go
type Server struct {
	Hooks    Hooks
	Commands *Commands
}
```

Um jogo em execução.

- `func New(opt Options) *Server`  
  Cria um servidor parado.
- `func (s *Server) AddVirtualPlayer(name string, props []protocol.Property, w *World, at protocol.Location, mode protocol.GameMode) (*Player, error)`  
  Cria um jogador controlado pelo servidor: igual a um de rede (entidade, eventos, combate) mas não recebe pacotes; controle com `Player.Input`, remova com `Kick`. Qualquer goroutine.
- `func (s *Server) After(ticks int, fn func()) (cancel func())`  
  Roda `fn` no coordenador após `ticks`. Chame do coordenador ou antes de `Start`.
- `func (s *Server) Async(work func(ctx context.Context)) bool`  
  Trabalho lento (banco, Mojang, bcrypt) no pool limitado; false se saturado. Entregue o resultado com `Player.Do`, `World.Post` ou `Server.Post`.
- `func (s *Server) Broadcast(msg protocol.Text)`  
  Mensagem a todos online.
- `func (s *Server) Context() context.Context`  
  Cancelado quando o servidor para.
- `func (s *Server) DefaultWorld() *World`  
  Onde jogadores entram, salvo hook `PreJoin`.
- `func (s *Server) Every(ticks int, fn func()) (cancel func())`  
  Como `After`, repetindo.
- `func (s *Server) Execute(line string, reply func(protocol.Text))`  
  Executa uma linha de comando como console, no coordenador; `reply` roda lá.
- `func (s *Server) Join(sess *mcnet.Session, prof mcnet.Profile, release func()) (mcnet.Receiver, error)`  
  Implementa `mcnet.Backend`.
- `func (s *Server) LoadWorld(name, path string) (*World, error)`  
  Cria um mundo de um arquivo de região ou pasta Anvil, registrando em log o que não coube. Lê disco: chame no setup ou fora das goroutines de mundo.
- `func (s *Server) Log() *slog.Logger`  
  O logger.
- `func (s *Server) NewEntityID() int32`  
  Aloca um ID de entidade para pacotes crus. Qualquer goroutine.
- `func (s *Server) NewWorld(name string, blocks *world.World) (*World, error)`  
  Registra um mundo sobre `blocks` (que passa a ser do servidor). O primeiro é o padrão; nomes únicos. Qualquer goroutine.
- `func (s *Server) Player(name string) *Player`  
  Jogador online por nome, sem diferenciar maiúsculas.
- `func (s *Server) Players() []*Player`  
  Jogadores online, virtuais incluídos. Slice imutável, seguro em qualquer lugar.
- `func (s *Server) Post(fn func()) bool`  
  Roda `fn` no coordenador.
- `func (s *Server) Publish(e Event)`  
  Entrega um evento aos inscritos (não bloqueia).
- `func (s *Server) RemoveWorld(w *World)`  
  Manda os jogadores ao mundo padrão e para o mundo. O padrão não pode ser removido.
- `func (s *Server) ReserveName(name string) (func(), bool)`  
  Implementa `mcnet.Backend`; `ReservedNames` nunca estão disponíveis.
- `func (s *Server) SendAll(p protocol.Packet)`  
  Pacote para todos online.
- `func (s *Server) Snapshot() Snapshot`  
  Foto do estado; qualquer goroutine, sem bloquear o jogo.
- `func (s *Server) Start() error`  
  Inicia o coordenador e os mundos.
- `func (s *Server) Status() mcnet.StatusInfo`  
  Implementa `mcnet.Backend`.
- `func (s *Server) Stop(reason protocol.Text, timeout time.Duration)`  
  Expulsa todos e para as goroutines, esperando no máximo `timeout`.
- `func (s *Server) Subscribe(buffer int) (<-chan Event, func())`  
  Fluxo de eventos; descartados se o buffer encher. `cancel` para a entrega (o canal não é fechado).

#### Snapshot

```go
type Snapshot struct {
	Time       time.Time
	Uptime     time.Duration
	TPS        float64
	Players    []PlayerInfo
	Worlds     []WorldInfo
	Threads    mcnet.ThreadStats
	HeapBytes  uint64
	Goroutines int
}
```

Cópia do estado do servidor; `TPS` é o do mundo mais lento.

#### Starvation

```go
type Starvation uint8
```

Até onde a barra vazia tira vida, como as dificuldades do jogo.

```go
const (
	StarveNormal Starvation = iota
	StarveEasy
	StarveHard
	StarveNever
)
```

Para em meio coração (padrão), em 5 corações, mata, ou nunca tira vida.

#### StarveEvent

```go
type StarveEvent struct {
	Cancel
	Player *Player
	Damage float32
}
```

Dano de fome prestes a ser aplicado; cancele ou mude `Damage`.

#### UseEvent

```go
type UseEvent struct {
	Cancel
	Player *Player
	Hand   protocol.Hand
	Item   protocol.ItemStack
	Block  *protocol.PlayerPlace
	Repeat bool
}
```

Clique direito no ar (`Block` nil) ou num bloco. `Repeat` marca o uso no ar que o cliente manda após um bloco sem efeito.

#### World

```go
type World struct {
	Blocks *world.World
	Value  any
	TrackRange float64
	Manual bool
	LocatorBar bool
	Hunger bool
	Redstone bool
	Rules Rules
}
```

Um mundo com goroutine própria. Exceto `Name`, `Server` e `Post`, os métodos rodam nela. `Blocks` são os blocos, `Value` é livre; `TrackRange` limita a distância de envio de entidades (0 = até onde há chunks); `Manual` desliga a replicação (quem opera o mundo envia tudo); `LocatorBar` mostra os outros na barra localizadora; `Hunger` liga a [fome](#fome) neste mundo; `Redstone` liga o [redstone](#redstone) nele; `UpdateRedstone(pos)` faz os blocos em volta relerem a energia; `Rules` são os limites.

- `func (w *World) After(ticks int, fn func()) (cancel func())`  
  Roda `fn` após `ticks`.
- `func (w *World) PrimeTNT(p protocol.BlockPos) bool`  
  Acende TNT em `p`; `false` se um hook recusou.
- `func (w *World) Vibrate(pos protocol.BlockPos, frequency int)`  
  Faz os sensores sculk ouvirem um evento (frequência 1 a 15).
- `func (w *World) PulseLectern(p protocol.BlockPos)`  
  Pulso de página virada no atril.
- `func (w *World) SetChestViewers(p protocol.BlockPos, n int)`  
  Quantos olham o baú com armadilha.
- `func (w *World) Age() int64`  
  Ticks rodados.
- `func (w *World) Block(p protocol.BlockPos) uint16`  
  Estado do bloco.
- `func (w *World) BreakEffect(pos protocol.BlockPos, state uint16, except *Player)`  
  Partículas e som de bloco quebrado.
- `func (w *World) Broadcast(pk protocol.Packet)`  
  Pacote a todos do mundo.
- `func (w *World) Day() int64`  
  Dias passados, a partir de 0.
- `func (w *World) Entities() []*Entity`  
  Entidades, jogadores incluídos, por ID.
- `func (w *World) EntitiesIn(box world.AABB) []*Entity`  
  Entidades cuja hitbox toca a caixa, sem mortos.
- `func (w *World) EntitiesNear(at protocol.Vec3, radius float64) []*Entity`  
  Entidades no raio, da mais próxima.
- `func (w *World) Entity(id int32) *Entity`  
  Por ID, ou nil.
- `func (w *World) EntityHit(from, dir protocol.Vec3, maxDist float64, skip *Entity) (*Entity, float64)`  
  Primeira entidade cruzada pelo raio antes de `maxDist` ou de um bloco sólido.
- `func (w *World) Every(ticks int, fn func()) (cancel func())`  
  Roda `fn` a cada `ticks`.
- `func (w *World) Launch(typ string, from, velocity protocol.Vec3, shooter *Entity) (*Entity, error)`  
  Lança um projétil com velocidade e física do tipo. Dano e efeitos ficam em `OnHitEntity`/`OnHitBlock`. Some após um minuto.
- `func (w *World) Message(t protocol.Text)`  
  Mensagem de sistema ao mundo.
- `func (w *World) Name() string`  
  Identificador único.
- `func (w *World) Nearest(at protocol.Vec3, radius float64, keep func(*Entity) bool) *Entity`  
  A entidade mais próxima aceita por `keep` (nil = todas).
- `func (w *World) NearestPlayer(at protocol.Vec3, radius float64) *Player`  
  Jogador vivo e visível a mobs mais próximo, ou nil.
- `func (w *World) Players() []*Player`  
  Jogadores, por ID de entidade.
- `func (w *World) Post(fn func()) bool`  
  Roda `fn` na goroutine do mundo; false se o mundo se foi.
- `func (w *World) SaveMCA(path string, done func(error)) bool`  
  Salva blocos e spawn: copia na goroutine do mundo, grava em outra e chama `done`. False (sem chamar) se o mundo se foi. Não grave no mesmo caminho em paralelo.
- `func (w *World) SendChanges(chunk world.ChunkPos, changes []protocol.BlockChange) (sent bool)`  
  Avisa quem tem o chunk sobre blocos trocados sem `SetBlock`, e informa se alguém foi avisado.
- `func (w *World) SendViewers(e *Entity, pk protocol.Packet)`  
  Pacote a quem vê `e`.
- `func (w *World) Time() int64`  
  Hora do dia, de 0 (nascer do sol) a 23999.
- `func (w *World) Server() *Server`  
  Servidor dono.
- `func (w *World) SetWeather(to Weather, ticks ...int)`  
  Muda o tempo. Com `ticks`, dura isso e depois limpa, mesmo sem `WeatherCycle`.
- `func (w *World) Weather() Weather`  
  Tempo atual: `Clear`, `Rain` ou `Thunder`.
- `func (w *World) Strike(at protocol.Vec3)`  
  Raio visual, com trovão, para quem tem o chunk.
- `func (w *World) SetTime(t int64)`  
  Move o sol para um horário do dia e avisa os jogadores.
- `func (w *World) SetBlock(p protocol.BlockPos, state uint16) bool`  
  Troca um bloco; jogadores são avisados no fim do tick.
- `func (w *World) Sound(name string, at protocol.Vec3, volume, pitch float32)`  
  Som numa posição para o mundo todo.
- `func (w *World) Spawn(e *Entity) *Entity`  
  Adiciona uma entidade não jogador; visível no fim do tick.
- `func (w *World) SpawnType(typ string, loc protocol.Location) (*Entity, error)`  
  Cria e adiciona por nome vindo de fora do código; devolve erro em vez de panic.

#### Weather

```go
type Weather uint8

const (
	Clear Weather = iota
	Rain
	Thunder
)
```

Tempo de um mundo; `Thunder` é chuva com tempestade.

#### WorldInfo

```go
type WorldInfo struct {
	Name              string
	Players, Entities int
	TPS               float64
	TickTime          time.Duration
}
```

Estado de um mundo, atualizado duas vezes por segundo; `TickTime` é o trabalho médio por tick.

### Funções

- `func Pass[A any](fn func(A)) func(A) bool` (e `Pass2`, `Pass3`)  
  Adapta uma função sem retorno para um [Hook](#hook): ela nunca para a fila.
- `func Console(ctx context.Context, current func() *Server, in io.Reader, out io.Writer)`  
  Terminal do servidor: cada linha de `in` é um comando, respostas em `out`. Retorna em "parar"/"stop" ou quando `ctx` acaba; fim da entrada só para de ler. `current` pode devolver nil com o servidor desligado.
- `func SameItem(a, b protocol.ItemStack) bool`  
  Informa se duas pilhas podem se juntar.

### Constantes

```go
const (
	Sunrise   = 0
	Noon      = 6000
	Sunset    = 12000
	Midnight  = 18000
	DayLength = 24000
)
```

Horários do dia em ticks.

```go
const (
	EventChat   = "chat"
	EventSystem = "system"
	EventJoin   = "join"
	EventQuit   = "quit"
)
```

Tipos de evento publicados; outros pacotes podem publicar os seus.

```go
const (
	SlotHelmet     = 5
	SlotChestplate = 6
	SlotLeggings   = 7
	SlotBoots      = 8
	SlotMain       = 9
	SlotHotbar     = 36
	SlotOffhand    = 45
	InventorySize  = 46
)
```

Números de slot do inventário (janela 0).

```go
const (
	TickRate = 20
)
```

Ticks por segundo de cada ator.
