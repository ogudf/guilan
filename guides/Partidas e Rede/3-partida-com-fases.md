# 3. Partida com fases

Uma partida é um mundo com uma máquina de estados andando num timer. Como o timer é do mundo, nada precisa de mutex.

## Estados

```go
type fase int

const (
	esperando fase = iota
	contando
	jogando
	fimDeJogo
)

type partida struct {
	w        *server.World
	fase     fase
	segundos int
}
```

## Um passo por segundo

```go
func (m *partida) tick() {
	n := len(m.w.Players())
	switch m.fase {
	case esperando:
		if n >= 2 {
			m.mudar(contando, 10)
		}
	case contando:
		if n < 2 {
			m.mudar(esperando, 0)
			return
		}
		m.avisar("Começa em " + strconv.Itoa(m.segundos))
		if m.passou() {
			m.comecar()
		}
	case jogando:
		if m.vivos() <= 1 || m.passou() {
			m.mudar(fimDeJogo, 5)
		}
	case fimDeJogo:
		if m.passou() {
			for _, p := range m.w.Players() {
				p.SetGameMode(protocol.Adventure)
				p.Inventory().Clear()
				p.Teleport(nil, m.w.Blocks.Spawn)
			}
			m.mudar(esperando, 0)
		}
	}
}

func (m *partida) mudar(f fase, segundos int) { m.fase, m.segundos = f, segundos }

func (m *partida) passou() bool { m.segundos--; return m.segundos <= 0 }

func (m *partida) avisar(txt string) {
	for _, p := range m.w.Players() {
		p.ActionBar(protocol.C("yellow", txt))
	}
}

func (m *partida) comecar() {
	for _, p := range m.w.Players() {
		p.SetGameMode(protocol.Survival)
		p.SetHealth(p.MaxHealth())
		p.Inventory().Set(server.SlotHotbar, protocol.Stack(mcdata.ItemID(data.ItemWoodenSword), 1))
	}
	m.mudar(jogando, 180)
}

func (m *partida) vivos() (n int) {
	for _, p := range m.w.Players() {
		if p.GameMode() == protocol.Survival {
			n++
		}
	}
	return n
}
```

Quem morre vira espectador (`p.SetGameMode(protocol.Spectator)`, no `Died` do [combate pronto](../Gameplay/4-combate-pronto.md)). Quem entra no meio da partida já chega em `Adventure` e não conta como vivo.

Se alguém sai, `vivos()` já o desconta no segundo seguinte. Um jogo inteiro, com salas e placar: [Minigame completo](5-minigame-completo.md).

## Juntando

Para várias partidas ao mesmo tempo, crie uma por sala em `rooms.Options.New` ([Salas](1-salas-times-moderacao.md)).

```go
func setupFases(s *server.Server) error {
	w, err := s.NewWorld("arena", world.NewFlat(24, 64))
	if err != nil {
		return err
	}
	tablist.Attach(s, tablist.Options{})
	m := &partida{w: w}
	w.Every(server.TickRate, m.tick)
	return nil
}
```
