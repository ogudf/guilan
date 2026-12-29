# items

O comportamento vanilla dos itens, como tabelas e funções puras: dano e armadura, encantamentos, poções, comida, projéteis, explosões, fluidos, colocação de blocos, tempo de quebra.

O pacote não guarda estado de jogo. Quem chama aplica o resultado e decide os limites, por exemplo onde uma explosão pode destruir ou até onde a água escorre.

O catálogo é fechado: `Sanitize` recusa o que vem do cliente e não está nele. A lista do que está coberto, completa ou parcialmente, fica em [COBERTURA.md](../guides/COBERTURA.md), gerada por `go test ./items -run Report -update`.
