# protocol/april/a26

Codec do snapshot de 1º de abril de 2026, 26w14a (número 1073742129 no handshake). Parte de [v775](../../v775/) e conta como a 26.1 (protocolo 775).

O cliente entra e joga como na 26.1; nada do que o snapshot acrescentou é suportado. O que muda no protocolo:

- o tipo de componente `follow` desloca os seguintes;
- não existe a entidade `item`: os itens no chão vão como `hovering_item`;
- o jogador ganhou as ações 8 e 9 (comandos aos blocos vivos), ignoradas.

O `hovering_item` some no cliente em qualquer coleta, então na coleta parcial de uma pilha o pacote não é enviado (sem a animação). Ele também pode ser mirado pelo cliente, ao contrário do item comum.

As tabelas saem de `tools/genapril/a26`. O codec é registrado ao importar o pacote.

## API

### Funções

- `func New() *v110.Dialect`  
  Devolve o dialeto da 26w14a.
