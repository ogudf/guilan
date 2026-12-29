# world

Guarda blocos. Tem seções de chunk, colisão, raycast, preenchimento e leitura e escrita de mundos Anvil (`LoadMCA`, `SaveMCA`).

Não tem goroutines: um `World` pertence a uma só, a do `server.World` que o usa ou a de quem o está montando. `Clone` é barato (as seções são compartilhadas até alguém escrever), o que serve para abrir partidas a partir de um modelo.

Ao carregar um mundo vanilla, blocos desconhecidos viram pedra e o que estiver fora de y 0–255 é descartado. Não salve por cima de um mundo que queira preservar.
