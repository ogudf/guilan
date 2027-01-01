---
name: guilan-configuracao
description: Referência prática de guilan.Config, server.Options e arquivos .env (envfile). Use ao ligar ou desligar recursos do servidor, limitar vagas, ajustar distância de visão, modo manutenção ou ler configuração de arquivo e variável de ambiente.
---

# Configuração

```go
func lerConfig() (*envfile.Env, error) {
	// Prioridade: variável MEUJOGO_<NOME>, arquivo, padrão abaixo.
	return envfile.Load("meujogo.env", "MEUJOGO_", map[string]string{
		"ADDR":  ":25565",
		"VAGAS": "100",
	})
}

func configurar(env *envfile.Env, setup func(*server.Server) error) guilan.Config {
	return guilan.Config{
		Addr:  env.String("ADDR"),
		Setup: setup,
		Server: server.Options{
			ViewDistance: 8, // chunks
			MaxPlayers:   func() int { return env.Int("VAGAS") },
			IdleKick:     20 * time.Minute, // 0 = nunca
			Refuse: func(nick string) string { // motivo, ou "" para deixar entrar; não bloqueie
				if env.Bool("MANUTENCAO") && !slices.Contains(env.List("DONOS"), nick) {
					return "Em manutenção."
				}
				return ""
			},
		},
		Net: func() mcnet.Options { // lido a cada conexão e ping
			return mcnet.Options{MOTD: "[gold:Meu jogo]", MaxPlayers: env.Int("VAGAS")}
		},
		Containers: true,
		Drops:      true,
		AntiBot:    antibot.DefaultConfig,
		AntiCheat:  anticheat.DefaultConfig,
	}
}
```

`meujogo.env`:

```
ADDR=:25566
VAGAS=40
MANUTENCAO=false
DONOS=ana,beto
```

O arquivo é lido uma vez, em `Load`. Arquivo ausente vale como vazio. `Int` e `Bool` devolvem zero ou false quando o valor não serve, então valide o que for crítico. Não versione o `.env` se tiver senha.

## Campos de `guilan.Config`

| Campo | Padrão | Para quê |
|---|---|---|
| `Setup` | obrigatório | monta o jogo |
| `Containers` | desligado | baús, fornalhas, bancada, funis |
| `Drops` | desligado | itens no chão |
| `Accounts` | nil | login e skins, com PostgreSQL |
| `NickSkins` | desligado | skin do nick original, sem verificar nada |
| `AntiBot`, `AntiCheat` | nil | proteções; lidos a cada uso |
| `Movement`, `BreakTime`, `CheckBlocks` | nil | informar o anticheat |
| `Roles` | padrão | cargos e punições |
| `NoModeration`, `NoBuild` | false | tirar o que vem ligado. Sem `NoBuild`, jogadores comuns não quebram nem colocam blocos |
| `Build`, `OnBuild` | padrão | ajustar o `/build` |
| `Plugins`, `PluginDir` | nenhum, `plugins` | plugins compilados junto |
| `Group`, `Name`, `Links`, `Fallback` | nil | vários servidores |
| `ReusePort`, `TransferAddr` | desligado | atualizar sem queda |
| `Log` | `slog.Default()` | logger |

## Campos de `server.Options`

Ligam um recurso em **todos** os mundos: `Hunger`, `Redstone`, `Advancements`. Para um mundo só, use o campo de mesmo nome em `server.World`.

Outros: `HideSample` (sem nicks no ping), `ReservedNames` (nicks proibidos), `PackTimeout`.

## Armadilhas

- `mcnet.Options.MaxPlayers` só é **exibido**. Quem barra é `server.Options.MaxPlayers`.
- `h.Drops`, `h.Containers`, `h.Guard` e `h.Build` são nil se desligados, e **só existem depois de `Setup` voltar**. Para usá-los ao montar o jogo, faça-o depois do `Start` com `w.Post`, ou num plugin (`c.Drops`, `c.Containers`).
- Funções como `Net` e `MaxPlayers` rodam em goroutines de conexão. Valores que mudam pedem `atomic` ou mutex.
