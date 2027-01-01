---
name: guilan-atualizar-motor
description: Atualizar a versão do módulo Guilan num projeto existente e corrigir o que mudou de comportamento. Use ao rodar go get -u do motor, quando o código deixa de compilar depois de atualizar ou quando exemplos antigos usam append em Hooks.
---

# Atualizar o motor

A API ainda é 0.0.x: qualquer versão pode mudar nomes e comportamento.

1. Veja a versão atual e as disponíveis:

```sh
go list -m github.com/ogudf/guilan
go list -m -versions github.com/ogudf/guilan
```

2. Confirme que os testes passam **antes** e que há um commit limpo.
3. Atualize:

```sh
go get github.com/ogudf/guilan@latest && go mod tidy
```

4. Leia **Mudanças de comportamento** de cada versão entre a antiga e a nova:

```sh
less "$(go list -m -f '{{.Dir}}' github.com/ogudf/guilan)/CHANGELOG.md"
```

5. Rode `go vet ./... && go test -race ./...` e entre com um cliente real. Mudança de padrão **compila sem erro**: só o changelog e o teste mostram.
6. Atualize também estas skills, se as copiou do módulo.

## Mudanças que mais quebram

| A partir de | Antes | Agora |
|---|---|---|
| v0.0.8 | `s.Hooks.X = append(s.Hooks.X, fn)` | `s.Hooks.X.Add(fn)`; `fn` devolve `bool` (`server.Pass` adapta) |
| v0.0.8 | prioridade baixa roda primeiro | a **alta** primeiro; empate: o último registrado |
| v0.0.8 | `plugin.Monitor` | não existe |
| v0.0.8 | `OnClick` devolve `true` = tratado | `false` = tratado |
| v0.0.8 | `AddEffect` só visual | o servidor aplica: retire o seu veneno ou cura manual |
| v0.0.8 | dia e clima andavam | parados: ligue em `Rules.DayCycle` e `WeatherCycle` |
| v0.0.8 | `NoDayCycle`, `NoWeatherCycle`, `NoLocatorBar` | `DayCycle`, `WeatherCycle`, `LocatorBar` |
| v0.0.9 | clientes a partir da 1.9 | a partir da **1.7.2**: confira `p.Protocol()` se depende de algo mais novo |

Exemplo da migração de hooks:

```go
func migrado(s *server.Server) {
	// Antes: s.Hooks.Join = append(s.Hooks.Join, func(p *server.Player) { ... })
	s.Hooks.Join.Add(server.Pass(func(p *server.Player) {
		p.Message(protocol.T("Bem-vindo!"))
	}))
}
```

## Cuidados

- IDs numéricos de bloco e item mudam entre versões. Dados gravados por nome (`items.Save`, `mcdata.Spec`) sobrevivem; por número, não.
- Não pule versões sem ler o que houve entre elas.
- Em produção: faça backup do banco e ensaie a troca (`guilan-atualizar-sem-queda`).
- Voltar atrás: `go get github.com/ogudf/guilan@v0.0.8`, com a versão que você usava.
