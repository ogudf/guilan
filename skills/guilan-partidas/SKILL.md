---
name: guilan-partidas
description: Ciclo de uma partida no motor Guilan, com espera, contagem regressiva, jogo, fim e reinício, como máquina de estados num timer. Use ao criar qualquer minigame com rodadas, eliminação, vencedor ou tempo limite.
---

# Partida com fases

Uma partida é um mundo com uma máquina de estados andando uma vez por segundo. Tudo roda na goroutine do mundo, **sem mutex**.

```go
type fase int

const (
	esperando fase = iota
	contando
	jogando
	terminando
)

const minimo = 2

type partida struct {
	w        *server.World
	c        *combat.Manager
	fase     fase
	segundos int
}

func (m *partida) tick() { // uma vez por segundo
	switch m.fase {
	case esperando:
		m.aviso("yellow", fmt.Sprintf("Esperando jogadores (%d/%d)", len(m.w.Players()), minimo))
		if len(m.w.Players()) >= minimo {
			m.mudar(contando, 10)
		}
	case contando:
		if len(m.w.Players()) < minimo {
			m.mudar(esperando, 0)
			return
		}
		m.aviso("green", "Começa em "+strconv.Itoa(m.segundos))
		if m.acabou() {
			m.comecar()
		}
	case jogando:
		m.aviso("red", format.Clock(time.Duration(m.segundos)*time.Second))
		if m.acabou() || len(m.vivos()) <= 1 {
			m.terminar()
		}
	case terminando:
		if m.acabou() {
			m.limpar()
		}
	}
}

func (m *partida) mudar(f fase, segundos int) { m.fase, m.segundos = f, segundos }

func (m *partida) acabou() bool { m.segundos--; return m.segundos < 0 }

func (m *partida) aviso(cor, txt string) {
	for _, p := range m.w.Players() {
		p.ActionBar(protocol.C(cor, txt))
	}
}

func (m *partida) vivos() (out []*server.Player) {
	for _, p := range m.w.Players() {
		if p.GameMode() == protocol.Survival {
			out = append(out, p)
		}
	}
	return out
}

func (m *partida) comecar() {
	for _, p := range m.w.Players() {
		p.SetGameMode(protocol.Survival)
		p.SetHealth(p.MaxHealth())
		p.ClearEffects()
		p.Inventory().Clear()
		p.Inventory().Set(server.SlotHotbar, protocol.Stack(mcdata.ItemID(data.ItemWoodenSword), 1))
		p.Title(protocol.C("green", "Valendo!"), protocol.T(""), 0, 30, 10)
	}
	m.mudar(jogando, 180)
}

func (m *partida) morreu(p *server.Player) {
	p.SetHealth(p.MaxHealth())
	p.Inventory().Clear()
	m.c.Reset(p.Entity)
	p.SetGameMode(protocol.Spectator)
	p.Teleport(nil, m.w.Blocks.Spawn)
	m.w.Message(protocol.C("gray", p.Name()+" foi eliminado."))
}

func (m *partida) terminar() {
	texto := "Empate"
	if v := m.vivos(); len(v) == 1 {
		texto = v[0].Name() + " venceu!"
	}
	for _, p := range m.w.Players() {
		p.Title(protocol.C("gold", texto), protocol.T(""), 10, 60, 20)
	}
	m.mudar(terminando, 5)
}

func (m *partida) limpar() {
	for _, e := range m.w.Entities() { // itens e projéteis que sobraram
		if e.Player() == nil {
			e.Remove()
		}
	}
	for _, p := range m.w.Players() {
		m.receber(p)
		p.Teleport(nil, m.w.Blocks.Spawn)
	}
	m.mudar(esperando, 0)
}

// Estado de quem espera. Quem chega com o jogo em andamento só assiste.
func (m *partida) receber(p *server.Player) {
	p.Inventory().Clear()
	p.ClearEffects()
	p.SetHealth(p.MaxHealth())
	if m.fase == jogando {
		p.SetGameMode(protocol.Spectator)
	} else {
		p.SetGameMode(protocol.Adventure)
	}
}

func setup(s *server.Server) error {
	w, err := s.NewWorld("arena", world.NewFlat(24, 64))
	if err != nil {
		return err
	}
	tablist.Attach(s, tablist.Options{})
	m := &partida{w: w}
	m.c = combat.Attach(s, combat.Options{
		CanHurt: func(_, _ *server.Entity) bool { return m.fase == jogando },
		Died: func(v *server.Entity, _ *server.Player, _ map[protocol.UUID]float64) {
			if p := v.Player(); p != nil {
				m.morreu(p)
			}
		},
	})
	w.Rules.OnVoid = func(p *server.Player) {
		if m.fase == jogando && p.GameMode() == protocol.Survival {
			m.morreu(p)
			return
		}
		p.Teleport(nil, w.Blocks.Spawn)
	}
	s.Hooks.EnterWorld.Add(server.Pass2(func(p *server.Player, para *server.World) {
		if para == w {
			m.receber(p)
		}
	}))
	w.Every(server.TickRate, m.tick)
	return nil
}
```

## Pontos que costumam falhar

- **Quem sai no meio**: `vivos()` conta o mundo atual, então a saída já conta como eliminação.
- **Quem entra no meio**: `receber` decide. Sem isso, ele chega com o modo e os itens de antes.
- **Mapa destruído**: se blocos mudam, abra um mundo novo por rodada (`modelo.Clone()`) e remova o antigo, em vez de limpar.
- **Cliente 1.7**: espectador aparece como aventura. Impeça que ele atrapalhe com `CanHurt` e `Hooks.Use`.

## Várias partidas ao mesmo tempo

Uma `*partida` por mundo. Os hooks são do servidor inteiro: registre-os **uma vez** e ache a partida por `w.Value.(*partida)`. Registrar hooks a cada partida vaza memória. Para abrir e fechar salas sozinho, `guilan-salas`.
