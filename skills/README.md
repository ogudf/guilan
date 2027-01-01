# Skills para agentes

59 skills que ensinam um agente de código (Claude Code, Codex e outros que leem `SKILL.md`) a criar servidores de Minecraft com o Guilan. Cada pasta tem um `SKILL.md` com quando usar, exemplos em Go e os erros mais comuns.

A porta de entrada é [guilan-comecar](guilan-comecar/SKILL.md).

## Instalar

No projeto do **seu jogo**, depois de `go get github.com/ogudf/guilan@latest`:

```sh
mkdir -p .claude/skills
cp -r "$(go list -m -f '{{.Dir}}' github.com/ogudf/guilan)"/skills/guilan-* .claude/skills/
chmod -R u+w .claude/skills
```

Para outro agente, troque `.claude/skills` pela pasta que ele lê (`.agents/skills`, por exemplo). Para valer em todos os projetos do Claude Code, use `~/.claude/skills`.

Ao atualizar o motor, copie de novo: as skills acompanham a versão.

## Usar

O agente escolhe a skill pela descrição. Peça normalmente ("crie um minigame de sumô com salas para dois") ou chame uma pelo nome (`/guilan-partidas` no Claude Code).

## Lista

### Começar

| Skill | Assunto |
|---|---|
| [guilan-comecar](guilan-comecar/SKILL.md) | Ponto de partida para criar um servidor de Minecraft Java em Go com o motor Guilan (github.com/ogudf/guilan) |
| [guilan-concorrencia](guilan-concorrencia/SKILL.md) | Regras de goroutines, timers e trabalho lento no motor Guilan (Do, Post, Async, After, Every) |
| [guilan-hooks](guilan-hooks/SKILL.md) | Eventos do motor Guilan (server.Hooks), como registrar e cancelar, prioridades e a lista de ganchos disponíveis |
| [guilan-comandos](guilan-comandos/SKILL.md) | Criar comandos com barra num servidor Guilan, com permissão, argumentos, sugestões no Tab e execução pelo console |
| [guilan-configuracao](guilan-configuracao/SKILL.md) | Referência prática de guilan.Config, server.Options e arquivos .env (envfile) |
| [guilan-rede-motd](guilan-rede-motd/SKILL.md) | MOTD, lista de servidores, número de vagas, LAN e opções de conexão num servidor Guilan |
| [guilan-plugins](guilan-plugins/SKILL.md) | Organizar um servidor Guilan em plugins carregáveis (pacote plugin) com eventos, comandos, config.json, serviços e dependências |
| [guilan-vindo-do-spigot](guilan-vindo-do-spigot/SKILL.md) | Tabela de equivalências entre Spigot/Paper/Bukkit e o motor Guilan |

### Mundos

| Skill | Assunto |
|---|---|
| [guilan-mundos-blocos](guilan-mundos-blocos/SKILL.md) | Criar mundos, ler e trocar blocos, raycast, colisão e um mundo por partida no motor Guilan |
| [guilan-mapas-anvil](guilan-mapas-anvil/SKILL.md) | Carregar e salvar mapas prontos do Minecraft (pasta de mundo ou arquivos .mca, formato Anvil) em servidores Guilan |
| [guilan-mapas-por-codigo](guilan-mapas-por-codigo/SKILL.md) | Gerar arenas, ilhas e terrenos pelo código Go no motor Guilan, com semente e reaproveitamento |
| [guilan-construcao](guilan-construcao/SKILL.md) | Ferramentas de construção dentro do jogo do motor Guilan (/build), estilo WorldEdit, com esquemas, mundos e regras de bloco |
| [guilan-regioes](guilan-regioes/SKILL.md) | Áreas com regras num servidor Guilan (pacote regions), como zona segura, portal, área VIP, plataforma de salto, captura de ponto e limite da arena |
| [guilan-ambiente](guilan-ambiente/SKILL.md) | Hora do dia, clima, raios, iluminação e regras por mundo (World.Rules) no motor Guilan |
| [guilan-redstone](guilan-redstone/SKILL.md) | Redstone no motor Guilan, com ativação, eventos, TNT, pistões e limitações conhecidas |

### Jogadores e interface

| Skill | Assunto |
|---|---|
| [guilan-jogadores](guilan-jogadores/SKILL.md) | Entrada, spawn, modo de jogo, vida, teleporte, recargas, congelamento e dados por jogador no motor Guilan |
| [guilan-tab](guilan-tab/SKILL.md) | Lista de jogadores (tab) num servidor Guilan com o pacote tablist, incluindo cabeçalho, rodapé, prefixos e mensagens de entrada e saída |
| [guilan-chat](guilan-chat/SKILL.md) | Chat personalizado num servidor Guilan, com formato, canais local e global, mensagem privada, filtro e mute |
| [guilan-textos](guilan-textos/SKILL.md) | Mensagens, cores, títulos, action bar, textos clicáveis e traduções do cliente no motor Guilan (protocol.Text) |
| [guilan-sidebar](guilan-sidebar/SKILL.md) | Placar lateral (scoreboard, sidebar) num servidor Guilan com o pacote sidebar, sem piscar e em camadas |
| [guilan-bossbar](guilan-bossbar/SKILL.md) | Barra no topo da tela (boss bar) no motor Guilan para tempo, progresso, vida de chefe ou anúncio |
| [guilan-sons-particulas](guilan-sons-particulas/SKILL.md) | Tocar sons e criar partículas e efeitos visuais no motor Guilan |
| [guilan-hologramas-rankings](guilan-hologramas-rankings/SKILL.md) | Textos flutuantes e quadros de ranking (top 10) em mundos Guilan |
| [guilan-resource-packs](guilan-resource-packs/SKILL.md) | Enviar e exigir pacotes de texturas (resource pack) num servidor Guilan |
| [guilan-skins](guilan-skins/SKILL.md) | Ler, aplicar e restaurar skins de jogadores e NPCs no motor Guilan |

### Entidades e combate

| Skill | Assunto |
|---|---|
| [guilan-entidades](guilan-entidades/SKILL.md) | Criar, mover, equipar, consultar e remover entidades no motor Guilan, com física, montaria e visibilidade por jogador |
| [guilan-mobs](guilan-mobs/SKILL.md) | Mobs que perseguem, atacam, renascem e andam por caminhos no motor Guilan (pacote mobs) |
| [guilan-npcs](guilan-npcs/SKILL.md) | NPCs clicáveis com skin de jogador ou de villager, para abrir loja, teleportar ou conversar, no motor Guilan |
| [guilan-bots](guilan-bots/SKILL.md) | Jogadores virtuais (bots) controlados pelo servidor Guilan, que andam, atacam e contam como online |
| [guilan-projeteis](guilan-projeteis/SKILL.md) | Flechas, bolas de neve, feitiços, explosões e disparos no motor Guilan (World.Launch) |
| [guilan-combate](guilan-combate/SKILL.md) | PvP e PvE com regras vanilla prontas no motor Guilan (pacote combat), com armadura, escudo, queda, fogo, estado em combate e crédito de abate |
| [guilan-combate-proprio](guilan-combate-proprio/SKILL.md) | Regras de dano próprias sobre Hooks.Attack no motor Guilan, usando as fórmulas de items |

### Itens e regras de jogo

| Skill | Assunto |
|---|---|
| [guilan-itens](guilan-itens/SKILL.md) | Itens, encantamentos, etiquetas e inventário do jogador no motor Guilan |
| [guilan-kits-habilidades](guilan-kits-habilidades/SKILL.md) | Kits, classes e habilidades ativadas por item com recarga no motor Guilan |
| [guilan-menus](guilan-menus/SKILL.md) | Menus em janela de baú (GUI) no motor Guilan, com botões, páginas, confirmação e loja |
| [guilan-villagers](guilan-villagers/SKILL.md) | Lojas com a janela de troca de villager no motor Guilan (server.Merchant), com ofertas, estoque, preço por jogador e eventos |
| [guilan-baus-drops](guilan-baus-drops/SKILL.md) | Baús, fornalhas, funis, bancada e itens no chão no motor Guilan (Containers e Drops) |
| [guilan-fome](guilan-fome/SKILL.md) | Fome, comida, saturação e regeneração natural no motor Guilan |
| [guilan-efeitos](guilan-efeitos/SKILL.md) | Efeitos de poção no motor Guilan (velocidade, força, veneno, invisibilidade etc.), com eventos para alterar ou recusar |
| [guilan-conquistas](guilan-conquistas/SKILL.md) | Conquistas (advancements) vanilla e seu progresso no motor Guilan |

### Montar o jogo

| Skill | Assunto |
|---|---|
| [guilan-salas](guilan-salas/SKILL.md) | Salas com lotação fixa e isoladas entre si num servidor Guilan (pacote rooms) |
| [guilan-times](guilan-times/SKILL.md) | Times com cor, prefixo, nametag, colisão e fogo amigo no motor Guilan (pacote teams) |
| [guilan-partidas](guilan-partidas/SKILL.md) | Ciclo de uma partida no motor Guilan, com espera, contagem regressiva, jogo, fim e reinício, como máquina de estados num timer |
| [guilan-minigame-completo](guilan-minigame-completo/SKILL.md) | Exemplo inteiro e executável de minigame em Guilan (duelo de sumô em salas) que junta salas, partida, placar, sons e itens |
| [guilan-lobby](guilan-lobby/SKILL.md) | Montar o lobby (spawn, hub) de um servidor Guilan, com proteção, itens de menu, NPCs, portais, zona sem dano e esconder jogadores |
| [guilan-sobrevivencia](guilan-sobrevivencia/SKILL.md) | Ligar um servidor de sobrevivência (survival) em Guilan e saber o que do vanilla não existe no motor |
| [guilan-varios-servidores](guilan-varios-servidores/SKILL.md) | Rede com hub e vários jogos no mesmo processo Guilan (guilan.Group), sem BungeeCord nem Velocity e sem o jogador reconectar |
| [guilan-atualizar-sem-queda](guilan-atualizar-sem-queda/SKILL.md) | Trocar a versão de um servidor Guilan no ar sem desconectar os jogadores (ReusePort, Drain e transferência) |

### Dados e segurança

| Skill | Assunto |
|---|---|
| [guilan-contas](guilan-contas/SKILL.md) | Login e contas num servidor Guilan (Config.Accounts), com verificação de contas originais na Mojang, /registrar e /login para as demais e PostgreSQL |
| [guilan-salvar-dados](guilan-salvar-dados/SKILL.md) | Guardar progresso de jogadores (moedas, nível, inventário) em PostgreSQL com o pacote store do Guilan, sem travar o tick |
| [guilan-moderacao](guilan-moderacao/SKILL.md) | Cargos (admin, mod), banimento, mute, avisos e histórico no motor Guilan, por comando e por código |
| [guilan-antibot](guilan-antibot/SKILL.md) | Proteger um servidor Guilan contra ataques de bots, inundação de conexões e spam (Config.AntiBot) |
| [guilan-anticheat](guilan-anticheat/SKILL.md) | Anticheat do motor Guilan (voo, velocidade, alcance, killaura, autoclicker, quebra rápida) e como avisá-lo de poderes do jogo |

### Testar e operar

| Skill | Assunto |
|---|---|
| [guilan-testes](guilan-testes/SKILL.md) | Testes automáticos de ponta a ponta de um servidor Guilan com testbot, um cliente Minecraft mínimo |
| [guilan-pacotes-versoes](guilan-pacotes-versoes/SKILL.md) | Enviar e receber pacotes crus e lidar com clientes de versões diferentes (1.7.2 a 26.4.1) no motor Guilan |
| [guilan-monitoramento](guilan-monitoramento/SKILL.md) | Acompanhar TPS, jogadores, memória, falhas e eventos de um servidor Guilan, com endpoint HTTP e logs |
| [guilan-producao](guilan-producao/SKILL.md) | Colocar um servidor Guilan no ar com segurança, com compilação, systemd ou Docker, firewall, backup, desligamento limpo e lista de conferência |
| [guilan-depurar](guilan-depurar/SKILL.md) | Diagnóstico de problemas comuns em servidores Guilan, do sintoma à causa |
| [guilan-atualizar-motor](guilan-atualizar-motor/SKILL.md) | Atualizar a versão do módulo Guilan num projeto existente e corrigir o que mudou de comportamento |

## Os exemplos

São funções soltas, sem `package` nem `import`: junte num arquivo `package main` e rode `goimports -w .`. O pacote `guilan/net` é importado como `mcnet`. Ao mudar a API do motor, atualize as skills que a usam.
