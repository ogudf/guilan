---
name: guilan-regioes
description: Áreas com regras num servidor Guilan (pacote regions), como zona segura, portal, área VIP, plataforma de salto, captura de ponto e limite da arena. Use em vez de checar coordenadas em Hooks.Move e para tratar queda no vazio.
---

# Regiões

```go
func caixa(x1, z1, x2, z2 float64) world.AABB {
	return world.AABB{Min: protocol.Vec3{X: x1, Y: 0, Z: z1}, Max: protocol.Vec3{X: x2, Y: 256, Z: z2}}
}

type chaveSeguro struct{}

func setup(s *server.Server) error {
	w, err := s.NewWorld("spawn", world.NewFlat(32, 64))
	if err != nil {
		return err
	}
	arena, err := s.NewWorld("arena", world.NewFlat(24, 64))
	if err != nil {
		return err
	}
	set := regions.Attach(s)

	// Zona segura. O combate consulta a marca em CanHurt.
	set.Add(w, regions.Region{
		Box: caixa(-8, -8, 8, 8),
		Enter: func(p *server.Player) {
			p.SetValue(chaveSeguro{}, true)
			p.ActionBar(protocol.C("green", "Zona segura"))
		},
		Leave: func(p *server.Player) { p.SetValue(chaveSeguro{}, false) },
	})
	// Portal.
	set.Add(w, regions.Region{
		Box:   caixa(-2, 20, 2, 22),
		Enter: func(p *server.Player) { p.Teleport(arena, arena.Blocks.Spawn) },
	})
	// Área com requisito.
	set.Add(w, regions.Region{
		Box: caixa(12, -4, 20, 4),
		CanEnter: func(p *server.Player) (bool, protocol.Text) {
			_, nivel := p.Experience()
			return nivel >= 10, protocol.C("red", "Precisa do nível 10")
		},
	})
	// Plataforma de salto: Step roda uma vez por bloco pisado.
	w.Blocks.SetBlock(protocol.BlockPos{X: -12, Y: 64, Z: 0}, mcdata.State(data.BlockSlimeBlock))
	set.Add(w, regions.Region{
		Box: caixa(-32, -32, 32, 32),
		Step: func(p *server.Player, b protocol.BlockPos) {
			if p.World().Block(b) == mcdata.State(data.BlockSlimeBlock) {
				p.SetVelocity(protocol.Vec3{Y: 1.2})
			}
		},
	})
	// Ninguém sai da arena andando.
	set.Add(arena, regions.Region{
		Box:      caixa(-20, -20, 20, 20),
		CanLeave: func(*server.Player) (bool, protocol.Text) { return false, protocol.C("red", "Fim da arena") },
	})
	// Queda no vazio: sem OnVoid, volta ao spawn do mundo.
	arena.Rules.Void = 50
	arena.Rules.OnVoid = func(p *server.Player) { p.Teleport(w, w.Blocks.Spawn) }
	return nil
}
```

`Add` devolve a função que remove a região. Os campos além de `Box` são opcionais e rodam na goroutine do mundo.

## Capturar um ponto

Conte dentro de um timer em vez de somar entradas e saídas:

```go
func dominando(w *server.World, area regions.Region) int { // goroutine do mundo
	n := 0
	for _, p := range w.Players() {
		if p.GameMode() != protocol.Spectator && area.Contains(p.Location().Vec3) {
			n++
		}
	}
	return n
}
```

## Armadilhas

- `CanEnter` e `CanLeave` só barram quem **anda**. Teleportes passam: confira a regra também no comando que teleporta.
- Um mundo removido leva as regiões dele. Num mundo por partida, adicione-as ao criar cada um.
- Regiões não impedem quebrar blocos: use `w.Rules.Protected` ou `Hooks.Dig` com `area.Contains`.
- Um portal que leva para dentro de outro portal cria um vaivém: deixe o destino fora da caixa.
