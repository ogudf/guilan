---
name: guilan-anticheat
description: Anticheat do motor Guilan (voo, velocidade, alcance, killaura, autoclicker, quebra rápida) e como avisá-lo de poderes do jogo. Use ao ligar proteção contra hacks, corrigir puxões para trás (rubberband) em jogadores honestos ou agir sobre alertas.
---

# Anticheat

```go
type chaveTurbo struct{} // marcada pelo jogo em quem usa a bota de velocidade

func configurar(c *guilan.Config) {
	c.AntiCheat = func() anticheat.Config {
		cfg := anticheat.DefaultConfig()
		cfg.MaxCPS = 18
		return cfg
	}
	// O que o jogo permite e o motor não tem como saber.
	c.Movement = func(p *server.Player) (anticheat.Movement, bool) {
		if p.Value(chaveTurbo{}) != true {
			return anticheat.Movement{}, false // padrão
		}
		return anticheat.Movement{Flying: p.CanFly(), SpeedFactor: 1.6}, true
	}
	// Quebra instantânea no mundo criativo.
	c.CheckBlocks = func(w *server.World) bool { return w.Name() != "guilan:criativo" }
	// Roda a cada alerta: não bloqueie.
	c.OnViolation = func(p *server.Player, v anticheat.Violation) {
		slog.Warn("suspeito", "nick", p.Name(), "checagem", v.Check.String(), "nivel", v.Level, "detalhe", v.Detail)
	}
}
```

## O que já é considerado sozinho

`SetFlight`, `SetVelocity`, `Teleport`, modo de jogo e os efeitos dados por `AddEffect` (velocidade, lentidão, pulo, queda lenta, levitação). **Não** precisa informar nada sobre eles.

## Quando informar

| O jogo faz | Informe |
|---|---|
| velocidade por atributo ou pacote cru | `Movement.SpeedFactor` |
| voo próprio | prefira `SetFlight`; senão `Movement.Flying` |
| planar, impulso de foguete | `Gliding`, `Boosting` |
| ferramenta que quebra mais rápido | `Config.BreakTime` |
| entidade controlada só por pacotes | `Config.Target` |
| inventário mantido pelo jogo | `Config.Resync` |

Ao devolver `true` em `Movement`, você responde por **todos** os campos: preencha também `Flying` e os efeitos ativos.

## Jogador honesto sendo puxado de volta

1. Veja em `OnViolation` qual checagem dispara.
2. Você move alguém por pacote? Use `Teleport` ou `SetVelocity`.
3. O bloco é falso (`SetFakeBlock`, `BlockChange` cru)? O servidor não o conhece: use `SetBlock`.
4. Servidor com TPS baixo gera falso positivo: veja `guilan-monitoramento`.
5. Só então afrouxe um limite, um de cada vez.

## Cuidados

- Não bana automaticamente por um alerta isolado: acumule e mande a equipe olhar.
- `DefaultConfig` já tolera lag. Apertar os limites pune conexão ruim.
- Ligue-o desde o começo: descobrir conflitos com as habilidades do jogo no dia da abertura é pior.
- Teste seus poderes com um cliente real e o anticheat ligado: bots de teste não simulam física.
