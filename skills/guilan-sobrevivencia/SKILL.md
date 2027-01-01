---
name: guilan-sobrevivencia
description: Ligar um servidor de sobrevivência (survival) em Guilan e saber o que do vanilla não existe no motor. Use quando pedirem survival, SMP ou um servidor parecido com o vanilla, com mapa salvo, proteção de terreno e baús.
---

# Sobrevivência

**Avalie antes de prometer.** O Guilan é para minigames. Não há: geração de terreno, biomas, Nether e End com portais, nascimento de monstros, IA vanilla, reprodução, crescimento de plantações, água e lava que escorrem, altura fora de 0 a 255 nem baús salvos. Para um SMP igual ao vanilla, recomende Paper ou Fabric. Para uma sobrevivência temática, num mapa pronto, o motor serve.

```go
const pasta = "dados/mundo"

func iniciar(addr string) (*guilan.Host, error) {
	return guilan.Start(guilan.Config{
		Addr:       addr,
		Setup:      setup,
		Containers: true,
		Drops:      true,
		// Sem isto, o /build impede jogadores comuns de quebrar blocos.
		NoBuild: true,
		Server:  server.Options{Hunger: true, Redstone: true, Advancements: true},
	})
}

func setup(s *server.Server) error {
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

## Salvar ao desligar

`SaveMCA` do mundo é assíncrono: espere o `done` **antes** de `h.Stop`.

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

| Falta | Skill |
|---|---|
| inventário e posição dos jogadores | `guilan-salvar-dados`, `guilan-itens` |
| conteúdo dos baús | `containers.Manager.Slots` e `items.Save` |
| monstros | `guilan-mobs` |
| largar itens ao morrer | `soltarTudo` em `guilan-baus-drops` |
| `/home`, `/tpa`, terrenos | `guilan-comandos`, `guilan-regioes` |
| quem é quem | `guilan-contas` (essencial: sem isso, roubam casas pelo nick) |

Nunca aponte `pasta` para um mundo vanilla original: trabalhe numa cópia (`guilan-mapas-anvil`).
