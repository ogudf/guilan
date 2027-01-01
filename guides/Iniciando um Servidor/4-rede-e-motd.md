# 4. Rede, MOTD e lista de servidores

`Config.Net` é consultado a cada conexão e ping, então tudo aqui pode mudar com o servidor no ar.

## Opções

| Campo | Efeito |
|---|---|
| `MOTD` | texto da lista de servidores, com marcação `[cor:texto]` |
| `MaxPlayers` | o número mostrado na lista |
| `OnePerIP` | um cliente por IP (atrapalha quem divide a mesma internet) |
| `LAN` | anuncia na rede local |
| `CompressionThreshold` | tamanho a partir do qual comprime; negativo desliga |
| `TabAvatars` | criptografa também não verificados, para aparecerem cabeças no tab (1.20.5+) |

`MaxPlayers` daqui só é exibido. Quem limita a entrada é `server.Options.MaxPlayers`.

Com a porta de `Config.Addr` ocupada, o servidor abre na próxima livre. Confira `h.Addr()`.

## MOTD que muda

```go
type motd struct{ texto atomic.Value }

func (m *motd) opcoes() mcnet.Options {
	t, _ := m.texto.Load().(string)
	return mcnet.Options{MOTD: t, MaxPlayers: 100}
}

func iniciarComMOTD(addr string) (*guilan.Host, error) {
	m := &motd{}
	m.texto.Store("[gold:Meu jogo] [gray:abrindo]")
	return guilan.Start(guilan.Config{
		Addr:   addr,
		Net:    m.opcoes,
		Server: server.Options{HideSample: true}, // a lista mostra só a contagem
		Setup: func(s *server.Server) error {
			_, err := s.NewWorld("spawn", world.NewFlat(16, 64))
			s.Commands.Register(server.Command{Name: "motd", OpOnly: true, Run: func(c *server.CommandContext) {
				m.texto.Store(c.Line)
			}})
			return err
		},
	})
}
```

`opcoes` roda nas goroutines de conexão: use `atomic` ou um mutex.

## Consultar outro servidor

`testbot.Ping` devolve o JSON de status, útil para monitorar.

```go
func estaNoAr(addr string) bool {
	_, err := testbot.Ping(addr, "") // o segundo é o IP local; "" = qualquer
	return err == nil
}
```
