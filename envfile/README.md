# envfile

Lê configurações de um arquivo `.env` e das variáveis de ambiente.

## Exemplo

```go
import "github.com/ogudf/guilan/envfile"

func config() (addr string, max int, admins []string, err error) {
	env, err := envfile.Load(".env", "LOBBY_", map[string]string{"ADDR": ":25565", "MAX": "100"})
	if err != nil {
		return "", 0, nil, err
	}
	// a variável de ambiente LOBBY_ADDR vale para "ADDR"
	return env.String("ADDR"), env.Int("MAX"), env.List("ADMINS"), nil
}
```

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Tipos

#### Env

```go
type Env struct {
}
```

As configurações lidas.

- `func Load(path, prefix string, defaults map[string]string) (*Env, error)`  
  Lê o arquivo em `path` (se não existir, conta como vazio). `prefix` é posto antes de cada nome ao procurar nas variáveis de ambiente, para servidores do mesmo processo terem valores diferentes. `defaults` vale para o que não estiver em nenhum dos dois.
- `func (e *Env) Bool(name string) bool`  
  Valor booleano; false se não for um.
- `func (e *Env) Int(name string) int`  
  Valor inteiro; 0 se não for número.
- `func (e *Env) List(name string) (out []string)`  
  Divide o valor nas vírgulas.
- `func (e *Env) String(name string) string`  
  Valor como texto.
