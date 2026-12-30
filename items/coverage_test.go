package items

import (
	"flag"
	"os"
	"testing"
)

var update = flag.Bool("update", false, "rewrite guides/COBERTURA.md")

func TestReport(t *testing.T) {
	const path = "../guides/COBERTURA.md"
	if *update {
		if err := os.WriteFile(path, []byte(Report()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, _ := os.ReadFile(path)
	if string(got) != Report() {
		t.Fatal("guides/COBERTURA.md is stale: go test ./items -run Report -update")
	}
}
