# 3. Skins

Com `Config.Accounts`, o jogador já tem `/skin`. Com `Config.NickSkins`, cada um veste a skin do nick original. Este guia é para trocar skins pelo código.

## Buscar e aplicar

A busca na Mojang bloqueia: rode em `p.Async`. `SetSkin` roda no mundo do jogador e atualiza todos que o veem.

```go
var mojang = auth.NewMojang(auth.MojangConfig{})

func vestir(p *server.Player, nick string) {
	p.Async(func(ctx context.Context) func() {
		skin, err := mojang.Textures(ctx, nick)
		return func() {
			if err != nil || skin == nil {
				p.Message(protocol.C("red", "Skin não encontrada."))
				return
			}
			p.SetSkin(skin)
		}
	})
}
```

Voltar à anterior é guardar antes o que `p.Properties()` devolve e passar de volta a `SetSkin`.

## Uniforme de partida

```go
type chaveSkin struct{}

func uniformizar(p *server.Player, uniforme []protocol.Property) {
	p.SetValue(chaveSkin{}, p.Properties())
	p.SetSkin(uniforme)
}

func devolver(p *server.Player) {
	if antiga, ok := p.Value(chaveSkin{}).([]protocol.Property); ok {
		p.SetSkin(antiga)
	}
}
```

A lista do tab precisa ser refeita quando a skin muda: `guilan/tablist` faz isso sozinho; no código manual, use `Hooks.SkinChanged`.

## Juntando

```go
func setupSkins(s *server.Server) error {
	_, err := s.NewWorld("spawn", world.NewFlat(32, 64))
	tablist.Attach(s, tablist.Options{})
	s.Commands.Register(server.Command{Name: "vestir", Help: "/vestir <nick>", Run: func(c *server.CommandContext) {
		if c.Player != nil && len(c.Args) == 1 {
			vestir(c.Player, c.Args[0])
		}
	}})
	return err
}
```
