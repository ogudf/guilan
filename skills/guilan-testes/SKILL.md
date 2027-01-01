---
name: guilan-testes
description: Testes automáticos de ponta a ponta de um servidor Guilan com testbot, um cliente Minecraft mínimo. Use ao verificar comandos, entrada, blocos, chat ou lógica de partida sem abrir o jogo, e sempre antes de dizer que algo funciona.
---

# Testes

Suba o jogo em `127.0.0.1:0` (porta livre) e conecte bots pela rede.

```go
func setup(s *server.Server) error {
	_, err := s.NewWorld("spawn", world.NewFlat(8, 64))
	s.Commands.Register(server.Command{Name: "ola", Run: func(c *server.CommandContext) { c.Reply(protocol.T("oi")) }})
	s.Commands.Register(server.Command{Name: "ouro", PlayerOnly: true, Run: func(c *server.CommandContext) {
		c.Player.World().SetBlock(protocol.BlockPos{X: 2, Y: 65, Z: 2}, mcdata.State(data.BlockGoldBlock))
	}})
	return err
}

func subir(t *testing.T) *guilan.Host {
	t.Helper()
	h, err := guilan.Start(guilan.Config{Addr: "127.0.0.1:0", Setup: setup})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { h.Stop(protocol.T("fim"), time.Second) })
	return h
}

func entrar(t *testing.T, h *guilan.Host, nick string) *testbot.Bot {
	t.Helper()
	b, err := testbot.Dial(h.Addr(), testbot.Options{Name: nick})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	if err := b.Spawned(); err != nil {
		t.Fatal(err)
	}
	return b
}

func esperar(t *testing.T, b *testbot.Bot, oque string, ok func() bool) {
	t.Helper()
	if err := b.Wait(5*time.Second, ok); err != nil { // ok roda com o bot travado: pode ler os campos
		t.Fatalf("esperando %s: %v", oque, err)
	}
}

// Lê algo do servidor na goroutine do dono. Só fora de goroutines de mundo.
func noMundo[T any](t *testing.T, p *server.Player, ler func() T) T {
	t.Helper()
	ch := make(chan T, 1)
	p.Do(func() { ch <- ler() })
	select {
	case v := <-ch:
		return v
	case <-time.After(5 * time.Second):
		t.Fatal("o mundo não respondeu")
		panic("inalcançável")
	}
}

func TestJogo(t *testing.T) {
	h := subir(t)
	ana := entrar(t, h, "ana")

	if err := ana.Chat("/ola"); err != nil {
		t.Fatal(err)
	}
	esperar(t, ana, "resposta", func() bool {
		return strings.Contains(strings.Join(ana.Messages, "\n"), `"oi"`) // JSON de cada mensagem
	})

	if err := ana.Chat("/ouro"); err != nil {
		t.Fatal(err)
	}
	pos := protocol.BlockPos{X: 2, Y: 65, Z: 2}
	esperar(t, ana, "bloco", func() bool { return ana.Blocks[pos] == mcdata.State(data.BlockGoldBlock) })

	vida := noMundo(t, h.Server.Player("ana"), func() float32 { return h.Server.Player("ana").Health() })
	if vida != 20 {
		t.Errorf("vida = %v", vida)
	}
}
```

Rode com detector de corrida, sempre:

```sh
go vet ./... && go test -race ./...
```

## O bot

- Vê chat, posição, chunks, blocos, jogadores visíveis, expulsão e lista de comandos. Não vê título, inventário, placar nem menu: confira esses pelo lado do servidor, com `noMundo`.
- Fala a 1.17.1 por padrão. Não simula física: não cai nem é empurrado. Mande `b.Move(pos)`, um passo curto por vez.
- `testbot.Ping(addr, "")` devolve o JSON da lista de servidores.

## Cuidados

- Com antibot ligado, ponha `c.Allow = antibot.DefaultAllow()` no teste, ou o bot não passa.
- Com `OnePerIP`, use `Options.LocalIP: "127.0.0.2"`.
- Leia `Messages`, `Blocks`, `Pos` e os outros campos do bot **dentro** de `Wait`: fora dele, a goroutine de leitura ainda escreve neles e o `-race` acusa.
- Não use `time.Sleep` para esperar: `Wait` ou uma repetição com prazo.
- Para testar uma partida de 3 minutos, deixe os tempos numa configuração e use segundos no teste.
- Comando de admin: `h.Server.Execute("dar ana stone", func(protocol.Text) {})` roda como console.
- Lógica pura (mapas, fórmulas) se testa sem servidor.
- **Bot não substitui cliente real** para aparência, menus, física e anticheat. Diga o que ficou sem ver.
