# protocol/april/a25

Codec da 25w14craftmine (The Craftmine Update, 1º de abril de 2025; handshake 1073742068). Parte de [v767](../../v767/) como 1.21.5 (protocolo 770), de que o snapshot tem o conteúdo e os formatos.

Nada do que o snapshot acrescentou é enviado, e os pacotes só dele são ignorados. O que o cliente exige para jogar como na 1.21.5:

- IDs de pacotes, estados, itens, entidades, componentes, partículas, efeitos, menus, registros e tags do próprio snapshot; `minecraft:core 25w14craftmine` como pacote conhecido.
- Login e Respawn: o tipo de dimensão é um holder (ID + 1), e a descrição do mundo termina com três campos novos, vazios.
- Open Screen tem uma lista a mais; a exibição de uma conquista, uma dica a mais.
- Sem desbloqueios o cliente só usa a hotbar: Login e Respawn são seguidos do pacote de desbloqueios com o inventário, as grades de criação, armadura, mão secundária e suporte de poções.
- A janela do inventário (0) tem grade 3x3: os slots são convertidos nos dois sentidos, e as 5 células a mais ficam vazias.
- `end_portal` e `end_portal_frame` não existem: aparecem como `end_gateway` e `end_stone`; o olho do ender, como pérola do ender.

As tabelas saem de `tools/genapril/a25`. O codec é registrado ao importar este pacote.

## API

- `func New() *v110.Dialect`  
  Dialeto da 25w14craftmine.
