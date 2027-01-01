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
| [5](Iniciando%20um%20Servidor/5-plugins.md) | Plugins: módulos ligados e desligados no ar |
| [6](Iniciando%20um%20Servidor/6-vindo-do-spigot.md) | Equivalências para quem vem do Spigot |

### Mundos e Construção

| Guia | Assunto |
|---|---|
| [1](Mundos%20e%20Constru%C3%A7%C3%A3o/1-mundos-e-blocos.md) | Mundos, blocos, raycast, arquivos `.mca` |
| [2](Mundos%20e%20Constru%C3%A7%C3%A3o/2-construcao.md) | `/build` |
| [3](Mundos%20e%20Constru%C3%A7%C3%A3o/3-regioes.md) | Zonas seguras, áreas restritas, plataformas |
| [4](Mundos%20e%20Constru%C3%A7%C3%A3o/4-mapas-por-codigo.md) | Gerar e salvar mapas pelo código |
| [5](Mundos%20e%20Constru%C3%A7%C3%A3o/5-ambiente.md) | Hora, clima, luz e regras do mundo |
| [6](Mundos%20e%20Constru%C3%A7%C3%A3o/6-redstone.md) | Redstone e seus eventos |

### Jogadores e Interação

| Guia | Assunto |
|---|---|
| [1](Jogadores%20e%20Intera%C3%A7%C3%A3o/1-jogadores.md) | Entrada, lista de jogadores, vida, modo, recargas, jogadores virtuais |
| [2](Jogadores%20e%20Intera%C3%A7%C3%A3o/2-comandos-e-eventos.md) | Comandos, hooks, chat, observadores de eventos |
| [3](Jogadores%20e%20Intera%C3%A7%C3%A3o/3-interface.md) | Texto, títulos, boss bar, scoreboard, tab, holograma, sons, partículas, resource packs |
| [4](Jogadores%20e%20Intera%C3%A7%C3%A3o/4-tab.md) | `tablist`: lista, cabeçalho, entradas e saídas |
| [5](Jogadores%20e%20Intera%C3%A7%C3%A3o/5-sidebar.md) | Placar lateral em camadas |
| [6](Jogadores%20e%20Intera%C3%A7%C3%A3o/6-rankings.md) | Placares flutuantes e formatação de números |
| [7](Jogadores%20e%20Intera%C3%A7%C3%A3o/7-conquistas.md) | Conquistas: ligar, conceder, salvar |

### Gameplay

| Guia | Assunto |
|---|---|
| [1](Gameplay/1-entidades.md) | Mobs, física, projéteis, montaria, manequins |
| [2](Gameplay/2-combate.md) | Dano, armadura, knockback, morte, arco |
| [3](Gameplay/3-itens-e-menus.md) | Itens, inventário, menus, baús, itens no chão |
| [4](Gameplay/4-combate-pronto.md) | `combat`: regras vanilla prontas |
| [5](Gameplay/5-comportamento-de-mobs.md) | Perseguir, renascer, seguir caminho |
| [6](Gameplay/6-habilidades-e-kits.md) | Kits com habilidades e recarga |
| [7](Gameplay/7-efeitos-e-fome.md) | Efeitos de poção, fome e comida |
| [8](Gameplay/8-lojas-de-villager.md) | Lojas com a janela de troca |
| [9](Gameplay/9-projeteis.md) | Arcos, varinhas e explosões |
| [10](Gameplay/10-npcs-e-bots.md) | NPCs clicáveis e jogadores virtuais |

### Partidas e Rede

| Guia | Assunto |
|---|---|
| [1](Partidas%20e%20Rede/1-salas-times-moderacao.md) | Salas, times, cargos e punições |
| [2](Partidas%20e%20Rede/2-varios-servidores.md) | Vários servidores num processo, atualização sem queda |
| [3](Partidas%20e%20Rede/3-partida-com-fases.md) | Espera, contagem, jogo e fim |
| [4](Partidas%20e%20Rede/4-chat.md) | Chat local, global e privado |
| [5](Partidas%20e%20Rede/5-minigame-completo.md) | Um minigame inteiro: sumô em salas |
| [6](Partidas%20e%20Rede/6-lobby.md) | Lobby com seletor, portal e NPC |
| [7](Partidas%20e%20Rede/7-sobrevivencia.md) | Sobrevivência: o que dá e o que falta |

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

### Operação e Manutenção

| Guia | Assunto |
|---|---|
| [1](Opera%C3%A7%C3%A3o%20e%20Manuten%C3%A7%C3%A3o/1-colocar-no-ar.md) | Lista de conferência, systemd, Docker, backup |
| [2](Opera%C3%A7%C3%A3o%20e%20Manuten%C3%A7%C3%A3o/2-atualizar-o-motor.md) | Subir a versão e o que muda |
| [3](Opera%C3%A7%C3%A3o%20e%20Manuten%C3%A7%C3%A3o/3-problemas-comuns.md) | Do sintoma à causa |

Referências: [construção](CONSTRUCAO.md) e [mundos `.mca`](MCA.md).

## Como usar os exemplos

Fora do primeiro guia, os trechos são funções soltas, sem `package` nem `import`. A maioria traz uma função `setup…`, que liga os exemplos; os que precisam de mais que o `Setup` trazem uma `iniciar…` (Vários servidores sobe tudo com `subirRede`, e Testes vai para um arquivo `_test.go`). Para rodar um:

1. Crie o projeto e o `main.go` do [Primeiro servidor](Iniciando%20um%20Servidor/1-primeiro-servidor.md).
2. Crie ao lado outro arquivo `.go` (`package main`) e cole os trechos do guia.
3. Troque `Setup: setup` pelo `setup…` do guia.
4. Rode `goimports -w .` para resolver os imports (`go install golang.org/x/tools/cmd/goimports@latest`) e `go run .`. O pacote `guilan/net` precisa do apelido: `mcnet "github.com/ogudf/guilan/net"`.

Conecte em `localhost:25565`. Se dois jogadores não se enxergam, falta `tablist.Attach` no `setup…`: alguns exemplos o omitem para ficarem curtos. Sem `Config.Accounts` qualquer um entra com qualquer nick: não exponha à internet assim.
