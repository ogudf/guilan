# protocol/april/a15

Codec do 15w14a ("The Love and Hugs Update", 1º de abril de 2015). O cliente envia 48 no handshake e conta como 1.8 (47). Parte de [v47](../../v47/).

Pacotes, números, blocos, entidades, partículas e encantamentos são os da 1.8. O snapshot não registra a cenoura no graveto, mostrada como uma vara de pescar com o nome dela. Nada do que ele acrescentou é usado: o barco de obsidiana é ignorado, e o pacote e os campos de metadata novos nunca são enviados.

No cliente dele, lentidão não tem mais o modificador de velocidade da 1.8.

Os codecs são registrados ao importar o pacote.

## API

- `func New() *v110.Dialect`  
  Dialeto do 15w14a.
