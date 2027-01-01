# world

Guarda blocos. Tem seções de chunk, colisão, raycast, preenchimento e leitura e escrita de mundos Anvil (`LoadMCA`, `SaveMCA`).

Não tem goroutines: um `World` pertence a uma só, a do `server.World` que o usa ou a de quem o está montando. `Clone` é barato (as seções são compartilhadas até alguém escrever), o que serve para abrir partidas a partir de um modelo.

Ao carregar um mundo vanilla, blocos desconhecidos viram pedra e o que estiver fora de y 0–255 é descartado. Não salve por cima de um mundo que queira preservar.

## Exemplos

Montar, consultar e salvar um mundo:

```go
import (
	"fmt"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/world"
)

func monta() error {
	w := world.New()
	w.Fill(protocol.BlockPos{X: -8, Y: 63, Z: -8}, protocol.BlockPos{X: 8, Y: 63, Z: 8}, mcdata.State("stone"))
	w.SetBlock(protocol.BlockPos{Y: 64}, mcdata.State("glass"))
	w.Spawn = protocol.At(0.5, 65, 0.5)

	if hit, ok := w.Raycast(protocol.Vec3{X: 0.5, Y: 70, Z: 0.5}, protocol.Vec3{Y: -1}, 32); ok {
		fmt.Println(hit.Pos, hit.Distance) // o vidro
	}
	fmt.Println(w.Collides(world.Box(protocol.Vec3{Y: 63}, 0.6, 1.8))) // true

	return w.Clone().SaveMCA("mundos/arena")
}
```

Carregar um mundo e abrir cópias dele:

```go
import (
	"log"

	"github.com/ogudf/guilan/world"
)

func partidas() ([]*world.World, error) {
	modelo, info, err := world.LoadMCA("mundos/arena")
	if err != nil {
		return nil, err
	}
	if info.Unknown > 0 {
		log.Println("blocos desconhecidos:", info.UnknownNames)
	}
	return []*world.World{modelo.Clone(), modelo.Clone()}, nil
}
```

## Luz, dia e tempo

Este pacote calcula a luz dos blocos (`Light`). O relógio e o tempo são do mundo em execução, o `server.World`, que também manda a luz aos jogadores. O sol e o clima vêm parados e cada mundo ajusta o seu:

```go
import "github.com/ogudf/guilan/server"

// no Setup, ou na goroutine do mundo
func ambiente(w *server.World) {
	w.SetTime(server.Midnight) // Sunrise, Noon, Sunset ou Midnight, em ticks

	w.SetWeather(server.Thunder)     // fica até o ciclo virar
	w.SetWeather(server.Rain, 20*60) // chove 1 minuto e depois limpa
	if w.Weather() != server.Clear {
		w.SetWeather(server.Clear)
	}

	w.Rules.DayCycle = true     // o sol anda
	w.Rules.WeatherCycle = true // o tempo muda sozinho
	w.Rules.FullBright = true     // sem cálculo de luz: tudo claro
}
```

- O dia tem 20 minutos e começa ao meio-dia.
- Com duração, o tempo limpa no fim dela, mesmo sem `WeatherCycle`.
- `w.Strike(posição)` solta um raio só visual: não queima nem fere.
- Lajes e escadas barram a luz pelas faces que preenchem.
- Mundos `Manual` não recebem hora, tempo nem luz: quem os opera envia.

A referência completa está no [README do server](../server/).

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Tipos

#### AABB

```go
type AABB struct{ Min, Max protocol.Vec3 }
```

Caixa alinhada aos eixos.

- `func Box(pos protocol.Vec3, width, height float64) AABB`  
  A hitbox de algo em pé em `pos`.
- `func (a AABB) Intersects(b AABB) bool`  
  Informa sobreposição com volume positivo.
- `func (a AABB) Ray(o, d protocol.Vec3) (float64, bool)`  
  Distância em que o raio de `o`, na direção unitária `d`, entra na caixa.

#### ChunkPos

```go
type ChunkPos struct{ X, Z int32 }
```

Identifica uma coluna 16x16.

- `func Of(p protocol.BlockPos) ChunkPos`  
  O chunk que contém um bloco.

#### Hit

```go
type Hit struct {
	Pos      protocol.BlockPos
	Face     protocol.Face
	Point    protocol.Vec3
	Distance float64
}
```

Resultado de um raycast de blocos.

#### LoadInfo

```go
type LoadInfo struct {
	Chunks       int
	Partial      int
	Unknown      int
	UnknownNames []string
	Clipped      int
}
```

O que `LoadMCA` não conseguiu manter: chunks carregados, pulados por incompletos, blocos desconhecidos (viram pedra) com seus nomes, e blocos não-ar fora de y 0..255 (descartados).

#### World

```go
type World struct {
	Spawn protocol.Location
}
```

Mundo esparso de voxels; chunk ausente é ar. `Spawn` é onde os jogadores aparecem.

- `func New() *World`  
  Mundo vazio (void).
- `func NewFlat(radius, y int32) *World`  
  Mundo provisório: um chão com o raio dado cujo topo está em `y` (o jogador fica em `y+1`).
- `func (w *World) Block(p protocol.BlockPos) uint16`  
  Estado do bloco em `p` (ar fora do mundo).
- `func (w *World) BlockBoxes(p protocol.BlockPos) []AABB`  
  Caixas de colisão do bloco em `p`, em coordenadas do mundo.
- `func (w *World) Clone() *World`  
  Cópia barata (seções compartilhadas até alguém escrever). Seguro em várias goroutines sobre um modelo que não muda mais.
- `func (w *World) Collides(a AABB) bool`  
  Informa se a caixa toca a colisão de algum bloco.
- `func (w *World) Fill(a, b protocol.BlockPos, state uint16)`  
  Preenche a caixa entre `a` e `b`, inclusive.
- `func (w *World) Light(p ChunkPos) *protocol.ChunkLight`  
  Luz de céu e de blocos de um chunk, guardada até um bloco em volta mudá-la. Nil (céu pleno) onde não há blocos no chunk nem ao lado.
- `func (w *World) TakeStaleLight() map[ChunkPos]*protocol.ChunkLight`  
  Num mundo com `Track`, devolve e esquece os chunks cuja luz guardada caiu, com a luz anterior.
- `func (w *World) PutSection(x, y, z int32, s *protocol.ChunkSection)`  
  Troca uma seção inteira (nil = ar), que passa a ser do mundo. Ao contrário de `SetBlock`, não registra mudanças: quem chama avisa os jogadores.
- `func (w *World) Raycast(from, dir protocol.Vec3, maxDist float64) (Hit, bool)`  
  Primeira colisão com bloco ao longo de `dir`, até `maxDist` (máx. 256).
- `func (w *World) SaveMCA(path string) error`  
  Grava o mundo. Caminho terminado em `.mca` gera um único arquivo de região (tudo precisa caber em uma região 512x512); outro caminho é uma pasta (`region/` e `level.dat`). O arquivo anterior só é substituído quando o novo está completo; a pasta `region` anterior fica como `region.old`. O mundo não pode mudar durante a gravação: salve um `Clone` de um mundo vivo.
- `func (w *World) Section(x, y, z int32) *protocol.ChunkSection`  
  A seção 16x16x16 nas coordenadas de seção (y 0..15) como visão imutável, nil se é só ar e nunca foi escrita. Escritas posteriores copiam antes, então outras goroutines podem lê-la.
- `func (w *World) Sections() (out []protocol.BlockPos)`  
  Coordenadas das seções que têm dados.
- `func (w *World) SetBlock(p protocol.BlockPos, state uint16) bool`  
  Troca um bloco e informa se algo mudou.
- `func (w *World) Snapshot(p ChunkPos) *protocol.ChunkData`  
  Visão imutável de uma coluna de chunk, para envio.
- `func (w *World) TakeChanges() []protocol.BlockPos`  
  Devolve e esquece as posições mudadas desde a última chamada.
- `func (w *World) TakeUpdates() []protocol.BlockPos`  
  Posições mudadas desde a última chamada, em ordem, para simular blocos ([redstone](../server/README.md#redstone)); separado de `TakeChanges`. A primeira chamada começa o registro.
- `func (w *World) Track()`  
  Começa a registrar mudanças para `TakeChanges`.

### Funções

- `func LoadMCA(path string) (*World, LoadInfo, error)`  
  Monta um mundo a partir de um arquivo de região, de uma pasta de mundo (com `region/` e opcionalmente `level.dat`) ou de uma pasta de regiões. Entrada inválida falha por inteiro; blocos desconhecidos não (veja `LoadInfo`).

### Constantes

```go
const DataVersion = 4189
```

Versão de dados gravada por `SaveMCA` (Minecraft 1.21.4). Versões mais novas atualizam os chunks sozinhas.

```go
const Height = 256
```

Número de camadas de blocos (y 0..255).
