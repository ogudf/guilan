# rooms

Divide um jogo em várias salas com lotação, que não se enxergam. Quem chega vai para a sala mais cheia que ainda tem vaga; se não houver, uma é criada. Sala vazia é removida na hora.

Tab, chat, mensagens de entrada e saída e sugestões de comando não atravessam salas. `/votekick` manda o jogador para outra.

Chame `rooms.Attach` no `Setup`, antes dos seus hooks. O primeiro mundo do servidor vira o saguão.
