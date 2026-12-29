# net

A camada de rede (pacote `mcnet`): enquadramento, compressão, criptografia, handshake, ping da lista de servidores, login, anúncio na LAN e as goroutines de cada conexão. Não sabe nada de jogo.

O que é decidido fora entra por interfaces: `Authenticator` (como verificar um login), `Guard` (antibot) e `Backend` (o servidor de jogo). Conexões abusivas são isoladas numa thread de baixa prioridade, e um cliente lento demais para receber é desconectado.
