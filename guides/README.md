# Guias do motor

Como fazer um jogo em cima de `guilan`, com exemplos. Para assinaturas completas, use `go doc github.com/ogudf/guilan/server` (ou o pacote que interessar) num projeto que já importe o motor. O que cada pacote faz está no README da pasta dele.

Os exemplos usam as constantes de [`data`](../data/) para nomes de blocos, itens, entidades, sons e afins (`data.ItemCompass` no lugar de `"compass"`).

## Ordem de leitura

| Guia | Assunto |
|---|---|
| [01](01-primeiro-servidor.md) | Primeiro servidor: `Start`, `Config`, console, desligamento |
| [02](02-concorrencia.md) | Goroutines, `Do`, `Post`, `Async`, timers |
| [03](03-mundos-e-blocos.md) | Mundos, blocos, raycast, arquivos `.mca` |
| [04](04-jogadores.md) | Entrada, lista de jogadores, vida, modo, efeitos, jogadores virtuais |
| [05](05-comandos-e-eventos.md) | Comandos, hooks, chat, observadores de eventos |
| [06](06-interface.md) | Texto, títulos, boss bar, scoreboard, tab, holograma, sons, partículas |
| [07](07-entidades.md) | Mobs, física, projéteis, montaria, manequins |
| [08](08-combate.md) | Dano, armadura, knockback, morte, arco |
| [09](09-itens-e-menus.md) | Itens, inventário, menus, baús, itens no chão |
| [10](10-salas-times-moderacao.md) | Salas, times, cargos e punições |
| [11](11-contas-e-protecao.md) | Login, skins, antibot, anticheat |
| [12](12-varios-servidores.md) | Vários servidores num processo, atualização sem queda |
| [13](13-construcao.md) | `/build` |
| [14](14-testes.md) | Testes com `testbot` |
| [15](15-pacotes-e-versoes.md) | Pacotes crus e versões do cliente |

Referências: [construção](CONSTRUCAO.md), [mundos `.mca`](MCA.md) e [cobertura de itens](COBERTURA.md).

## Como usar os exemplos

Do guia 02 em diante, os trechos são funções soltas, sem `package` nem `import`. A maioria dos guias termina com uma função `setup…`, que liga os exemplos (o 12 sobe os servidores com `subirRede`, e o 14 é um teste, para um arquivo `_test.go`). Para rodar um:

1. No seu projeto, rode `go get github.com/ogudf/guilan@latest` e crie `examples/meujogo/main.go` com o programa do [guia 01](01-primeiro-servidor.md).
2. Crie ao lado outro arquivo `.go` (`package main`) e cole os trechos do guia.
3. Troque `Setup: setup` pelo `setup…` do guia.
4. Deixe o `goimports` resolver os imports e rode `go run ./examples/meujogo`.

Conecte em `localhost:25565`. Sem `Config.Accounts` qualquer um entra com qualquer nick: não exponha à internet assim.
