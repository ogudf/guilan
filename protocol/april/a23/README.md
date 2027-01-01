# protocol/april/a23

Codec do snapshot de 1º de abril de 2023, 23w13a_or_b ("The Vote Update"), cujo cliente envia 1073741953 no handshake. Conta como a 1.19.4 (protocolo 762). Parte de [v759](../../v759/).

Nada do snapshot é suportado: nenhum pacote de regra ou voto é enviado (o cliente fica com as regras padrão), e Vote Cast e Crash Vehicle são ignorados. Muda em relação à 1.19.4:

- o NBT de rede não tem nome na raiz;
- Update Health ganhou a sede e Set Entity Motion um booleano (a lua);
- entidades vivas ganharam dois campos de metadados no índice 15;
- só há um menu de ferraria.

Como na 1.19.4, o conteúdo da 1.20 é mostrado como o substituto. As tabelas saem de `tools/genapril/a23`.

O codec é registrado ao importar o pacote.
