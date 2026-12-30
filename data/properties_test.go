package data_test

import (
	"maps"
	"slices"
	"testing"

	"github.com/ogudf/guilan/data"
	"github.com/ogudf/guilan/mcdata"
)

func TestProperties(t *testing.T) {
	checkTable(t, "properties.go", data.Properties, slices.Sorted(maps.Keys(mcdata.PropertyValues())))
}
