# sidebar

A barra lateral (scoreboard) em camadas nomeadas.

## Exemplo

```go
import (
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/sidebar"
)

func painel(p *server.Player) {
	sidebar.Show(p, "lobby", protocol.T("GUILAN"), []protocol.Text{protocol.T("Moedas: 10")})
	sidebar.Show(p, "partida", protocol.T("Partida"), []protocol.Text{protocol.T("1:00")})
	sidebar.Hide(p, "partida") // volta a camada "lobby"
}
```

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Funções

- `func Hide(p *server.Player, name string)`  
  Remove uma camada, mostrando a de baixo.
- `func Lines(p *server.Player) []protocol.Text`  
  As linhas que o jogador vê agora.
- `func Show(p *server.Player, name string, title protocol.Text, lines []protocol.Text)`  
  Define título e linhas (até 15) de uma camada, enviando só o que mudou. Camada nova vai para o topo. Chame na goroutine do mundo do jogador.
