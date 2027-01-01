# 6. Kits e habilidades

Juntando itens, etiquetas e recargas: cada kit entrega itens marcados com `Tag`, e o clique com um deles dispara a habilidade.

## Definir

```go
type habilidade struct {
	item    string
	nome    string
	recarga int // ticks
	usar    func(p *server.Player)
}

var habilidades = map[string]habilidade{
	"dash": {data.ItemFeather, "Impulso", 5 * server.TickRate, func(p *server.Player) {
		v := p.Location().Direction().Mul(1.2)
		v.Y = 0.4
		p.SetVelocity(v)
	}},
	"cura": {data.ItemRedDye, "Cura", 20 * server.TickRate, func(p *server.Player) {
		p.SetHealth(p.MaxHealth())
	}},
}
```

## Entregar

```go
func darKit(p *server.Player, ids ...string) {
	inv := p.Inventory()
	inv.Clear()
	for i, id := range ids {
		h := habilidades[id]
		nome := protocol.C("aqua", h.nome)
		it := protocol.Stack(mcdata.ItemID(h.item), 1)
		it.Name, it.Tag = &nome, id
		inv.Set(server.SlotHotbar+i, it)
	}
}
```

Reconheça o item por `Tag`, nunca pelo nome ou tipo.

## Disparar

```go
func ligarHabilidades(s *server.Server) {
	s.Hooks.Use.Add(server.Pass(func(e *server.UseEvent) {
		h, ok := habilidades[e.Item.Tag]
		if !ok || e.Hand != protocol.MainHand || e.Repeat { // Repeat: segundo aviso do mesmo clique
			return
		}
		e.Cancelled = true
		p := e.Player
		if !p.Cooldown(e.Item.Tag, h.recarga) {
			p.ActionBar(protocol.C("red", fmt.Sprintf("%s em %d s", h.nome, p.CooldownLeft(e.Item.Tag)/server.TickRate+1)))
			return
		}
		p.ItemCooldown(h.item, h.recarga)
		h.usar(p)
	}))
}
```

## Juntando

```go
func setupKits(s *server.Server) error {
	_, err := s.NewWorld("spawn", world.NewFlat(32, 64))
	ligarHabilidades(s)
	s.Commands.Register(server.Command{Name: "heroi", Run: func(c *server.CommandContext) {
		if c.Player != nil {
			darKit(c.Player, "dash", "cura")
		}
	}})
	return err
}
```
