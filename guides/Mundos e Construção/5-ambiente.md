# 5. Ambiente: hora, clima, luz e regras

O sol e o clima vêm **parados**: meio-dia, sem chuva. Cada mundo ajusta o seu em `World.Rules`.

```go
func setupAmbiente(s *server.Server) error {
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

| Campo | Ligado faz | Zero significa |
|---|---|---|
| `Protected` | ninguém quebra nem coloca, nem em criativo | conforme o modo de jogo |
| `Void` | altura em que se cai do mundo | y -64 |
| `OnVoid` | decide o que acontece com quem caiu | volta ao spawn do mundo |
| `Regen` | meio coração a cada `Regen` ticks | sem regeneração por tempo |
| `DayCycle`, `WeatherCycle` | o sol anda, o tempo muda | parados |
| `FullBright` | tudo claro | luz calculada pelos blocos |
| `NoNaturalRegen`, `Starvation` | regras da [fome](../Gameplay/7-efeitos-e-fome.md#fome) | as do jogo |

`SetTime` aceita de 0 a 23999: `server.Sunrise`, `Noon`, `Sunset` e `Midnight` são constantes. `w.Time()`, `w.Day()` e `w.Weather()` leem o estado.

## Cuidados

- Ajuste `Rules` no `Setup` ou na goroutine do mundo. `FullBright` não muda chunks já enviados: ligue antes de alguém chegar.
- Sem duração, `SetWeather` fica até o ciclo virar, ou para sempre se ele estiver desligado.
- `Strike` é só visual: não queima nem fere. O dano é seu (`Hurt`, no [combate pronto](../Gameplay/4-combate-pronto.md)).
- Mundos `Manual` não recebem hora, clima nem luz.
