---
name: guilan-rede-motd
description: MOTD, lista de servidores, número de vagas, LAN e opções de conexão num servidor Guilan. Use ao personalizar o que aparece na lista de servidores, mudar o MOTD com o servidor no ar ou consultar o status de outro servidor.
---

# Rede e MOTD

`Config.Net` é consultado a cada conexão e ping: tudo pode mudar em execução.

```go
type motd struct{ texto atomic.Value }

func (m *motd) opcoes() mcnet.Options { // goroutines de conexão
	t, _ := m.texto.Load().(string)
	return mcnet.Options{MOTD: t, MaxPlayers: 100}
}

func iniciar(addr string) (*guilan.Host, error) {
	m := &motd{}
	m.texto.Store("[gold:Meu jogo] [gray:abrindo]")
	return guilan.Start(guilan.Config{
		Addr:   addr,
		Net:    m.opcoes,
		Server: server.Options{MaxPlayers: func() int { return 100 }}, // este barra de verdade
		Setup: func(s *server.Server) error {
			_, err := s.NewWorld("spawn", world.NewFlat(16, 64))
			s.Commands.Register(server.Command{Name: "motd", OpOnly: true, Run: func(c *server.CommandContext) {
				m.texto.Store(c.Line)
			}})
			return err
		},
	})
}

// Status de qualquer servidor Java. Bloqueia: fora de um tick.
func estaNoAr(addr string) bool {
	_, err := testbot.Ping(addr, "")
	return err == nil
}
```

## Opções de `mcnet.Options`

| Campo | Efeito |
|---|---|
| `MOTD` | texto com marcação `[cor:texto]`; cores com nomes vanilla (`gold`, `dark_red`) |
| `MaxPlayers` | o número mostrado, só exibição |
| `OnePerIP` | um cliente por IP; atrapalha testes e casas com dois jogadores |
| `LAN` | anuncia na rede local |
| `CompressionThreshold` | bytes a partir dos quais comprime; negativo desliga |
| `TabAvatars` | mostra cabeças no tab para não verificados (1.20.5+) |

`server.Options.HideSample` tira os nicks do ping.

## Limites

- Só Java Edition. Não há suporte a Bedrock.
- O motor não lê cabeçalho de proxy (BungeeCord, Velocity ou PROXY protocol). Atrás de um proxy, todos chegam com o IP dele, e antibot e `OnePerIP` tratam todos como um só. Para vários servidores use `guilan-varios-servidores`.
- Porta ocupada faz o motor tentar a próxima: registre `h.Addr()` no log.
