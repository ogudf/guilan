# menu

Menus clicáveis em janelas de baú. Você descreve os botões em `Build`, que roda ao abrir e depois de cada clique, então a tela acompanha o estado atual. Os itens nunca saem do lugar.

Um `Menus` pertence a uma única goroutine. Repasse a ele os cliques e fechamentos de janela; `Click` devolve `true` quando o clique era de um menu.
