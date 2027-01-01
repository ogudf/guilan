---
name: guilan-mapas-anvil
description: Carregar e salvar mapas prontos do Minecraft (pasta de mundo ou arquivos .mca, formato Anvil) em servidores Guilan. Use ao importar um mapa baixado ou construído no vanilla, quando o mapa carrega vazio ou com pedra no lugar de blocos, ou ao salvar o mundo em disco.
---

# Mapas `.mca`

```go
func setup(s *server.Server) error {
	modelo := carregar(s.Log(), "mapas/arena")
	w, err := s.NewWorld("arena", modelo.Clone())
	if err != nil {
		return err
	}
	w.Rules.Protected = true
	return nil
}

func carregar(log *slog.Logger, pasta string) *world.World {
	blocos, perdas, err := world.LoadMCA(pasta) // lê disco: só no Setup ou em Async
	if err != nil {
		log.Error("mapa não carregou, usando plano", "pasta", pasta, "err", err)
		return world.NewFlat(32, 64)
	}
	if perdas.Unknown > 0 || perdas.Clipped > 0 {
		log.Warn("mapa com perdas", "desconhecidos", perdas.UnknownNames, "fora_da_altura", perdas.Clipped)
	}
	blocos.Spawn = protocol.At(0.5, 65, 0.5) // opcional: o level.dat já traz um
	return blocos
}

func salvar(w *server.World) { // goroutine do mundo; a gravação é feita em outra
	w.SaveMCA("mapas/arena-copia", func(err error) {
		if err != nil {
			w.Server().Log().Error("salvar mundo", "err", err)
		}
	})
}
```

Sem precisar do relatório de perdas, `s.LoadWorld("arena", "mapas/arena")` faz tudo de uma vez e avisa no log.

## Caminhos

- Terminado em `.mca`: um único arquivo de região. Tudo precisa caber numa região de 512x512; um mapa centrado em 0,0 ocupa quatro, então use pasta.
- Qualquer outro: pasta de mundo com `region/` e `level.dat`. Na carga também serve a própria `region/`. Só o overworld é lido.

## O que se perde

| Item | O que acontece |
|---|---|
| y abaixo de 0 ou acima de 255 | descartado |
| superplano vanilla 1.18+ (y -64) | carrega **vazio** |
| entidades, quadros, armor stands | perdidos; recrie no código |
| conteúdo de baús, texto de placas, cabeças, estandartes | perdido; o bloco fica |
| biomas | viram planície |
| blocos de mods ou mais novos que o motor | viram **pedra** e são contados |
| mapas anteriores à 1.13 | recusados |

## Preparar um mapa

1. Mapa anterior à 1.13: abra no vanilla atual com "otimizar mundo" e salve.
2. Mapa com partes abaixo de y 0: suba a construção antes (WorldEdit ou Amulet) para caber em 0 a 255.
3. Copie só a pasta do mundo para `mapas/` do projeto.
4. Rode e leia o aviso de perdas no log.

## Cuidados ao salvar

- **Não grave por cima de um mundo vanilla que queira manter.** Entidades, baús e biomas se perdem. A `region/` anterior vira `region.old`, mas a segunda gravação apaga essa cópia.
- Não grave duas vezes ao mesmo tempo no mesmo caminho.
- `world.World.SaveMCA` bloqueia: use-o no `Setup` ou em `s.Async`, sobre um `Clone`.
- Os arquivos são gravados no formato da 1.21.4; versões mais novas convertem sozinhas.

Limites de tamanho e versões lidas: `guides/MCA.md` no módulo.
