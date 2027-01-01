# 1. Jogadores

`world.NewFlat(32, 64)` põe o piso em y 64: os pés ficam em 65.

## Entrada

`PreJoin` decide como o jogador entra; `Join` roda logo depois. Os dois rodam no coordenador, **antes de o jogador ter mundo** (`p.World()` é nil). Em `Join` você pode mexer direto no jogador, ou usar `p.Do`, que espera ele chegar.

```go
func entrada(s *server.Server, lobby *server.World) {
	s.Hooks.PreJoin.Add(server.Pass(func(e *server.JoinEvent) {
		e.World = lobby
		e.Location = protocol.At(0.5, 65, 0.5) // zero = spawn do mundo
		e.GameMode = protocol.Survival          // o padrão é Adventure
	}))
	s.Hooks.Join.Add(server.Pass(func(p *server.Player) {
		p.Inventory().Set(server.SlotHotbar, protocol.Stack(mcdata.ItemID(data.ItemCompass), 1))
		p.Message(protocol.C("gold", "Bem-vindo, "+p.Name()+"!"))
		p.Do(func() { p.World().Message(protocol.T(p.Name() + " chegou.")) })
	}))
	s.Hooks.Quit.Add(server.Pass(func(p *server.Player) {
		s.Broadcast(protocol.C("gray", p.Name()+" saiu."))
	}))
}
```

## Lista de jogadores (obrigatório)

O motor **não envia `PlayerInfo`**. Sem isso os jogadores não se enxergam. O normal é chamar `tablist.Attach` ([Tab pronto](4-tab.md)); à mão, o mínimo é:

```go
func listaDeJogadores(s *server.Server) {
	entrada := func(p *server.Player) protocol.PlayerInfoEntry {
		return protocol.PlayerInfoEntry{UUID: p.ID(), Name: p.Name(), Properties: p.Properties(),
			GameMode: p.GameMode(), Ping: int32(p.Ping())}
	}
	um := func(p *server.Player) *protocol.PlayerInfo {
		return &protocol.PlayerInfo{Action: protocol.InfoAdd, Entries: []protocol.PlayerInfoEntry{entrada(p)}}
	}
	s.Hooks.Join.Add(server.Pass(func(p *server.Player) {
		for _, o := range s.Players() { // inclui o próprio p
			p.Send(um(o))
			if o != p {
				o.Send(um(p))
			}
		}
	}), server.Max)
	s.Hooks.Quit.Add(server.Pass(func(p *server.Player) {
		s.SendAll(&protocol.PlayerInfo{Action: protocol.InfoRemove,
			Entries: []protocol.PlayerInfoEntry{{UUID: p.ID()}}})
	}))
	// Skin trocada: recriar a entrada.
	s.Hooks.SkinChanged.Add(server.Pass(func(p *server.Player) { s.SendAll(um(p)) }))
}
```

A prioridade `server.Max` faz este hook rodar antes dos que mostram o jogador a alguém: no mesmo nível, o último registrado roda primeiro. Se usar `guilan/rooms`, ele já cuida da lista.

## Estado do jogador

Tudo na goroutine do mundo.

```go
func preparar(p *server.Player) {
	p.SetGameMode(protocol.Survival)
	p.SetHealth(20) // meios corações
	p.SetFood(20)   // acima de 6 pode correr
	p.ClearEffects()
	p.AddEffect(data.EffectSpeed, 1, 30*server.TickRate, true) // nível II por 30 s
	p.AddExperience(17)
	p.SetFlight(true, false) // pode voar, começa no chão
}

func status(p *server.Player) string {
	l := p.Location()
	return fmt.Sprintf("%s ping=%dms protocolo=%d pos=%.1f,%.1f,%.1f agachado=%t correndo=%t",
		p.Name(), p.Ping(), p.Protocol(), l.X, l.Y, l.Z, p.Sneaking(), p.Sprinting())
}
```

`p.RemoveEffect(nome)` encerra um efeito só, e `p.Experience()` devolve pontos e nível. O servidor executa os efeitos (veneno fere, regeneração cura): não aplique de novo. A fome vem desligada. Ver [Efeitos e fome](../Gameplay/7-efeitos-e-fome.md).

## Recargas

`Cooldown` arma uma recarga com o nome que você quiser e devolve `false` enquanto ela não termina. `ItemCooldown` acinzenta o item no cliente.

```go
func pulo(p *server.Player) {
	if !p.Cooldown("pulo", 5*server.TickRate) {
		p.ActionBar(protocol.C("red", fmt.Sprintf("Espere %d s", p.CooldownLeft("pulo")/server.TickRate+1)))
		return
	}
	p.ItemCooldown(data.ItemFeather, 5*server.TickRate)
	p.SetVelocity(protocol.Vec3{Y: 0.9})
}
```

`ResetCooldown` encerra a recarga na hora.

## Bloco falso

`SetFakeBlock` mostra a um jogador um bloco que o mundo não tem, até `ClearFakeBlock`. O movimento continua valendo contra o mundo real.

```go
func marcar(p *server.Player, pos protocol.BlockPos) {
	p.SetFakeBlock(pos, mcdata.State(data.BlockGlass))
	p.World().After(3*server.TickRate, func() { p.ClearFakeBlock(pos) })
}
```

O anticheat já conhece o voo e os efeitos do servidor; o que mudar o movimento de outro jeito precisa ser informado a ele: veja `Config.Movement` no [Contas, antibot e anticheat](../Contas%20e%20Seguran%C3%A7a/1-contas-e-protecao.md).

## Mover e expulsar

```go
func mover(p *server.Player, destino *server.World) {
	p.Teleport(nil, protocol.At(10.5, 65, 10.5))    // mesmo mundo
	p.Teleport(destino, destino.Blocks.Spawn)       // troca ao fim do handler
}

func moverDeFora(p *server.Player, w *server.World) {
	p.Transfer(w, protocol.At(0.5, 65, 0.5)) // qualquer goroutine
}

func expulsar(p *server.Player) { p.Kick(protocol.C("red", "Partida encerrada.")) }
```

## Congelar (login, fila)

`SetRestricted` imobiliza e esconde; só os comandos listados funcionam.

```go
func congelar(p *server.Player)    { p.SetRestricted(true, "pronto") }
func descongelar(p *server.Player) { p.SetRestricted(false) }
```

## Jogadores virtuais

Aparecem e combatem como os outros, sem conexão. Você os controla com `Input`. Um que persegue e bate: [NPCs e bots](../Gameplay/10-npcs-e-bots.md).

```go
func boneco(s *server.Server, w *server.World) error {
	p, err := s.AddVirtualPlayer("Treino", nil, w, protocol.At(3.5, 65, 0.5), protocol.Survival)
	if err != nil {
		return err
	}
	// Liste-o no tab (veja acima), senão os clientes não o desenham.
	p.Do(func() {
		var acenar func()
		acenar = func() {
			p.Input(&protocol.ArmSwing{Hand: protocol.MainHand})
			p.After(2*server.TickRate, acenar) // para quando ele sai do mundo
		}
		acenar()
	})
	return nil
}
```

`Hooks.Join` roda para eles também; use `p.Virtual()` para distinguir. `Send` para um virtual não faz nada.

## Juntando

```go
func setupJogadores(s *server.Server) error {
	w, err := s.NewWorld("lobby", world.NewFlat(32, 64))
	if err != nil {
		return err
	}
	listaDeJogadores(s)
	entrada(s, w)
	s.Commands.Register(server.Command{Name: "preparar", Run: func(c *server.CommandContext) {
		if p := c.Player; p != nil {
			preparar(p)
			c.Reply(protocol.T(status(p)))
		}
	}})
	s.Commands.Register(server.Command{Name: "boneco", Run: func(c *server.CommandContext) {
		if err := boneco(c.Server, w); err != nil {
			c.Reply(protocol.C("red", err.Error()))
		}
	}})
	return nil
}
```
