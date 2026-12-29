# 3. Regiões

`guilan/regions` vigia caixas dentro de um mundo: quem pode entrar ou sair, quem entrou, e em que bloco pisa. Serve para portais, zonas seguras, áreas VIP e plataformas especiais.

`regions.Attach` vai no `Setup`. As funções rodam na goroutine do mundo, e todos os campos além de `Box` são opcionais.

## Zona segura e área restrita

```go
func caixa(x1, z1, x2, z2 float64) world.AABB {
	return world.AABB{Min: protocol.Vec3{X: x1, Y: 0, Z: z1}, Max: protocol.Vec3{X: x2, Y: 256, Z: z2}}
}

type chaveSeguro struct{}

func zonas(set *regions.Set, w *server.World) {
	set.Add(w, regions.Region{
		Box:   caixa(-8, -8, 8, 8),
		Enter: func(p *server.Player) { p.SetValue(chaveSeguro{}, true); p.ActionBar(protocol.C("green", "Zona segura")) },
		Leave: func(p *server.Player) { p.SetValue(chaveSeguro{}, false) },
	})
	set.Add(w, regions.Region{
		Box: caixa(12, -4, 20, 4),
		CanEnter: func(p *server.Player) (bool, protocol.Text) {
			_, nivel := p.Experience()
			return nivel >= 10, protocol.C("red", "Precisa do nível 10")
		},
	})
}
```

`CanEnter` e `CanLeave` só barram quem anda; teleportes nunca são recusados.

## Plataformas

`Step` roda uma vez para cada bloco pisado dentro da região.

```go
func plataformaDeSalto(set *regions.Set, w *server.World) {
	set.Add(w, regions.Region{
		Box: caixa(-32, -32, 32, 32),
		Step: func(p *server.Player, bloco protocol.BlockPos) {
			if p.World().Block(bloco) == mcdata.State(data.BlockSlimeBlock) {
				p.SetVelocity(protocol.Vec3{Y: 1.2})
			}
		},
	})
}
```

`Add` devolve a função que remove a região.

## Juntando

```go
func setupRegioes(s *server.Server) error {
	w, err := s.NewWorld("spawn", world.NewFlat(32, 64))
	if err != nil {
		return err
	}
	set := regions.Attach(s)
	zonas(set, w)
	plataformaDeSalto(set, w)
	return nil
}
```
