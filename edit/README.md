# edit

Construção dentro do jogo, no estilo do WorldEdit, sem plugin no cliente. Um admin digita `/build on` e recebe uma hotbar com varinha, padrões, formas, copiar e colar, desfazer, esquemas e regras de bloco. Todo o resto é feito por menus, e há prévia antes de aplicar.

Também salva e carrega mundos (`mundos/`, `esquemas/`). Partidas e salas de login nunca são editáveis.

Vem ligado em todo servidor. `Config.Build` muda quem pode usar, onde e a pasta dos arquivos. Um jogo cujo `Hooks.Packet` descarta pacotes precisa deixar passar os que `Passthrough` indicar.
