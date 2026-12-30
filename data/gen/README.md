# data/gen

Programa (`package main`, sem API exportada) que escreve as constantes do pacote [data](../) a partir do [mcdata](../../mcdata/).

```sh
go generate ./data
```

Ele grava `blocks.go`, `items.go`, `entities.go`, `effects.go`, `enchants.go`, `particles.go`, `sounds.go`, `properties.go` e `values.go` no diretório `data`; não os edite à mão. Se dois nomes virarem o mesmo identificador, o programa para com erro.
