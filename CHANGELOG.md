# Changelog

## v0.0.9

2027-01-01

### Novidades

- **Clientes 1.7.2 a 1.8.9** ([v4](protocol/v4/README.md) e [v47](protocol/v47/README.md)).
  - Na 1.8 não há barra de chefe, recarga de itens nem segunda mão, e cada veículo mostra um passageiro só.
  - Na 1.7 também não há títulos, action bar, cabeçalho da tab, pacote de recursos nem modo espectador (aparece como aventura). Suportes de armadura aparecem como zumbis, e os hologramas não são exibidos corretamente.
- **Snapshots de 1º de abril** ([lista](protocol/README.md)): 15w14a, 3D Shareware v1.34, 20w14infinite, 22w13oneblockatatime, 23w13a_or_b, 24w14potato, 25w14craftmine e 26w14a. Entram e jogam como a versão em que se baseiam, sem nada do que acrescentaram.
  - `Player.Protocol` devolve o protocolo dessa versão. `protocol.Snapshots` lista os números que os clientes mandam; `protocol.Versions` continua só com as versões normais.
  - No 22w13oneblockatatime a janela de troca com villagers não abre, porque o cliente não a tem, e o ejetor e o liberador aparecem como uma linha de nove slots.
- `protocol.RegisterSnapshot`, para um codec registrar um snapshot pelo número do handshake.

### Mudanças de comportamento

- A versão mais antiga aceita passou da 1.9 para a 1.7.2. Um jogo que precisa de recursos da 1.9 em diante deve conferir `Player.Protocol`.
- `items.Oldest` passou de 107 para 4. Em `items.MinVersion`, o conteúdo da 1.7 agora tem mínimo 4 (antes, 47) e o que chegou na 1.8 continua em 47.
- `guides/COBERTURA.md` foi removido. A cobertura dos itens sai de `items.Report`.

## v0.0.8

2026-12-31

### Novidades

- `/version` mostra a versão do Guilan em uso e avisa quando o GitHub tem uma release mais nova, na mesma versão principal ou numa superior.
- **Punições pelo código** ([moderation](moderation/README.md#punições-pelo-código)): `Punish`, `Revoke`, `Active`, `History`, `Load` e `Config.Save` para gravar no banco do jogo.
- `guilan.Config.NoModeration` e `NoBuild` desligam a moderação e o `/build`, ligados por padrão.
- **Redstone** ([server](server/README.md#redstone)): desligado por padrão, ligado em todos os mundos com `server.Options.Redstone` ou num só com `World.Redstone`. O motor segue o modelo de atualização do jogo. Eventos `Redstone`, `Piston`, `NoteBlock`, `RedstoneUse`, `ComparatorSignal`, `Dispense`, `TNT` e `BlockDrop` (`On...` nos plugins).
- **Fome** ([server](server/README.md#fome)): exaustão, saturação, regeneração natural, inanição, comidas e seus efeitos, leite, mel, fruta do coro e bolo. Eventos `Eat`, `FoodChange`, `Exhaust`, `Regen` e `Starve`.
- **Efeitos** ([server](server/README.md#efeitos)): o servidor agora executa os efeitos dados por `AddEffect`, com os eventos `Effect` e `EffectAction` (`OnEffect` e `OnEffectAction` nos plugins) para recusar.
- **Blocos que machucam** ([combat](combat/README.md#blocos)): com `combat.Options.BlockDamage`, fogo, fogueiras, lava, magma, cacto, arbusto de bagas, rosa do Wither, neve fofa, afogamento e sufocamento agem como no jogo, a água apaga o fogo e feno, mel, cama e slime amortecem a queda. Evento `BlockContact` (`OnBlockContact` nos plugins).
- `items.DamageContact`, `DamageDrown` e `DamageSuffocation`.
- `glow_berries` entrou na lista de comidas.
- **Troca com villagers**: a janela de comércio do jogo, em todas as versões. `server.Merchant` guarda as ofertas e `containers.Manager` abre a janela (`OpenMerchant`, `BindMerchant`, `CloseMerchant`). Ver [containers](containers/README.md#troca-com-villagers).
- Eventos `MerchantOpen`, `MerchantClose`, `TradeSelect`, `Trade` e `Traded` em `server.Hooks`, e os `On...` correspondentes nos plugins.
- A própria loja tem `Merchant.OnOpen`, `OnClose` e `OnTrade`. Na abertura dá para alterar as ofertas, para todos ou só para aquele jogador (`Merchant.Clone`); na troca, os itens pagos, o resultado e a experiência.
- Pacotes `protocol.TradeList` e `protocol.SelectTrade`.

### Mudanças de comportamento

- `AddEffect` deixou de ser só visual: um jogo que já aplicava veneno, cura ou outro efeito por conta própria deve parar, ou ele conta duas vezes.
- Morrer encerra todos os efeitos (antes, só os de comida, ao voltar à vida).
- `instant_health` e `instant_damage` agem na hora e não ficam ativos.
- A fome vem desligada. Ligada com `server.Options.Hunger` ou `World.Hunger`, vale em todos os modos menos criativo e espectador (aventura incluída).
- Ciclo de dia, ciclo de clima e barra localizadora passam a vir desligados. Para ligar: `Rules.DayCycle`, `Rules.WeatherCycle` e `World.LocatorBar` (no lugar de `NoDayCycle`, `NoWeatherCycle` e `NoLocatorBar`).
- Um jogo que já terminava as refeições por conta própria deve parar de fazê-lo nos mundos com fome, ou o item é consumido duas vezes.
- `SetFood` também limita a saturação à comida.
- **Fila de eventos dos plugins** ([plugin](plugin/README.md#eventos)): todo `On...` e `plugin.Listen` agora recebe uma função que devolve `bool`; `false` impede os ouvintes seguintes e o comportamento padrão do servidor.
- A prioridade mais alta roda primeiro (antes era a mais baixa) e, no mesmo nível, o último registrado.
- São 10 níveis, de `Max` a `Lowest`, que é o padrão (antes `Normal`). `plugin.Monitor` deixou de existir.
- Em `OnClick`, `false` significa clique tratado (antes era `true`).
- **`server.Hooks` não é mais lista**: cada campo é um [Hook](server/README.md#hook). Troque `append` por `Add`, e a função devolve `bool` (`server.Pass` adapta as que não devolvem). Os ganchos do jogo entram na mesma fila dos plugins.

## v0.0.7

2026-12-30

### Novidades

- **Conquistas** (clientes 1.12 ou mais novos): desligadas por padrão, anunciadas no chat com a tradução do jogo e com a experiência de cada uma. Ver [server](server/README.md#conquistas).
  - O servidor verifica itens no inventário, blocos colocados, mortes e o que o jogador come ou bebe. O resto é ganho com `Player.Grant` ou `Player.GrantAdvancement`.
  - `Hooks.Criterion` e `Hooks.Advancement`, com os eventos `OnCriterion` e `OnAdvancement` nos plugins.
  - `AdvancementProgress` e `Player.LoadAdvancements` para salvar o progresso no seu banco.
- **Antibot vigia o movimento o jogo inteiro** (`antibot.Monitor`): o jogador no ar tem de cair como um cliente de verdade, continuar mandando a posição e, em ataque, obedecer a um empurrão leve. Ver [antibot](antibot/README.md).
- **Receitas, conquistas e tags de itens** em [mcdata](mcdata/README.md). As receitas por enquanto são só dados: o motor ainda não tem livro de receitas nem bancada de trabalho.
- **Itens que faltavam** em `mcdata` e nas constantes de `data`, com substitutos para as versões que não os têm.
- `protocol.Text.Translate` e `With`, para textos traduzidos pelo cliente.

### Mudanças de comportamento

- **Nomes novos**: o conteúdo usa o nome da versão mais nova. `data.BlockGrass`, `ItemGrass`, `BlockChain`, `ItemChain` e `ItemScute` agora são `BlockShortGrass`, `ItemShortGrass`, `BlockIronChain`, `ItemIronChain` e `ItemTurtleScute`. Os nomes antigos em texto continuam aceitos.
- **`antibot.DefaultConfig` não isenta mais ninguém**: para liberar localhost e redes locais, use `c.Allow = antibot.DefaultAllow()`.
- Conquistas vêm desligadas. Para ligar: `server.Options.Advancements` ou `World.Advancements`.
- `/build on` funciona também no criativo, e `/build off` devolve o modo de jogo e o voo de antes, em vez de sempre deixar em sobrevivência.
- O `cmd/guilan` agora liga a tablist.

### Correções

- Blocos colocados à mão ficam virados como no jogo: tochas, placas, estandartes, cabeças, botões, alavancas, portas, alçapões e outros.
- O jogador não fica mais preso dentro de um bloco que quebrou sob os pés quando o servidor recusa a quebra ou o bloco volta.
- Itens dentro de shulker boxes chegam a cada versão com o nome que ela conhece.
- Clientes antigos que veem um bloco mais fácil no lugar de um novo agora podem quebrá-lo: o servidor soma as tentativas e mostra quanto falta.
- Golpes sem dano ou recusados não contam mais na divisão do abate em `combat`, e vida `NaN` é ignorada.
- Largar item num mundo `Manual` não o destrói mais.
- `store`: carregar um registro não espera o lote inteiro de gravações, e uma transferência abandonada não impede mais o jogador de ser salvo.
- Um grupo de rede sempre ocupado atende os clientes que chegam e os ticks.
- `plugin.Context.SaveConfig` aceita gravações simultâneas.
- `mobs.Respawn` tenta de novo quando `spawn` devolve `nil`.
- Se salvar um mundo `.mca` falhar na troca de pastas, a `region/` anterior é restaurada.

## v0.0.6

2026-12-30

### Novidades

#### Plugins

- Pacote [plugin](plugin/README.md): plugins ao estilo Spigot. São pacotes Go com um `plugin.Api`, compilados junto com o jogo, que podem ser carregados, descarregados e recarregados com o servidor no ar.
- `guilan.Config.Plugins` carrega antes de alguém conectar; `Host.LoadPlugin`, `LoadPlugins`, `UnloadPlugin` e `ReloadPlugin` agem depois.
- Ciclo de vida em `OnLoad`, `OnEnable` e `OnUnload`, com `Depends` e `SoftDepends` para a ordem. Um erro ou `panic` desfaz o que o plugin registrou.
- Um método `On...` para cada hook do servidor e `plugin.Listen`, com prioridades `Lowest`, `Low`, `Normal` (padrão), `High`, `Highest` e `Monitor`.
- Eventos próprios de qualquer tipo, disparados com `plugin.Call`.
- Comandos com `/comando` e `/plugin:comando` (`NoNamespace` deixa só o primeiro). Um plugin não toma o nome de um comando que já existe.
- Tarefas com `After`, `Every` e `Async`, serviços entre plugins com `Provide` e `plugin.Service`, e `config.json` em uma pasta por plugin (`Config.PluginDir`, padrão `plugins`).
- `Host.API` faz o mesmo para o próprio jogo, sem escrever um plugin.

#### Luz, horário e clima

- **Luz**: o servidor calcula a luz do céu e dos blocos e a atualiza quando o mundo muda. Novo pacote `protocol.UpdateLight`. `World.Rules.FullBright` mantém tudo claro.
- **Ciclo de dia**: `World.Time`, `Day` e `SetTime`.
- **Clima**: limpo, chuva e trovoada, com transição gradual. `World.Weather` e `SetWeather`, este com duração opcional.
- **Raios**: caem durante a trovoada, e `World.Strike` lança um em qualquer ponto. São só visuais: não pegam fogo nem causam dano.

#### Comandos e rede

- Evento `server.Hooks.Command`, que permite recusar um comando antes de ele rodar, inclusive os do console.
- `Commands.Add` registra um comando só nos nomes livres e devolve como removê-lo.
- `/plugins` lista os plugins carregados e `/version <plugin>` mostra versão, descrição e autores. `Server.Plugins` e `SetPlugins` dão acesso à lista.
- `mcnet.ListenFrom` e `mcnet.Config.Listener`, para servir num listener já aberto.

#### Dados e documentação

- `data.Versions`: as versões do jogo de cada número de protocolo.
- Os READMEs de cada pacote ganharam exemplos e a referência da API.

### Mudanças de comportamento

- Os mundos deixam de ser totalmente iluminados: há sombra e escuro. Para o visual de antes, use `Rules.FullBright`.
- O horário deixa de ser fixo ao meio-dia: o mundo começa ao meio-dia e o sol anda. Para parar: `Rules.NoDayCycle`.
- O clima muda sozinho. Para parar: `Rules.NoWeatherCycle`.
- `/plugins` deixa de responder que a lista não existe.
- Com `ReusePort`, uma porta já usada pelo próprio processo passa para a próxima livre.

## v0.0.5

2026-12-29

### Novidades

- **Pacotes de recursos**, em todas as versões:
  - `Player.RequirePack` envia o pacote e expulsa quem recusa, não consegue baixar ou não responde a tempo. Clientes anteriores à 1.17 não conhecem pacote obrigatório, e essa expulsão é o que o exige.
  - `server.Options.PackTimeout` define o prazo (2 minutos por padrão).
  - `Player.RemovePack` deixa de exigir o pacote; a remoção no cliente vale da 1.20.3 em diante.
  - Pacotes `protocol.ResourcePack`, `ResourcePackRemove` e `ResourcePackStatus`.
- `Player.Address`: o endereço e a porta que o cliente digitou para conectar.

### Documentação

- Os [guias](guides/README.md) saíram de uma lista numerada para pastas por tema: Iniciando um Servidor, Mundos e Construção, Jogadores e Interação, Gameplay, Partidas e Rede, Contas e Segurança, e Testes e Protocolo.
- Guias novos: configuração por `.env`, rede e MOTD, regiões, mapas por código, tab, placar lateral, rankings, combate pronto, comportamento de mobs, habilidades e kits, partida com fases, chat, dados no banco, skins e monitoramento.

## v0.0.4

2026-12-29

### Novidades

#### Pacotes novos

- `combat`: regras de combate do jogo, com corpo a corpo, armadura, escudo, fogo, dano de queda e estado "em combate". `Options` permite escolher os mundos, recusar lutas, escalar o dano e saber quem matou e quanto cada um contribuiu.
- `mobs`: `Chaser` (persegue e ataca o jogador mais próximo), `Respawn`, `Follow` (percorre pontos) e `HealthTag`.
- `regions`: áreas que podem recusar entrada ou saída e avisam quem entrou, saiu ou pisou num bloco.
- `sidebar`: placar lateral em camadas, para um modo cobrir o outro e devolver depois.
- `tablist`: lista de jogadores, cabeçalho, rodapé e mensagens de entrada e saída.
- `ranking`: ordenação de pontuações e placares flutuantes.
- `store`: dados dos jogadores no banco, com gravação em segundo plano e novas tentativas. `Bind` carrega na entrada e salva na saída e de tempos em tempos.
- `envfile`: configuração por arquivo `.env`, com as variáveis de ambiente na frente.
- `format`: números curtos (`1.5K`), contagens (`1:05`) e durações (`4h15`).

#### Mundos e jogadores

- `World.Rules`: altura do vazio (`Void`, `OnVoid`), área protegida (`Protected`) e regeneração (`Regen`).
- Blocos falsos, vistos só por um jogador: `Player.SetFakeBlock` e `ClearFakeBlock`.
- Recargas e temporizadores por jogador: `Cooldown`, `CooldownLeft`, `ResetCooldown`, `ItemCooldown`, `Notice` e `After`.
- `Inventory.Count` e `Take`.

#### Itens, menus e eventos

- `items.New` monta itens com nome, descrição, encantamentos e marcações; `items.Save` e `Load` os guardam no banco.
- `items.Lookup` e `mcdata.LookupItem`, que não dão pânico com nome desconhecido.
- `menu.Attach` (menus para o servidor inteiro) e `menu.Paged` (listas com várias páginas).
- `Entity.OnClick`, para os dois botões.
- `Command.PlayerOnly`, que recusa o console.
- `UseEvent.Repeat` marca o segundo aviso que o cliente manda do mesmo clique.

#### Outros

- `guilan.OpenDatabase` e `LinksTo`.
- `mcnet.Session.Encrypted`.
- Guias e exemplos passam a usar as constantes de `data`.

### Correções

- O anticheat leva em conta velocidade, lentidão, salto, queda lenta e levitação dados pelo servidor, em vez de punir quem está sob esses efeitos.
- Clientes 26.2 ou mais novos voltam a ver as cabeças na lista de jogadores em conexões criptografadas.

## v0.0.3

2026-12-28

### Novidades

- **Pacote [data](data/README.md)**: constantes com os nomes do registro, para o compilador apontar um nome errado em vez de o servidor entrar em pânico. Cobre blocos, itens, entidades, efeitos, encantamentos, sons, partículas e propriedades de bloco e seus valores.
- Listas desses nomes em `mcdata`.

## v0.0.2

2026-12-28

Sem alterações em comparação com a v0.0.1.

## v0.0.1

2026-12-28

Primeira versão: um motor de servidor de Minecraft (Java Edition) escrito em Go, sem ser fork nem plugin. O jogo é um programa Go que importa o motor. Requer Go 1.27. Licença MIT.

### Versões do jogo

- Clientes da 1.9 à 26.4.1, com um codec por versão cheia (`protocol/v110` a `v775`). A lógica do jogo não precisa saber a versão do outro lado.
- Blocos e itens que um cliente antigo não conhece aparecem como um substituto parecido.

### Servidor

- `guilan.Start` monta o servidor, chama o `Setup` do jogo e só então abre a porta.
- Cada mundo roda na própria goroutine, a 20 ticks por segundo.
- Jogadores, entidades, física, projéteis, montaria, manequins, inventário, comandos, eventos (`Hooks`), boss bar, hologramas, console e jogadores virtuais.
- Mundos gerados por código ou carregados e salvos em Anvil (`.mca`), com altura de 0 a 255.

### Jogo

- Regras de itens: dano e armadura, encantamentos, poções, comida, projéteis, explosões, fluidos e tempo de quebra. A cobertura tem 238 itens, 218 completos e 20 parciais.
- `containers`: baús, barris, ejetores, fornalhas, funis, shulkers, bancada e mesas de trabalho. O conteúdo fica só em memória.
- `drops`: itens no chão, que somem depois de cinco minutos.
- `menu`, `rooms` (salas com lotação e `/votekick`) e `teams`.

### Construção e moderação

- `/build`, sempre ligado: construção ao estilo WorldEdit por menus, com prévia, desfazer, esquemas, mundos próprios e regras de bloco. Ver [construção](guides/CONSTRUCAO.md).
- Cargos (console, admin e mod) e `/banir`, `/desbanir`, `/kick`, `/warn`, `/mutar`, `/desmutar`, `/historico`, `/setmod` e `/setadmin`.

### Contas e segurança

- Login híbrido, originais e não originais, com `/registrar`, `/login` e contas no PostgreSQL.
- Skins do nick original e `/skin`.
- `antibot`: limites de conexão, modo de ataque, verificação de queda e controle de spam.
- `anticheat`: KillAura, alcance, autoclicker, voo, velocidade, noclip, anti-knockback, colocação e quebra rápidas e cliques de inventário.

### Rede e operação

- Vários servidores no mesmo processo, sem o jogador reconectar.
- Atualização sem derrubar ninguém, passando os jogadores para o processo novo.
- `cmd/guilan`, um servidor completo de exemplo.
- `testbot`, um cliente mínimo para testes de ponta a ponta.
- 15 [guias](guides/README.md) com exemplos.
