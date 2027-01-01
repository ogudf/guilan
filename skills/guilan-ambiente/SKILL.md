---
name: guilan-ambiente
description: Hora do dia, clima, raios, iluminação e regras por mundo (World.Rules) no motor Guilan. Use ao fixar dia ou noite, ligar chuva e tempestade, clarear um mapa escuro, proteger o mundo, mudar a altura do vazio ou a regeneração.
---

# Ambiente do mundo

O sol e o clima vêm **parados**: meio-dia, sem chuva. Cada mundo ajusta o seu.

```go
func setup(s *server.Server) error {
	lobby, err := s.NewWorld("lobby", world.NewFlat(32, 64))
	if err != nil {
		return err
	}
	lobby.Rules.Protected = true  // ninguém quebra nem coloca
	lobby.Rules.FullBright = true // tudo claro, sem calcular luz
	lobby.SetTime(server.Midnight)

	arena, err := s.NewWorld("arena", world.NewFlat(32, 64))
	if err != nil {
		return err
	}
	arena.Rules.DayCycle = true     // o sol anda: dia de 20 minutos
	arena.Rules.WeatherCycle = true // o tempo muda sozinho
	arena.Rules.Void = 30           // altura em que se cai no vazio (0 = -64)
	arena.Rules.Regen = 40          // meio coração a cada 2 s

	s.Commands.Register(server.Command{Name: "tempestade", OpOnly: true, PlayerOnly: true, Run: func(c *server.CommandContext) {
		w := c.Player.World()
		w.SetWeather(server.Thunder, 60*server.TickRate) // um minuto e depois limpa
		w.Strike(c.Player.Location().Vec3)               // raio só visual
	}})
	return nil
}
```

## `World.Rules`

| Campo | Zero significa |
|---|---|
| `Protected` | pode quebrar e colocar (conforme o modo de jogo) |
| `Void` | vazio em y -64 |
| `OnVoid` | quem cai volta ao spawn do mundo |
| `Regen` | sem regeneração por tempo |
| `DayCycle`, `WeatherCycle` | parados |
| `FullBright` | luz calculada pelos blocos |
| `NoNaturalRegen`, `Starvation` | regras normais da fome, quando ela está ligada |

`SetTime` aceita de 0 a 23999: `server.Sunrise`, `Noon`, `Sunset`, `Midnight`. `w.Time()`, `w.Day()` e `w.Weather()` leem o estado.

## Cuidados

- Ajuste `Rules` no `Setup` ou na goroutine do mundo. `FullBright` não muda chunks já enviados, então ligue antes de alguém chegar.
- Sem duração, `SetWeather` fica até o ciclo virar, ou para sempre se o ciclo estiver desligado.
- Raios não queimam nem ferem: aplique o dano você (`guilan-combate`, `Hurt`).
- Num mapa fechado ou subterrâneo escuro demais, `FullBright` é a saída mais simples.
- Mundos `Manual` não recebem hora, clima nem luz.
- Só para um jogador: `p.Send(&protocol.TimeUpdate{Time: -18000})` mostra noite parada a ele.
