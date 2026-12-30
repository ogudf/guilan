package data_test

import (
	"slices"
	"testing"

	"github.com/ogudf/guilan/data"
	"github.com/ogudf/guilan/mcdata"
)

func TestValues(t *testing.T) {
	var values []string
	for _, v := range mcdata.PropertyValues() {
		values = append(values, v...)
	}
	slices.Sort(values)
	checkTable(t, "values.go", data.Values, slices.Compact(values))
}
