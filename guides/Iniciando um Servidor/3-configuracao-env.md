# 3. Configuração por `.env`

`guilan/envfile` lê as opções do jogo de um arquivo. A ordem de prioridade é: variável de ambiente, arquivo, padrão do código.

```
# meujogo.env
ADDR=:25566
VAGAS=40
MANUTENCAO=false
DONOS=ana,beto
```

## Ler

O segundo argumento de `Load` é um prefixo para as variáveis de ambiente: com `MEUJOGO_`, `MEUJOGO_ADDR=:25570` vence o arquivo. Arquivo ausente vale como vazio.

```go
func lerConfig() (*envfile.Env, error) {
	return envfile.Load("meujogo.env", "MEUJOGO_", map[string]string{
		"ADDR":  ":25565",
		"VAGAS": "100",
	})
}
```

`String`, `Int`, `Bool` e `List` (separada por vírgulas) devolvem o zero do tipo quando o valor não serve. Cuidado: `VAGAS=abc` vira 0, que em `MaxPlayers` é **sem limite**.

Linhas começadas por `#` são comentários (não vale no fim de uma linha), e aspas em volta do valor são removidas.

## Usar

```go
func iniciarConfigurado() (*guilan.Host, error) {
	env, err := lerConfig()
	if err != nil {
		return nil, err
	}
	return guilan.Start(guilan.Config{
		Addr: env.String("ADDR"),
		Server: server.Options{
			MaxPlayers: func() int { return env.Int("VAGAS") },
			Refuse: func(nick string) string {
				if env.Bool("MANUTENCAO") && !slices.ContainsFunc(env.List("DONOS"), func(d string) bool { return strings.EqualFold(d, nick) }) {
					return "Em manutenção."
				}
				return ""
			},
		},
		Setup: setupConfiguracao,
	})
}

func setupConfiguracao(s *server.Server) error {
	_, err := s.NewWorld("spawn", world.NewFlat(16, 64))
	return err
}
```

O `.env` é lido uma vez, em `Load`: mudou o arquivo, reinicie. Não o versione se tiver senhas.
