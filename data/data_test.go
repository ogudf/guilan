package data_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"strconv"
	"testing"

	// The codecs declare the content of their versions.
	_ "github.com/ogudf/guilan"
	"github.com/ogudf/guilan/data"
	"github.com/ogudf/guilan/mcdata"
)

// checkTable compares a generated file with its list and with the registry. It
// fails when the registry changed and go generate ./data was not run.
func checkTable(t *testing.T, file string, list, registry []string) {
	t.Helper()
	if !slices.Equal(list, registry) {
		t.Errorf("%s: %d constants, registry has %d; run go generate ./data", file, len(list), len(registry))
	}
	if !slices.IsSorted(list) || len(slices.Compact(slices.Clone(list))) != len(list) {
		t.Errorf("%s: list not sorted or with repeats", file)
	}
	f, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var declared []string
	ast.Inspect(f, func(n ast.Node) bool {
		if g, ok := n.(*ast.GenDecl); ok && g.Tok == token.CONST {
			for _, s := range g.Specs {
				v, _ := strconv.Unquote(s.(*ast.ValueSpec).Values[0].(*ast.BasicLit).Value)
				declared = append(declared, v)
			}
		}
		return true
	})
	slices.Sort(declared)
	if !slices.Equal(declared, list) {
		t.Errorf("%s: %d constants declared, %d listed", file, len(declared), len(list))
	}
}

// The example of the package documentation works.
func TestPackageExample(t *testing.T) {
	stairs := mcdata.StateWith(data.BlockOakStairs, data.PropFacing, data.ValueEast)
	if stairs == mcdata.StateWith(data.BlockOakStairs, data.PropFacing, data.ValueWest) || mcdata.ItemID(data.ItemApple) == 0 {
		t.Fatal("names not resolved")
	}
}
