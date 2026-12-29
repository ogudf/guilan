# server

O coração do motor: mundos, jogadores, entidades, inventário, comandos, eventos, boss bar, hologramas, manequins, física e o console.

Cada `World` roda na própria goroutine a 20 ticks por segundo e é dono do que está nele. Um coordenador cuida de entradas e saídas, e tudo conversa por mensagens que não bloqueiam. Para tocar num jogador de fora, use `Player.Do`; para trabalho lento, `Async`.

O jogo estende o comportamento preenchendo `Server.Hooks` no `Setup` (não altere depois). Jogadores virtuais, sem conexão, servem para bots.

O pacote não envia lista de jogadores, times nem scoreboard: isso é da interface do seu jogo, e um jogador precisa estar na lista antes de a entidade dele aparecer.
