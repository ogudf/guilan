# containers

Faz os blocos com inventário funcionarem: baú (simples, duplo e armadilha), barril, ejetor, liberador, fornalha, alto-forno, defumador, funil e shulker. Também a criação na bancada e no inventário, e as mesas de ferraria, rebolo, cortador de pedra, tear e cartografia (abertas como janela de baú).

Shulker quebrada vira item e guarda o que tinha dentro.

O conteúdo fica **só em memória**: some ao reiniciar.

Liga-se com `Config.Containers`, ou `containers.Attach(srv)` antes de o servidor iniciar. Jogos que cuidam do próprio inventário podem usar só `ClickOwn`.
