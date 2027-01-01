---
name: guilan-kits-habilidades
description: Kits, classes e habilidades ativadas por item com recarga no motor Guilan. Use em jogos de classes, hardcore games, batalhas de heróis ou qualquer item que dispara um poder.
---

# Kits e habilidades

Cada kit entrega itens com `Tag`; o clique num deles procura a habilidade na tabela.

```go
type habilidade struct {
	item    string
	nome    string
	recarga int                         // ticks
	usar    func(p *server.Player) bool // false: não gastou a recarga
}

var habilidades = map[string]habilidade{
	"dash": {data.ItemFeather, "Impulso", 5 * server.TickRate, func(p *server.Player) bool {
		v := p.Location().Direction().Mul(1.2)
		v.Y = 0.4
		p.SetVelocity(v)
		return true
	}},
	"cura": {data.ItemRedDye, "Cura", 20 * server.TickRate, func(p *server.Player) bool {
		if p.Health() >= p.MaxHealth() {
			return false
		}
		p.SetHealth(min(p.MaxHealth(), p.Health()+8))
		return true
	}},
	"furia": {data.ItemBlazePowder, "Fúria", 30 * server.TickRate, func(p *server.Player) bool {
		p.AddEffect(data.EffectStrength, 0, 5*server.TickRate, true)
		return true
	}},
}

type kit struct {
	arma    string
	poderes []string
}

var kits = map[string]kit{
	"guerreiro": {data.ItemIronSword, []string{"furia", "cura"}},
	"ninja":     {data.ItemStoneSword, []string{"dash"}},
}

type chaveKit struct{}

func darKit(p *server.Player, nome string) bool {
	k, ok := kits[nome]
	if !ok {
		return false
	}
	p.SetValue(chaveKit{}, nome)
	inv := p.Inventory()
	inv.Clear()
	inv.Set(server.SlotHotbar, items.New(k.arma).Unbreakable().Stack())
	for i, id := range k.poderes {
		h := habilidades[id]
		inv.Set(server.SlotHotbar+1+i, items.New(h.item).Name(protocol.C("aqua", h.nome)).Tag(id).Stack())
	}
	return true
}

func setup(s *server.Server) error {
	if _, err := s.NewWorld("arena", world.NewFlat(32, 64)); err != nil {
		return err
	}
	s.Hooks.Use.Add(server.Pass(func(e *server.UseEvent) {
		h, ok := habilidades[e.Item.Tag]
		if !ok || e.Hand != protocol.MainHand {
			return
		}
		e.Cancelled = true // não coloca bloco nem usa o item
		if e.Repeat {
			return
		}
		p := e.Player
		chave := "hab:" + e.Item.Tag
		if resta := p.CooldownLeft(chave); resta > 0 {
			p.ActionBar(protocol.C("red", fmt.Sprintf("%s em %d s", h.nome, resta/server.TickRate+1)))
			return
		}
		if h.usar(p) {
			p.Cooldown(chave, h.recarga)
			p.ItemCooldown(h.item, h.recarga) // acinzenta o ícone
		}
	}))
	s.Commands.Register(server.Command{Name: "kit", Help: "/kit <nome>", PlayerOnly: true,
		Complete: func(*server.CommandContext) []string { return slices.Sorted(maps.Keys(kits)) },
		Run: func(c *server.CommandContext) {
			if len(c.Args) != 1 || !darKit(c.Player, c.Args[0]) {
				c.Reply(protocol.T("Kits: " + strings.Join(slices.Sorted(maps.Keys(kits)), ", ")))
			}
		}})
	return nil
}
```

## Variações

- **Passiva**: confira `p.Value(chaveKit{})` em `combat.Options.Dealt` ou `Taken` e devolva um multiplicador.
- **Ao agachar**: `Hooks.Action` com `protocol.StartSneaking`.
- **Ao abater**: em `combat.Options.Died`.
- **Escolha por menu**: um botão por kit chamando `darKit` (`guilan-menus`).

## Cuidados

- Impeça `/kit` no meio da partida: confira a fase (`guilan-partidas`).
- Recargas são por jogador e sobrevivem à morte. Zere com `p.ResetCooldown(chave)` ao iniciar outra partida.
- Se a habilidade muda a velocidade ou faz voar **por fora** de `SetVelocity`, `SetFlight` e `AddEffect`, informe o anticheat em `Config.Movement` (`guilan-anticheat`).
- Clientes 1.8 não mostram a recarga no ícone: o aviso na action bar cobre esses casos.
