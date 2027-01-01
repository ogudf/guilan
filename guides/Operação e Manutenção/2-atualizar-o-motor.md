# 2. Atualizar o motor

A API ainda é 0.x.x: qualquer versão pode mudar nomes e comportamento.

1. Confirme que os testes passam **antes** e que há um commit limpo.
2. Atualize:

```sh
go list -m github.com/ogudf/guilan            # a versão atual
go get github.com/ogudf/guilan@latest && go mod tidy
```

3. Leia **Mudanças de comportamento** no [CHANGELOG](../../CHANGELOG.md), em cada versão entre a antiga e a nova.
4. Rode `go vet ./... && go test -race ./...` e entre com um cliente real. Mudança de padrão **compila sem erro**: só o changelog e o teste mostram.

Para voltar atrás, `go get github.com/ogudf/guilan@v(versão anterior)`, com a versão que você usava. `/version`, no jogo, mostra a versão em uso e avisa se há outra.

## Mudanças que mais quebram

| A partir de | Antes | Agora |
|---|---|---|
| v0.0.6 | mundo todo claro | há sombra: `Rules.FullBright` para o visual antigo |
| v0.0.7 | `data.BlockGrass`, `BlockChain`, `ItemScute`... | `BlockShortGrass`, `BlockIronChain`, `ItemTurtleScute`... |
| v0.0.7 | o antibot isentava redes locais | não isenta ninguém: `c.Allow = antibot.DefaultAllow()` nos testes |
| v0.0.7 | `/build off` deixava em sobrevivência | devolve o modo e o voo de antes |
| v0.0.8 | `s.Hooks.X = append(s.Hooks.X, fn)` | `s.Hooks.X.Add(fn)`; `fn` devolve `bool` (`server.Pass` adapta) |
| v0.0.8 | prioridade baixa roda primeiro | a **alta** primeiro; empate: o último registrado |
| v0.0.8 | `plugin.Monitor` | não existe |
| v0.0.8 | `OnClick` devolve `true` = tratado | `false` = tratado |
| v0.0.8 | `AddEffect` só visual | o servidor aplica: retire o seu veneno ou cura manual |
| v0.0.8 | dia e clima andavam | parados: ligue em `Rules.DayCycle` e `WeatherCycle` |
| v0.0.8 | `NoDayCycle`, `NoWeatherCycle`, `NoLocatorBar` | `DayCycle`, `WeatherCycle`, `LocatorBar` |
| v0.0.9 | `items.Oldest` era 107 | é 4 |
| v0.0.9 | clientes a partir da 1.9 | a partir da **1.7.2**: confira `p.Protocol()` se depende de algo mais novo |

Migração de um hook:

```go
func migrado(s *server.Server) {
	// Antes: s.Hooks.Join = append(s.Hooks.Join, func(p *server.Player) { ... })
	s.Hooks.Join.Add(server.Pass(func(p *server.Player) {
		p.Message(protocol.T("Bem-vindo!"))
	}))
}
```

## Cuidados

- IDs numéricos de bloco e item mudam entre versões. Dados gravados por nome (`items.Save`, `mcdata.Spec`) sobrevivem.
- Em produção, faça backup do banco e ensaie a troca antes ([Atualizar sem derrubar](../Partidas%20e%20Rede/2-varios-servidores.md#atualizar-sem-derrubar)).
