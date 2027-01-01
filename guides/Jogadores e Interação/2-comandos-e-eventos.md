# 2. Comandos e eventos

## Comandos

`Run` roda na goroutine do mundo de quem chamou, ou no coordenador se veio do console (`c.Player == nil`).

```go
func comandos(s *server.Server) {
	s.Commands.Register(server.Command{
		Name:    "dar",
		Aliases: []string{"give"},
		Help:    "/dar <item> [quantidade]",
		OpOnly:  true, // operadores e console
		Run: func(c *server.CommandContext) {
			p := c.Player
			if p == nil || len(c.Args) == 0 {
				c.Reply(protocol.C("red", "Uso: /dar <item> [quantidade]"))
				return
			}
			// Lookup, e não mcdata.ItemID: esse entra em pânico com nome desconhecido.
			it, ok := items.Lookup(c.Args[0], 1)
			if !ok {
				c.Reply(protocol.C("red", "Item desconhecido."))
				return
			}
			n := 1
			if len(c.Args) > 1 {
				if v, err := strconv.Atoi(c.Args[1]); err == nil && v > 0 && v <= 64 {
					n = v
				}
			}
			it.Count = int8(n)
			p.Inventory().Add(it)
		},
		// Candidatos para o último argumento (Tab).
		Complete: func(c *server.CommandContext) []string {
			if len(c.Args) == 1 {
				return []string{data.ItemStone, data.ItemIronSword, data.ItemBow, data.ItemArrow, data.ItemGoldenApple}
			}
			return nil
		},
	})

	s.Commands.Register(server.Command{
		Name: "vip",
		Help: "Exclusivo",
		// Quem não passa nem vê o comando.
		Allow: func(p *server.Player) bool { return p.Value(chaveVIP{}) != nil },
		Run:   func(c *server.CommandContext) { c.Reply(protocol.C("gold", "Olá, VIP.")) },
	})

	s.Commands.Register(server.Command{Name: "virarvip", PlayerOnly: true, Run: func(c *server.CommandContext) {
		c.Player.SetValue(chaveVIP{}, true)
		c.Server.Commands.Refresh(c.Player) // reenvia a lista de comandos
	}})

	s.Commands.Register(server.Command{Name: "dizer", Help: "/dizer <texto>", Run: func(c *server.CommandContext) {
		c.Server.Broadcast(protocol.C("light_purple", c.Line)) // Line: tudo após o nome
	}})
}

type chaveVIP struct{}
```

`PlayerOnly: true` recusa o console, então `c.Player` nunca é nil. `Secret: true` impede que os argumentos sejam registrados ou repassados (senhas). Do código: `s.Execute("dizer oi", reply)` roda como console.

## Hooks

Registre com `Add`. A função devolve `true` para seguir ou `false` para parar a fila e recusar o evento; `server.Pass` adapta uma que não devolve nada (nela, recuse com `e.Cancelled = true`). A prioridade vai de `server.Lowest` (o padrão) a `server.Max`: a mais alta roda primeiro e, no mesmo nível, a última registrada. As proteções do motor (anticheat, login, moderação) rodam antes dos seus; o comportamento padrão (dano do `combat`, baús, drops, `/build`) roda depois. Ver [Hook](../../server/README.md#hook).

| Hook | Quando |
|---|---|
| `PreJoin`, `Join`, `Quit` | entrada e saída (coordenador) |
| `EnterWorld`, `LeaveWorld`, `WorldRemoved` | troca de mundo |
| `Tick` | cada tick de cada mundo |
| `Move`, `Teleport`, `Velocity` | movimento |
| `Dig`, `Broken`, `Place` | blocos |
| `Use`, `ReleaseUse`, `Item`, `HeldSlot` | itens (botão direito, largar, trocar de mão) |
| `Attack`, `Interact`, `Swing`, `Stab` | entidades |
| `Click`, `Closed` | janelas |
| `MerchantOpen`, `MerchantClose`, `TradeSelect`, `Trade`, `Traded` | [lojas de villager](../Gameplay/8-lojas-de-villager.md) |
| `Eat`, `FoodChange`, `Exhaust`, `Regen`, `Starve` | [fome](../Gameplay/7-efeitos-e-fome.md#fome) |
| `Effect`, `EffectAction` | [efeitos](../Gameplay/7-efeitos-e-fome.md) |
| `BlockContact` | [blocos que machucam](../../combat/README.md#blocos) |
| `Redstone`, `Piston`, `NoteBlock`, `RedstoneUse`, `ComparatorSignal`, `Dispense`, `TNT`, `BlockDrop` | [redstone](../Mundos%20e%20Constru%C3%A7%C3%A3o/6-redstone.md) |
| `Criterion`, `Advancement` | [conquistas](7-conquistas.md) |
| `Command` | comando digitado |
| `WorldPanic` | falha num tick |
| `Chat`, `Action`, `ClientCommand`, `Activity`, `SkinChanged` | diversos |
| `Packet`, `Inbound` | pacotes ([Pacotes e versões](../Testes%20e%20Protocolo/2-pacotes-e-versoes.md)) |
| `CanSee`, `Listed` | visibilidade e sugestões |

## Proteger o spawn

```go
func proteger(s *server.Server, spawn *server.World) {
	s.Hooks.Dig.Add(server.Pass(func(e *server.DigEvent) {
		if e.Player.World() == spawn && !e.Player.Op() {
			e.Cancelled = true
		}
	}))
	s.Hooks.Place.Add(server.Pass(func(e *server.PlaceEvent) {
		if e.Player.World() == spawn && !e.Player.Op() {
			e.Cancelled = true
		}
	}))
	// Quem cai volta ao spawn.
	s.Hooks.Move.Add(server.Pass(func(e *server.MoveEvent) {
		if !e.Cancelled && e.To.Y < 40 {
			e.Player.Teleport(nil, e.Player.World().Blocks.Spawn)
		}
	}))
}
```

Três travas já vêm ligadas, e este exemplo só faz diferença quando você as tira:

- o modo de entrada é `Adventure`, que impede cavar e colocar;
- o `/build` recusa quem não está construindo, mesmo em sobrevivência: libere com `Config.NoBuild: true` ou `edit.Options.Editable` ([Construção](../Mundos%20e%20Constru%C3%A7%C3%A3o/2-construcao.md));
- quem cai abaixo de y -64 já volta ao spawn.

Para um mundo inteiro, `w.Rules.Protected = true` e `w.Rules.Void = 40` fazem o mesmo sem hook ([Ambiente](../Mundos%20e%20Constru%C3%A7%C3%A3o/5-ambiente.md)). Largar itens vem **cancelado** por padrão; para permitir, `e.Cancelled = false` em `Hooks.Item`.

## Botão direito

```go
func bussola(s *server.Server) {
	id := mcdata.ItemID(data.ItemCompass)
	s.Hooks.Use.Add(server.Pass(func(e *server.UseEvent) {
		if e.Item.ID != id || e.Hand != protocol.MainHand || e.Repeat { // Repeat: segundo aviso do mesmo clique
			return
		}
		e.Cancelled = true
		if e.Block != nil { // clicou num bloco
			e.Player.Message(protocol.T("Clicou em " + mcdata.BlockName(e.Player.World().Block(e.Block.Pos))))
			return
		}
		e.Player.Message(protocol.T("Clicou no ar."))
	}))
}
```

## Chat próprio

```go
func chat(s *server.Server) {
	s.Hooks.Chat.Add(server.Pass(func(e *server.ChatEvent) {
		if e.Cancelled { // mutado, por exemplo
			return
		}
		e.Cancelled = true // entrego eu mesmo, só no mundo do autor
		e.Player.World().Message(protocol.Join(
			protocol.C("gray", "["), protocol.C("green", e.Player.Name()), protocol.C("gray", "] "),
			protocol.T(e.Message)))
	}))
}
```

## Observar eventos

`Subscribe` é para logs e pontes (Discord, painel). Nunca trava o jogo: se o buffer encher, eventos são descartados.

```go
func registrar(s *server.Server) (parar func()) {
	ch, cancelar := s.Subscribe(256)
	fim := make(chan struct{})
	go func() {
		for {
			select {
			case e := <-ch:
				slog.Info("evento", "tipo", e.Kind, "jogador", e.Player, "texto", e.Message)
			case <-fim:
				return
			}
		}
	}()
	return func() { cancelar(); close(fim) } // o canal não é fechado
}
```

## Juntando

```go
func setupComandosEventos(s *server.Server) error {
	w, err := s.NewWorld("spawn", world.NewFlat(32, 64))
	if err != nil {
		return err
	}
	comandos(s)
	proteger(s, w)
	bussola(s)
	chat(s)
	registrar(s)
	return nil
}
```

Comandos e eventos também podem vir de [plugins](../Iniciando%20um%20Servidor/5-plugins.md), carregados e descarregados com o servidor no ar.
