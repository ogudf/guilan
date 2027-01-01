---
name: guilan-pacotes-versoes
description: Enviar e receber pacotes crus e lidar com clientes de versões diferentes (1.7.2 a 26.4.1) no motor Guilan. Use quando não há método pronto para um efeito visual, ao interceptar pacotes, falar com mods por plugin message ou tratar recursos ausentes em clientes antigos.
---

# Pacotes e versões

Os pacotes de `guilan/protocol` são **semânticos**: você preenche um só e cada codec o traduz para a versão do cliente. Antes, veja se já existe um método em `Player`, `Entity` ou `World`.

```go
func setup(s *server.Server) error {
	if _, err := s.NewWorld("spawn", world.NewFlat(16, 64)); err != nil {
		return err
	}
	s.Hooks.Packet.Add(func(p *server.Player, pk protocol.Packet) bool { // goroutine do mundo
		if m, ok := pk.(*protocol.PluginMessage); ok {
			s.Log().Info("plugin message", "nick", p.Name(), "canal", m.Channel, "bytes", len(m.Data))
		}
		return true // false descarta
	})
	s.Commands.Register(server.Command{Name: "visual", PlayerOnly: true, Run: func(c *server.CommandContext) {
		p := c.Player
		p.Send(&protocol.GameState{Reason: protocol.GameStartRain}) // chuva só para ele
		p.Send(&protocol.TimeUpdate{Time: -18000})                  // noite parada
		p.SetFakeBlock(protocol.BlockPos{X: 1, Y: 65, Z: 1}, mcdata.State(data.BlockGlass))
		p.Send(&protocol.PluginMessage{Channel: "meujogo:ola", Data: []byte("oi")})
	}})
	s.Hooks.EnterWorld.Add(server.Pass2(func(p *server.Player, _ *server.World) { avisar(p) }))
	return nil
}

func avisar(p *server.Player) {
	switch v := p.Protocol(); {
	case v == 0: // jogador virtual
	case v < 107: // 1.8 ou 1.7
		p.Message(protocol.T("Seu cliente é antigo: sem segunda mão nem boss bar."))
	case v >= 766: // 1.20.5+
		p.Message(protocol.T("Seu cliente aceita transferência entre servidores."))
	}
}
```

| Destino | Chamada |
|---|---|
| um jogador | `p.Send(pk)` |
| o mundo | `w.Broadcast(pk)` |
| quem vê a entidade | `w.SendViewers(e, pk)` |
| todos | `s.SendAll(pk)` |

## O que falta em clientes antigos

| Versão | Sem |
|---|---|
| 1.7 | título, action bar, cabeçalho do tab, resource pack, espectador (vira aventura), hologramas corretos |
| 1.8 | boss bar, recarga de item no ícone, segunda mão |
| antes da 1.12 | conquistas |
| antes da 1.13 | muitos blocos, trocados por parecidos |
| antes da 1.20.5 | transferência |

Lista completa: `protocol.Versions()` e o `README.md` do pacote `protocol`.

## Exigir uma versão mínima

```go
func soModernos(s *server.Server, minimo int32) {
	s.Hooks.Join.Add(server.Pass(func(p *server.Player) {
		if v := p.Protocol(); v != 0 && v < minimo {
			p.Kick(protocol.C("red", "Use a versão 1.13 ou mais nova."))
		}
	}))
}
```

`items.MinVersion(item)` diz desde que protocolo um item existe.

## Cuidados

- Não altere um pacote depois de enviar: crie outro. Ele é codificado em outra goroutine.
- `Hooks.Inbound` roda na thread de rede: só métodos seguros, e rápido.
- Pacote cru não muda o estado do servidor. Um bloco falso pode confundir o anticheat; um item falso some na próxima sincronização.
- Entidade só de pacotes: reserve o ID com `s.NewEntityID()`.
- Devolver `false` em `Hooks.Packet` pode quebrar o `/build`: veja `Passthrough` em `guilan-construcao`.
