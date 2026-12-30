# Changelog

## v0.0.7

2026-12-30

### Novidades

- **Conquistas** (clientes 1.12 ou mais novos): ligadas por padrão, anunciadas no chat com a tradução do jogo e com a experiência de cada uma. Ver [server](server/README.md#conquistas).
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
- Conquistas vêm ligadas. Para desligar: `server.Options.NoAdvancements` ou `World.NoAdvancements`.
- `/build on` funciona também no criativo, e `/build off` devolve o modo de jogo e o voo de antes, em vez de sempre deixar em sobrevivência.
- O `cmd/guilan` agora liga a tablist.

### Correções

- Blocos colocados à mão ficam virados como no jogo: tochas, placas, estandartes, cabeças, botões, alavancas, portas, alçapões e outros.
- O jogador não fica mais preso dentro de um bloco que quebrou sob os pés quando o servidor recusa a quebra ou o bloco volta.
- Itens dentro de shulker boxes chegam a cada versão com o nome que ela conhece.
