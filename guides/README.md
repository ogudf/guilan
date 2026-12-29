# Guias do motor

Como fazer um jogo em cima de `guilan`, com exemplos. Para assinaturas completas, use `go doc github.com/ogudf/guilan/server` (ou o pacote que interessar) num projeto que já importe o motor. O que cada pacote faz está no README da pasta dele.

Os exemplos usam as constantes de [`data`](../data/) para nomes de blocos, itens, entidades, sons e afins (`data.ItemCompass` no lugar de `"compass"`).

## Ordem de leitura

Uma pasta por assunto, na ordem abaixo; a numeração recomeça em 1 em cada pasta. Comece por **Iniciando um Servidor**.

### Iniciando um Servidor

| Guia | Assunto |
|---|---|
| [1](Iniciando%20um%20Servidor/1-primeiro-servidor.md) | Primeiro servidor: `Start`, `Config`, console, desligamento |
| [2](Iniciando%20um%20Servidor/2-concorrencia.md) | Goroutines, `Do`, `Post`, `Async`, timers |
| [3](Iniciando%20um%20Servidor/3-configuracao-env.md) | Configuração por `.env` |
| [4](Iniciando%20um%20Servidor/4-rede-e-motd.md) | Opções de rede, MOTD, ping |

### Mundos e Construção

| Guia | Assunto |
|---|---|
| [1](Mundos%20e%20Constru%C3%A7%C3%A3o/1-mundos-e-blocos.md) | Mundos, blocos, raycast, arquivos `.mca` |
| [2](Mundos%20e%20Constru%C3%A7%C3%A3o/2-construcao.md) | `/build` |
| [3](Mundos%20e%20Constru%C3%A7%C3%A3o/3-regioes.md) | Zonas seguras, áreas restritas, plataformas |
| [4](Mundos%20e%20Constru%C3%A7%C3%A3o/4-mapas-por-codigo.md) | Gerar e salvar mapas pelo código |

### Jogadores e Interação

| Guia | Assunto |
|---|---|
| [1](Jogadores%20e%20Intera%C3%A7%C3%A3o/1-jogadores.md) | Entrada, lista de jogadores, vida, modo, efeitos, recargas, jogadores virtuais |
| [2](Jogadores%20e%20Intera%C3%A7%C3%A3o/2-comandos-e-eventos.md) | Comandos, hooks, chat, observadores de eventos |
| [3](Jogadores%20e%20Intera%C3%A7%C3%A3o/3-interface.md) | Texto, títulos, boss bar, scoreboard, tab, holograma, sons, partículas, resource packs |
| [4](Jogadores%20e%20Intera%C3%A7%C3%A3o/4-tab.md) | `tablist`: lista, cabeçalho, entradas e saídas |
| [5](Jogadores%20e%20Intera%C3%A7%C3%A3o/5-sidebar.md) | Placar lateral em camadas |
| [6](Jogadores%20e%20Intera%C3%A7%C3%A3o/6-rankings.md) | Placares flutuantes e formatação de números |

### Gameplay

| Guia | Assunto |
|---|---|
| [1](Gameplay/1-entidades.md) | Mobs, física, projéteis, montaria, manequins |
| [2](Gameplay/2-combate.md) | Dano, armadura, knockback, morte, arco |
| [3](Gameplay/3-itens-e-menus.md) | Itens, inventário, menus, baús, itens no chão |
| [4](Gameplay/4-combate-pronto.md) | `combat`: regras vanilla prontas |
| [5](Gameplay/5-comportamento-de-mobs.md) | Perseguir, renascer, seguir caminho |
| [6](Gameplay/6-habilidades-e-kits.md) | Kits com habilidades e recarga |

### Partidas e Rede

| Guia | Assunto |
|---|---|
| [1](Partidas%20e%20Rede/1-salas-times-moderacao.md) | Salas, times, cargos e punições |
| [2](Partidas%20e%20Rede/2-varios-servidores.md) | Vários servidores num processo, atualização sem queda |
| [3](Partidas%20e%20Rede/3-partida-com-fases.md) | Espera, contagem, jogo e fim |
| [4](Partidas%20e%20Rede/4-chat.md) | Chat local, global e privado |

### Contas e Segurança

| Guia | Assunto |
|---|---|
| [1](Contas%20e%20Seguran%C3%A7a/1-contas-e-protecao.md) | Login, skins, antibot, anticheat |
| [2](Contas%20e%20Seguran%C3%A7a/2-salvando-dados.md) | `store`: progresso no banco |
| [3](Contas%20e%20Seguran%C3%A7a/3-skins.md) | Trocar skins pelo código |

### Testes e Protocolo

| Guia | Assunto |
|---|---|
| [1](Testes%20e%20Protocolo/1-testes.md) | Testes com `testbot` |
| [2](Testes%20e%20Protocolo/2-pacotes-e-versoes.md) | Pacotes crus e versões do cliente |
| [3](Testes%20e%20Protocolo/3-monitoramento.md) | TPS, painel HTTP, falhas |

Referências: [construção](CONSTRUCAO.md), [mundos `.mca`](MCA.md) e [cobertura de itens](COBERTURA.md).

## Como usar os exemplos

Fora do primeiro guia, os trechos são funções soltas, sem `package` nem `import`. A maioria dos guias termina com uma função `setup…`, que liga os exemplos (Vários servidores sobe tudo com `subirRede`, e Testes vai para um arquivo `_test.go`). Para rodar um:

1. No seu projeto, rode `go get github.com/ogudf/guilan@latest` e crie `examples/meujogo/main.go` com o programa do [Primeiro servidor](Iniciando%20um%20Servidor/1-primeiro-servidor.md).
2. Crie ao lado outro arquivo `.go` (`package main`) e cole os trechos do guia.
3. Troque `Setup: setup` pelo `setup…` do guia.
4. Deixe o `goimports` resolver os imports e rode `go run ./examples/meujogo`.

Conecte em `localhost:25565`. Sem `Config.Accounts` qualquer um entra com qualquer nick: não exponha à internet assim.
