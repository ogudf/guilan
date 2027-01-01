# protocol/april/a24

Codec da 24w14potato ("Poisonous Potato Update", 1º de abril de 2024; handshake 1073742007). Parte de [v763](../../v763/), como a 1.20.6, e conta como o protocolo 766.

Nada do que o snapshot acrescentou é suportado: blocos, itens, entidades, dimensões e pacotes da batata ficam de fora. Só vão ao cliente os tipos de dano `potato_heat` e `potato_magic`, que ele procura ao entrar.

Difere da 1.20.6 nos números de estados, blocos, itens, entidades, partículas, componentes e pacotes; no Login Success (sem o byte de erro estrito); no Login e no Respawn (grade a esperar); na barra de chefe (centro e raio) e nos índices de metadados dos seres vivos. As tabelas saem de `tools/genapril/a24`.

O codec é registrado ao importar o pacote.

## Exemplo

```go
import _ "github.com/ogudf/guilan/protocol/april/a24"
```

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Funções

- `func New() *v110.Dialect`  
  Dialeto da 24w14potato.
