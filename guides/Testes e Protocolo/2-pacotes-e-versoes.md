# 2. Pacotes e versões

A lógica do jogo trabalha com **pacotes semânticos** (`guilan/protocol`) e IDs próprios do motor. Cada codec traduz para a versão do cliente. Você quase nunca precisa saber a versão.

## Enviar

Quando não há método pronto, envie o pacote:

```go
func chuva(p *server.Player, ligada bool) {
	motivo := byte(protocol.GameStopRain)
	if ligada {
		motivo = protocol.GameStartRain
	}
	p.Send(&protocol.GameState{Reason: motivo})
}

func noite(p *server.Player) {
	p.Send(&protocol.TimeUpdate{Time: -18000}) // negativo congela o sol
}

func esperaDoItem(p *server.Player, item string, ticks int32) {
	p.Send(&protocol.SetCooldown{Item: mcdata.ItemID(item), Ticks: ticks})
}

// Bloco falso, que some quando o chunk é reenviado. Para um que dure, veja SetFakeBlock em Jogadores.
func blocoPassageiro(p *server.Player, pos protocol.BlockPos) {
	p.Send(&protocol.BlockChange{Pos: pos, State: mcdata.State(data.BlockGlass)})
}
```

`p.Send` (um), `w.Broadcast` (mundo), `w.SendViewers(e, pk)` (quem vê a entidade), `s.SendAll` (todos). Não altere o pacote depois de enviar.

## Receber

`Hooks.Packet` roda na goroutine do mundo e pode descartar (`false`). `Hooks.Inbound` roda na thread de rede, antes da fila: use só métodos seguros para concorrência.

```go
func espiar(s *server.Server) {
	s.Hooks.Packet = append(s.Hooks.Packet, func(p *server.Player, pk protocol.Packet) bool {
		if m, ok := pk.(*protocol.PluginMessage); ok {
			s.Log().Info("plugin message", "nick", p.Name(), "canal", m.Channel, "bytes", len(m.Data))
		}
		return true
	})
	s.Hooks.Join = append(s.Hooks.Join, func(p *server.Player) {
		p.Send(&protocol.PluginMessage{Channel: "meujogo:ola", Data: []byte("oi")})
	})
}
```

Para entidades que você controla só por pacotes, reserve um ID com `s.NewEntityID()`.

## Versões

Suportadas: as listadas em `protocol.Versions()` (veja a tabela em [protocol](../../protocol/)). `p.Protocol()` dá a do cliente, 0 para virtuais.

```go
func aviso(p *server.Player) {
	switch v := p.Protocol(); {
	case v == 0: // virtual
	case v < 393: // antes da 1.13
		p.Message(protocol.T("Seu cliente é antigo: alguns blocos aparecem trocados."))
	case v >= 766: // 1.20.5+
		p.Message(protocol.T("Seu cliente aceita transferência entre servidores."))
	}
}
```

Blocos, itens e entidades que a versão não conhece são trocados por substitutos pelo codec.

## Juntando

```go
func setupPacotesVersoes(s *server.Server) error {
	if _, err := s.NewWorld("spawn", world.NewFlat(16, 64)); err != nil {
		return err
	}
	espiar(s)
	s.Hooks.Join = append(s.Hooks.Join, func(p *server.Player) {
		p.Do(func() {
			aviso(p)
			chuva(p, true)
			noite(p)
			esperaDoItem(p, data.ItemEnderPearl, 100)
			blocoPassageiro(p, protocol.BlockPos{X: 1, Y: 64, Z: 1})
		})
	})
	return nil
}
```
