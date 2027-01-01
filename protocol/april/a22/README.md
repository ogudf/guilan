# protocol/april/a22

Codec do snapshot de 1º de abril de 2022, 22w13oneBlockAtATime (handshake 1073741901). Parte da [v757](../../v757/) e conta como a 1.18.2 (protocolo 758).

Nada do que o snapshot acrescentou é suportado: `generic_item_block`, sculk, as partículas novas e o pacote de arremesso (ignorado). Muda só o que o cliente dele exige:

- blocos, itens, partículas e tags renumerados; `soul_fire` ganhou idade e o `end_portal_frame` perdeu o olho;
- o bloco carregado por todo mob entrou nos metadados;
- o menu de troca saiu: a janela de comerciante não abre e os menus seguintes descem um número;
- o dispenser e o dropper têm um slot só, por isso a janela 3x3 vai como uma linha de nove.

As tabelas saem de `tools/genapril/a22`. O codec é registrado ao importar o pacote.

## API

### Constantes

- `Number`  
  Número enviado pelo cliente no handshake.

### Funções

- `func New() *v110.Dialect`  
  Dialeto do snapshot.
