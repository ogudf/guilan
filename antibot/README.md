# antibot

Segura enxurradas de conexões antes que cheguem ao jogo.

- limites de conexão por IP e globais, com modo de ataque e banimentos temporários em memória;
- verificação de queda: o jogador novo é solto no vazio e precisa cair como um cliente de verdade cairia (`Verifier`). Conta ticks do cliente, então lag não reprova ninguém;
- chat e comandos (menos login) só depois de andar um pouco (`Gate`);
- bloqueio do mesmo texto longo repetido por muitas contas.

`guilan.Start` usa o pacote quando `Config.AntiBot` é definido. `DefaultConfig` tem limites bem acima do que um jogador real faz, e redes locais ficam liberadas.
