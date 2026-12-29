# auth

Login e contas, em modo híbrido: originais e não originais no mesmo servidor.

- Quem tem conta original é verificado na Mojang. Depois que o dono de um nick original joga uma vez, o nick fica protegido (a não ser que ele crie uma senha).
- Os demais usam `/registrar` e `/login`, numa sala separada, com 60 segundos.
- Skins: busca a do nick original e atende `/skin`.
- `Handoff`: passa um jogador já logado de um processo para outro numa atualização.

As contas ficam no PostgreSQL. A conexão é feita em segundo plano, então o servidor sobe mesmo com o banco fora do ar. Sem resposta da Mojang, um login original é recusado em vez de entrar sem verificação.

Liga-se por `guilan.Config.Accounts`. As linhas de comando carregam senha: não registre nem ecoe.
