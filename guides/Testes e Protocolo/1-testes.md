# 1. Testes

`guilan/testbot` é um cliente Minecraft mínimo, independente do código de protocolo do servidor. Suba o jogo em `127.0.0.1:0` e conecte bots.

Ele fala o protocolo da 1.17.x (756 por padrão) e entende só parte dos pacotes: chat, posição, chunks, blocos, jogadores visíveis, expulsão e lista de comandos.

## Um teste completo

```go
func jogoDeTeste(s *server.Server) error {
	_, err := s.NewWorld("spawn", world.NewFlat(8, 64))
	s.Commands.Register(server.Command{Name: "ola", Run: func(c *server.CommandContext) {
		c.Reply(protocol.T("oi"))
	}})
	s.Commands.Register(server.Command{Name: "ouro", Run: func(c *server.CommandContext) {
		if c.Player != nil {
			c.Player.World().SetBlock(protocol.BlockPos{X: 2, Y: 64, Z: 2}, mcdata.State(data.BlockGoldBlock))
		}
	}})
	return err
}

func TestJogo(t *testing.T) {
	h, err := guilan.Start(guilan.Config{Addr: "127.0.0.1:0", Setup: jogoDeTeste})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { h.Stop(protocol.T("fim"), time.Second) })

	bot, err := testbot.Dial(h.Addr(), testbot.Options{Name: "ana"})
	if err != nil {
		t.Fatal(err)
	}
	defer bot.Close()
	if err := bot.Spawned(); err != nil {
		t.Fatal(err)
	}

	// Comando e resposta. A condição roda com o bot travado.
	if err := bot.Chat("/ola"); err != nil {
		t.Fatal(err)
	}
	err = bot.Wait(5*time.Second, func() bool {
		return strings.Contains(strings.Join(bot.Messages, "\n"), `"oi"`)
	})
	if err != nil {
		t.Fatal(err)
	}

	// Mudança de bloco vista pelo cliente.
	bot.Chat("/ouro")
	pos := protocol.BlockPos{X: 2, Y: 64, Z: 2}
	if err := bot.Wait(5*time.Second, func() bool { return bot.Blocks[pos] == mcdata.State(data.BlockGoldBlock) }); err != nil {
		t.Fatal(err)
	}

	// Movimento confirmado do lado do servidor, na goroutine do mundo.
	alvo := bot.Pos
	alvo.X++
	bot.Move(alvo)
	p := h.Server.Player("ana")
	chegou := func() bool {
		ch := make(chan float64, 1)
		p.Do(func() { ch <- p.Location().X })
		return <-ch == alvo.X
	}
	for prazo := time.Now().Add(5 * time.Second); !chegou(); time.Sleep(20 * time.Millisecond) {
		if time.Now().After(prazo) {
			t.Fatal("não se moveu")
		}
	}
}
```

`bot.Messages` guarda o JSON de cada mensagem. `bot.Raw` envia um pacote arbitrário, para testar entrada hostil. `testbot.Ping` devolve o JSON de status.

## Dois bots

Com `OnePerIP` ligado, use `Options.LocalIP` (`"127.0.0.2"`). Com o antibot ligado, isente a rede local com `c.Allow = antibot.DefaultAllow()`, ou o bot, que não simula a queda, não passa da verificação.

## Rodar

```sh
go test -race ./meujogo/...
go vet ./...
```

Bots não substituem um teste com o cliente real.
