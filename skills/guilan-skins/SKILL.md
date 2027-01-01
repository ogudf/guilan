---
name: guilan-skins
description: Ler, aplicar e restaurar skins de jogadores e NPCs no motor Guilan. Use ao criar uniformes de time, disfarces, comando de skin ou NPC com a aparência de um nick.
---

# Skins

Três caminhos sem código:

- `Config.NickSkins: true`: cada um veste a skin do nick original. Só visual, não prova quem é.
- `Config.Accounts`: traz o comando `/skin`.
- Nenhum dos dois: skins padrão.

Por código, a busca na Mojang usa a rede: sempre em `Async`.

```go
var mojang = auth.NewMojang(auth.MojangConfig{})

func vestir(p *server.Player, nick string) {
	p.Async(func(ctx context.Context) func() {
		skin, err := mojang.Textures(ctx, nick)
		return func() { // goroutine do mundo
			if err != nil || skin == nil {
				p.Message(protocol.C("red", "Skin não encontrada."))
				return
			}
			p.SetSkin(skin)
		}
	})
}

type chaveSkin struct{}

func disfarcar(p *server.Player, skin []protocol.Property) {
	if p.Value(chaveSkin{}) == nil { // guarda só a original
		p.SetValue(chaveSkin{}, p.Properties())
	}
	p.SetSkin(skin)
}

func restaurar(p *server.Player) {
	if antes, ok := p.Value(chaveSkin{}).([]protocol.Property); ok {
		p.SetSkin(antes)
		p.SetValue(chaveSkin{}, nil)
	}
}

func setup(s *server.Server) error {
	if _, err := s.NewWorld("spawn", world.NewFlat(32, 64)); err != nil {
		return err
	}
	tablist.Attach(s, tablist.Options{}) // refaz a lista quando a skin muda
	s.Commands.Register(server.Command{Name: "vestir", Help: "/vestir <nick>", PlayerOnly: true, Run: func(c *server.CommandContext) {
		if len(c.Args) != 1 {
			c.Reply(protocol.T("Uso: /vestir <nick>"))
			return
		}
		if !c.Player.Cooldown("vestir", 10*server.TickRate) { // a Mojang limita as consultas
			c.Reply(protocol.C("red", "Espere um pouco."))
			return
		}
		vestir(c.Player, c.Args[0])
	}})
	s.Commands.Register(server.Command{Name: "disfarce", PlayerOnly: true, Run: func(c *server.CommandContext) {
		disfarcar(c.Player, nil) // nil = skin padrão
	}})
	s.Commands.Register(server.Command{Name: "restaurar", PlayerOnly: true, Run: func(c *server.CommandContext) {
		restaurar(c.Player)
	}})
	return nil
}
```

## Cuidados

- A textura precisa ser assinada pela Mojang. Um PNG seu só funciona depois de enviado a uma conta ou a um serviço que gere a assinatura; guarde `Value` e `Signature` em `protocol.Property`.
- Guarde em cache as skins que usa sempre: busque uma vez no início e reaproveite o slice, sem alterá-lo.
- Se você cuida do tab sem `tablist`, refaça a entrada em `Hooks.SkinChanged`.
- Skin em NPC: `guilan-npcs`.
