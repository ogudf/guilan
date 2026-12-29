# anticheat

Checagens no servidor contra clientes modificados. Nada que vem do cliente é aceito sem conferir: a resposta de cada checagem é aplicar, cancelar, devolver o jogador ou expulsar.

Cobre KillAura, alcance, autoclicker, voo, velocidade, step, timer/blink, noclip, anti-knockback, colocação e quebra rápidas e cliques de inventário.

Há um `Player` por conexão. O histórico de posições (`History`) serve para compensar o ping na hora de validar um golpe. `DefaultConfig` é tolerante a lag.

O motor faz a ligação sozinho com `Config.AntiCheat`. Se o seu jogo dá velocidade, voo ou ferramentas próprias, informe em `Config.Movement` e `Config.BreakTime`, senão o jogador honesto é punido.
