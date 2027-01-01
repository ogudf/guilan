---
name: guilan-minigame-completo
description: Exemplo inteiro e executável de minigame em Guilan (duelo de sumô em salas) que junta salas, partida, placar, sons e itens. Use como base ao criar um minigame do zero ou para ver como as peças se encaixam.
---

# Minigame completo: sumô em salas

Dois por sala, melhor de três, sem dano: perde quem cai. Cole como `jogo.go` ao lado do `main.go` de `guilan-comecar`.

```go
const paraVencer = 2

type duelo struct { // tudo na goroutine do mundo da sala
	w       *server.World
	rodando bool
	espera  int
	pontos  map[protocol.UUID]int
}

// Um duelo por mundo, em w.Value.
func dueloDe(w *server.World) *duelo {
	d, _ := w.Value.(*duelo)
	return d
}

func plataforma() *world.World {
	w := world.New()
	for x := int32(-5); x <= 5; x++ {
		for z := int32(-5); z <= 5; z++ {
			if x*x+z*z <= 27 {
				w.SetBlock(protocol.BlockPos{X: x, Y: 100, Z: z}, mcdata.State(data.BlockQuartzBlock))
			}
		}
	}
	w.Spawn = protocol.At(0.5, 101, 0.5)
	return w
}

func setup(s *server.Server) error {
	modelo := plataforma()
	_, err := rooms.Attach(s, rooms.Options{Capacity: 2, New: func(id int) (*server.World, error) {
		w, err := s.NewWorld("sumo"+strconv.Itoa(id), modelo.Clone())
		if err != nil {
			return nil, err
		}
		w.Post(func() {
			d := &duelo{w: w, pontos: map[protocol.UUID]int{}}
			w.Value = d
			w.Rules.Protected = true
			w.Rules.FullBright = true
			w.Rules.Void = 90
			w.Rules.OnVoid = d.caiu
			w.Every(server.TickRate, d.tick)
		})
		return w, nil
	}})
	if err != nil {
		return err
	}
	// Hooks uma vez só, valendo para todas as salas.
	s.Hooks.Attack.Add(server.Pass(empurrar))
	s.Hooks.EnterWorld.Add(server.Pass2(func(p *server.Player, w *server.World) {
		if d := dueloDe(w); d != nil {
			p.SetGameMode(protocol.Adventure)
			p.Inventory().Clear()
			d.pontos[p.ID()] = 0
		}
	}))
	s.Hooks.LeaveWorld.Add(server.Pass2(func(p *server.Player, w *server.World) {
		if d := dueloDe(w); d != nil {
			sidebar.Hide(p, "sumo")
			clear(d.pontos) // o adversário saiu: zera
			d.rodando = false
		}
	}))
	return nil
}

func (d *duelo) tick() {
	ps := d.w.Players()
	for _, p := range ps {
		d.placar(p, ps)
	}
	if d.rodando {
		return
	}
	if len(ps) < 2 {
		d.espera = 5
		for _, p := range ps {
			p.ActionBar(protocol.C("yellow", "Esperando um adversário"))
		}
		return
	}
	if d.espera > 0 {
		for _, p := range ps {
			p.Title(protocol.C("gold", strconv.Itoa(d.espera)), protocol.T(""), 0, 20, 0)
			p.PlaySound(data.SoundBlockNoteBlockPling, p.Location().Vec3, 1, 1)
		}
		d.espera--
		return
	}
	d.rodando = true
	for i, p := range ps {
		x := float64(i*6) - 2.5 // um de cada lado, frente a frente
		loc := protocol.At(x, 101, 0.5)
		loc.Yaw = float32(90 * (2*i - 1)) // -90 olha para +x; 90 para -x
		p.SetVelocity(protocol.Vec3{})
		p.Teleport(nil, loc)
		p.Title(protocol.C("green", "Já!"), protocol.T(""), 0, 20, 10)
	}
}

func empurrar(e *server.InteractEvent) {
	alvo := e.Target.Player()
	d := dueloDe(e.Player.World())
	if d == nil || !d.rodando || alvo == nil || e.Cancelled || e.Sweep || !alvo.Cooldown("golpe", 10) {
		return
	}
	v := e.Player.Location().Direction()
	v.Y = 0
	v = v.Normalize().Mul(0.55)
	v.Y = 0.36
	alvo.SetVelocity(v)
	d.w.Broadcast(&protocol.Animation{EntityID: alvo.EntityID(), Kind: 1})
	d.w.Sound(data.SoundEntityPlayerAttackKnockback, alvo.Location().Vec3, 1, 1)
}

func (d *duelo) caiu(p *server.Player) {
	p.SetVelocity(protocol.Vec3{})
	p.Teleport(nil, d.w.Blocks.Spawn)
	if !d.rodando {
		return
	}
	d.rodando, d.espera = false, 3
	for _, o := range d.w.Players() {
		if o == p {
			continue
		}
		d.pontos[o.ID()]++
		if d.pontos[o.ID()] < paraVencer {
			d.w.Message(protocol.C("yellow", o.Name()+" marcou."))
			continue
		}
		d.w.Message(protocol.C("gold", o.Name()+" venceu o duelo!"))
		clear(d.pontos)
		d.espera = 8
	}
}

func (d *duelo) placar(p *server.Player, ps []*server.Player) {
	linhas := []protocol.Text{protocol.T("")}
	for _, o := range ps {
		linhas = append(linhas, protocol.Join(protocol.T(o.Name()+": "), protocol.C("green", strconv.Itoa(d.pontos[o.ID()]))))
	}
	sidebar.Show(p, "sumo", protocol.C("gold", "SUMÔ"), linhas)
}
```

## O que observar

- **Estado por mundo** em `w.Value`: sem mutex e sem mapa global.
- **Hooks registrados uma vez**, achando o duelo pelo mundo.
- **Configuração em `w.Post`** dentro de `rooms.Options.New`.
- Os blocos já vêm travados para jogadores. Num jogo que constrói, `Config.NoBuild: true` (`guilan-construcao`).
- Sem `combat`: sumô não tem dano. Um jogo com vida usaria `guilan-combate`.
- Sem `tablist`: `rooms` cuida disso.

## Próximos passos

1. Testes com dois bots: entrar, esperar a contagem, cair, conferir o placar (`guilan-testes`).
2. Mapa construído (`guilan-mapas-anvil`) no lugar de `plataforma()`.
3. Vitórias salvas (`guilan-salvar-dados`) e ranking (`guilan-hologramas-rankings`).
4. Antes de abrir ao público: `guilan-producao`.
