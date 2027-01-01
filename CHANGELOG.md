# Changelog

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
