# edit

Construção dentro do jogo, no estilo do WorldEdit, sem plugin no cliente. Um admin digita `/build on` e recebe uma hotbar com varinha, padrões, formas, copiar e colar, desfazer, esquemas e regras de bloco. Todo o resto é feito por menus, e há prévia antes de aplicar.

Também salva e carrega mundos (`mundos/`, `esquemas/`). Partidas e salas de login nunca são editáveis.

Vem ligado em todo servidor. `Config.Build` muda quem pode usar, onde e a pasta dos arquivos. Um jogo cujo `Hooks.Packet` descarta pacotes precisa deixar passar os que `Passthrough` indicar.

## Exemplo

```go
import (
	"log/slog"

	"github.com/ogudf/guilan/edit"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/world"
)

func setup(s *server.Server, log *slog.Logger) (*edit.Manager, error) {
	lobby := edit.LoadSpawn("dados", log, func() *world.World { return world.NewFlat(32, 63) })
	if _, err := s.NewWorld("lobby", lobby); err != nil {
		return nil, err
	}
	return edit.Attach(edit.Options{
		Server:  s,
		Dir:     "dados",
		IsAdmin: func(p *server.Player) bool { return p.Name() == "dono" },
	}), nil
}
```

Com o pacote raiz (`guilan.Start`) isso já vem ligado; ajuste por `Config.Build`.

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Tipos

#### Manager

```go
type Manager struct {
}
```

Dono das ferramentas de construção de um servidor.

- `func Attach(opt Options) *Manager`  
  Registra os hooks e o `/build`. Chame uma vez, antes de `Server.Start` e depois de criar os mundos que não são construídos aqui (o primeiro é para onde leva o "spawn"). Se o jogo intercepta pacotes (`Hooks.Packet` devolvendo false), deixe passar aqueles em que `Passthrough` for true.
- `func (m *Manager) Building(p *server.Player) bool`  
  Informa se o jogador está no modo de construção. Qualquer goroutine.
- `func (m *Manager) Editable(w *server.World) bool`  
  Informa se a construção e as regras de bloco valem em `w`.
- `func (m *Manager) Passthrough(p *server.Player, pk protocol.Packet) bool`  
  Marca os pacotes que o mundo principal precisa deixar para o servidor: todos os de um construtor e cliques em blocos em mundos com comportamento de clique.

#### Options

```go
type Options struct {
	Server *server.Server
	Log    *slog.Logger
	Dir string
	IsAdmin func(*server.Player) bool
	Editable func(*server.World) bool
	Left func(*server.Player)
}
```

Só `Server` é obrigatório. `Dir` guarda `mundos/` e `esquemas/` ("" = diretório atual); `IsAdmin` diz quem pode construir (nil = operadores; qualquer goroutine); `Editable` diz em quais mundos valem as regras, além dos criados aqui (nil = todo mundo que não seja `Manual`); `Left` roda quando alguém sai do modo de construção e recebe o inventário de volta.

### Funções

- `func IsCustom(w *server.World) bool`  
  Informa se o mundo foi criado aqui, incluindo cópias privadas.
- `func LoadSpawn(dir string, log *slog.Logger, fallback func() *world.World) *world.World`  
  Devolve o mundo padrão salvo em `dir`, ou o de `fallback`.
- `func LoadWorld(path string) (*world.World, error)`  
  Lê um mundo salvo: uma pasta, ou um arquivo de região posto à mão ao lado de onde a pasta estaria.
