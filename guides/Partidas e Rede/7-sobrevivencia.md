# 7. Sobrevivência

**Avalie antes.** O motor é para minigames. Não há geração de terreno, biomas, Nether e End com portais, nascimento de monstros, plantações que crescem, água e lava que escorrem, altura fora de 0 a 255 nem baús salvos. Para um servidor igual ao vanilla, use Paper ou Fabric. Para uma sobrevivência temática, num mapa pronto, serve.

```go
const pasta = "dados/mundo"

func iniciarSobrevivencia(addr string) (*guilan.Host, error) {
	return guilan.Start(guilan.Config{
		Addr:       addr,
		Setup:      setupSobrevivencia,
		Containers: true,
		Drops:      true,
		// Sem isto, o /build impede jogadores comuns de quebrar blocos.
		NoBuild: true,
		Server:  server.Options{Hunger: true, Redstone: true, Advancements: true},
	})
}

func setupSobrevivencia(s *server.Server) error {
	blocos, _, err := world.LoadMCA(pasta)
	if err != nil { // primeira vez
		s.Log().Warn("mapa não carregou, criando um plano", "err", err)
		blocos = world.NewFlat(128, 64)
	}
	w, err := s.NewWorld("mundo", blocos)
	if err != nil {
		return err
	}
	w.Rules.DayCycle = true
	w.Rules.WeatherCycle = true
	tablist.Attach(s, tablist.Options{})
	s.Hooks.PreJoin.Add(server.Pass(func(e *server.JoinEvent) { e.GameMode = protocol.Survival }))
	s.Hooks.Item.Add(server.Pass(func(e *server.ItemEvent) { // permite largar itens
		if e.Status == protocol.DropItem || e.Status == protocol.DropStack {
			e.Cancelled = false
		}
	}))
	combat.Attach(s, combat.Options{FallDamage: true, BlockDamage: true, Wear: true,
		Died: func(v *server.Entity, _ *server.Player, _ map[protocol.UUID]float64) {
			if p := v.Player(); p != nil {
				p.SetHealth(p.MaxHealth())
				p.Teleport(nil, w.Blocks.Spawn)
			}
		}})
	w.Every(5*60*server.TickRate, func() { salvar(w) })
	protegerSpawn(s, w, 16)
	return nil
}

func salvar(w *server.World) { // goroutine do mundo; grava em outra
	w.SaveMCA(pasta, func(err error) {
		if err != nil {
			w.Server().Log().Error("salvar mundo", "err", err)
		}
	})
}

func protegerSpawn(s *server.Server, w *server.World, raio int32) {
	dentro := func(b protocol.BlockPos) bool { return max(b.X, -b.X) <= raio && max(b.Z, -b.Z) <= raio }
	s.Hooks.Dig.Add(func(e *server.DigEvent) bool {
		return e.Player.World() != w || e.Player.Op() || !dentro(e.Pos)
	})
	s.Hooks.Place.Add(func(e *server.PlaceEvent) bool {
		return e.Player.World() != w || e.Player.Op() || !dentro(e.Pos)
	})
}
```

Se `pasta` existe mas não carrega, este exemplo cria um mundo plano **e o grava por cima** no primeiro salvamento. Trabalhe numa cópia e leia o log.

## Salvar ao desligar

`w.SaveMCA` grava em outra goroutine: espere terminar **antes** de `h.Stop`.

```go
func salvarEParar(h *guilan.Host) { // fora de goroutine de mundo
	pronto := make(chan error, 1)
	w := h.Server.DefaultWorld()
	if w.Post(func() {
		if !w.SaveMCA(pasta, func(err error) { pronto <- err }) {
			pronto <- errors.New("não foi possível salvar")
		}
	}) {
		select {
		case err := <-pronto:
			if err != nil {
				slog.Error("salvar", "err", err)
			}
		case <-time.After(30 * time.Second):
			slog.Error("salvar demorou demais")
		}
	}
	h.Stop(protocol.T("Reiniciando."), 5*time.Second)
}
```

## O que falta fazer você mesmo

| Falta | Onde começar |
|---|---|
| inventário e posição dos jogadores | [Salvando dados](../Contas%20e%20Seguran%C3%A7a/2-salvando-dados.md), com `items.Save` |
| conteúdo dos baús | `h.Containers.Slots` e `items.Save` |
| monstros | [Comportamento de mobs](../Gameplay/5-comportamento-de-mobs.md) |
| `/home`, `/tpa`, terrenos | [Comandos](../Jogadores%20e%20Intera%C3%A7%C3%A3o/2-comandos-e-eventos.md) e [Regiões](../Mundos%20e%20Constru%C3%A7%C3%A3o/3-regioes.md) |
| saber quem é quem | [Contas](../Contas%20e%20Seguran%C3%A7a/1-contas-e-protecao.md): sem isso, qualquer um entra com o nick do outro |
