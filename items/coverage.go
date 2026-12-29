package items

import (
	"fmt"
	"strings"
)

// Report renders guides/COBERTURA.md.
func Report() string {
	var b strings.Builder
	b.WriteString(`# Cobertura do catálogo de itens

Gerado por ` + "`go test ./items -run Report -update`" + `; não edite à mão. O que não está aqui é recusado por ` + "`Sanitize`" + `.

**Atenção:** a marca diz o que ` + "`guilan/items`" + ` modela (tabelas e funções). Não diz que um jogo já usa: a ligação é feita por cada jogo, e os testes cobrem só parte das funções. Nada foi conferido com um cliente Minecraft real; os números vêm de conhecimento do vanilla, não de extração do jogo.

- completo: o comportamento vanilla que importa em jogo está modelado.
- parcial: falta o que diz a última coluna.

`)
	var n [3]int
	for _, i := range catalog {
		n[i.Coverage]++
	}
	fmt.Fprintf(&b, "Total: %d itens, %d completos, %d parciais.\n", len(catalog), n[CoverComplete], n[CoverPartial])
	for k := range Kind(len(kindNames)) {
		fmt.Fprintf(&b, "\n## %s\n\n| Item | Cobertura | Capacidades | Protocolo mínimo | Falta |\n|---|---|---|---|---|\n", k)
		for _, i := range catalog {
			if i.Kind == k {
				fmt.Fprintf(&b, "| %s | %s | %s | %d | %s |\n", i.Name, i.Coverage, i.Class, i.Min, i.Note)
			}
		}
	}
	return b.String()
}
