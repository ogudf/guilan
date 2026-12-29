# mcdata

Registro de blocos, itens, entidades, efeitos, encantamentos, sons e partículas. O jogo se refere a tudo por nome (`mcdata.State(data.BlockRedWool)`, com as constantes de [`data`](../data/)); os números são internos, e cada codec traduz para os da versão do cliente.

Cada versão declara o que trouxe e o que mostrar a quem não tem (`Step`), para um cliente antigo ver um substituto parecido.

Para gravar blocos em arquivo, use `Spec` e `ParseSpec` em vez do número do estado. `State` e `ItemID` entram em pânico com nome desconhecido; para texto digitado por alguém, use `LookupState`.
