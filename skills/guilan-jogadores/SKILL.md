---
name: guilan-jogadores
description: Entrada, spawn, modo de jogo, vida, teleporte, recargas, congelamento e dados por jogador no motor Guilan. Use ao decidir onde e como o jogador entra, dar itens iniciais, mover entre mundos, tratar morte e renascimento ou guardar estado temporário.
---

# Jogadores

## Entrada

```go
func setup(s *server.Server) error {
	lobby, err := s.NewWorld("lobby", world.NewFlat(32, 64))
	if err != nil {
		return err
	}
	tablist.Attach(s, tablist.Options{}) // sem lista do tab ninguém se vê

	// 1. PreJoin escolhe onde e como (coordenador, ainda sem mundo).
	s.Hooks.PreJoin.Add(server.Pass(func(e *server.JoinEvent) {
		e.World = lobby
		e.Location = protocol.At(0.5, 65, 0.5) // zero = spawn do mundo
		e.GameMode = protocol.Survival         // o padrão é Adventure
	}))
	// 2. EnterWorld roda na goroutine do mundo, a cada mundo em que ele chega.
	s.Hooks.EnterWorld.Add(server.Pass2(func(p *server.Player, w *server.World) {
		if guilan.InLogin(w) || guilan.InVerify(w) {
			return // ainda provando quem é
		}
		if w == lobby {
			preparar(p)
		}
	}))
	return nil
}

func preparar(p *server.Player) {
	p.SetGameMode(protocol.Survival)
	p.Inventory().Clear()
	p.ClearEffects()
	p.SetHealth(p.MaxHealth()) // 20 = dez corações
	p.SetFood(20)
	p.SetVelocity(protocol.Vec3{})
	p.Inventory().Set(server.SlotHotbar, protocol.Stack(mcdata.ItemID(data.ItemCompass), 1))
}
```

Sobrevivência sozinha **não** libera quebrar e colocar blocos: falta tirar o mundo do controle do `/build`, com `Config.NoBuild: true` ou `Editable` (`guilan-construcao`).

Escolha do gancho: `PreJoin` para o destino; `Join` uma vez por conexão (antes do mundo, use `p.Do` para adiar); `EnterWorld` para preparar quem chega a um mundo. Com contas ligadas, `Join` roda **antes** do login.

## Mover

| Situação | Chamada |
|---|---|
| mesmo mundo | `p.Teleport(nil, loc)` |
| outro mundo | `p.Teleport(w, w.Blocks.Spawn)`; a troca ocorre após o handler |
| de qualquer goroutine | `p.Transfer(w, loc)` |
| outro servidor do processo | `p.MoveTo(outro)` (`guilan-varios-servidores`) |

Depois de `Teleport` para outro mundo, não continue mexendo no jogador no mesmo handler: prepare-o em `EnterWorld`. Inventário, vida e modo de jogo **vão junto** entre mundos: limpe ao trocar.

## Morte

`Entity.Damage` só tira vida. Com vida 0 o cliente mostra a tela de morte, e o botão de renascer chega em `Hooks.ClientCommand` com ação 0; renascer é com o jogo. O caminho mais simples é curar e reposicionar na hora, sem tela de morte: `combat.Options.Died` (`guilan-combate`).

## Recargas

```go
func pulo(p *server.Player) {
	if !p.Cooldown("pulo", 5*server.TickRate) { // arma e devolve true, ou false se ainda corre
		p.ActionBar(protocol.C("red", fmt.Sprintf("Espere %d s", p.CooldownLeft("pulo")/server.TickRate+1)))
		return
	}
	p.ItemCooldown(data.ItemFeather, 5*server.TickRate) // acinzenta o item no cliente
	p.SetVelocity(protocol.Vec3{Y: 0.9})
}
```

`p.Notice(chave, ticks, texto)` evita repetir um aviso.

## Dados por jogador

```go
type chavePartida struct{}

type estado struct{ abates, mortes int }

func estadoDe(p *server.Player) *estado { // goroutine do mundo
	e, _ := p.Value(chavePartida{}).(*estado)
	if e == nil {
		e = &estado{}
		p.SetValue(chavePartida{}, e)
	}
	return e
}
```

Some ao desconectar. Para persistir, `guilan-salvar-dados`.

## Outros

- `p.SetFlight(true, false)` permite voar; o anticheat já sabe.
- `p.SetRestricted(true, "pronto")` congela e esconde; só `/pronto` funciona. `p.SetRestricted(false)` solta.
- `p.SetFakeBlock(pos, estado)` mostra um bloco só a ele, até `ClearFakeBlock`.
- `p.Kick(protocol.C("red", "Partida encerrada."))`.
- `p.Op()` é admin; `p.Online()` é conta original verificada; `p.Virtual()` é bot.
- Identifique pessoas por `p.ID()` (UUID) ou nick em minúsculas, nunca pelo ponteiro entre conexões. Sem contas verificadas, nenhum dos dois prova quem é.
