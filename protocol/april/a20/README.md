# protocol/april/a20

Codec do snapshot de 1º de abril 20w14infinite (2020, handshake 709). Os pacotes são os da [1.15.2](../../v578/), com o UUID do login em binário, como na 1.16; o conteúdo é quase todo o do Nether da 1.16. O motor o enxerga como a 1.16.1 (736). O que falta a ele (blackstone, correntes, zoglin, sons novos) aparece como um parecido. Nada do que a piada acrescentou é suportado.

As tabelas saem de `tools/genapril/a20`, a partir do jar oficial do snapshot. Os codecs são registrados ao importar [protocol/all](../../all/).

## API

### Funções

- `func New() *v110.Dialect`
  Dialeto do snapshot.
