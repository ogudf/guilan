# testbot

Um cliente Minecraft mínimo (1.17.1 por padrão) para testar servidores de ponta a ponta. Não compartilha código de pacotes com o servidor, então um erro no codec não se esconde dos dois lados.

```go
bot, err := testbot.Dial(h.Addr(), testbot.Options{Name: "ana"})
```

Ele anda, manda chat e comandos e acompanha chunks, blocos, jogadores visíveis e expulsões. Suba o servidor em `127.0.0.1:0` e veja o [guia de testes](../guides/Testes%20e%20Protocolo/1-testes.md).

## Exemplo

```go
import (
	"slices"
	"time"

	"github.com/ogudf/guilan/testbot"
)

func entra(addr string) error {
	b, err := testbot.Dial(addr, testbot.Options{Name: "robo"})
	if err != nil {
		return err
	}
	defer b.Close()
	if err := b.Spawned(); err != nil {
		return err
	}
	if err := b.Chat("/spawn"); err != nil {
		return err
	}
	return b.Wait(2*time.Second, func() bool { return slices.Contains(b.Messages, "ok") })
}
```

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Tipos

#### Bot

```go
type Bot struct {
	EntityID  int32
	Pos       protocol.Vec3
	Chunks    map[[2]int32]bool
	Messages  []string
	Blocks    map[protocol.BlockPos]uint16
	Players   map[int32]bool
	Kicked    string
	Declared  string
	Encrypted bool
}
```

Um cliente conectado. Guarda posição, chunks, mensagens, blocos, entidades de jogadores, motivo do kick e a última lista de comandos (`Declared`). Leia esses campos dentro de `Wait`, que trava o bot.

- `func Dial(addr string, o Options) (*Bot, error)`  
  Faz login e começa a ler. Login recusado devolve o Bot com `Kicked` e um erro.
- `func (b *Bot) Chat(s string) error`  
  Envia uma mensagem ou comando.
- `func (b *Bot) Close()`  
  Desconecta.
- `func (b *Bot) Move(p protocol.Vec3) error`  
  Envia uma atualização de posição.
- `func (b *Bot) Raw(data []byte) error`  
  Envia um pacote de jogo arbitrário.
- `func (b *Bot) Spawned() error`  
  Espera a primeira posição e o chunk sob ela.
- `func (b *Bot) Wait(timeout time.Duration, ok func() bool) error`  
  Bloqueia até `ok` (chamada com o bot travado) devolver true, ou estourar o tempo.

#### Options

```go
type Options struct {
	Name     string
	LocalIP  string
	Protocol int32
}
```

Opções da conexão: nome, IP de origem (ex. `127.0.0.2`) e protocolo (padrão 756).

### Funções

- `func Ping(addr, localIP string) (string, error)`  
  Devolve o JSON de status.
