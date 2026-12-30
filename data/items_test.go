package data_test

import (
	"testing"

	"github.com/ogudf/guilan/data"
	"github.com/ogudf/guilan/mcdata"
)

func TestItems(t *testing.T) {
	checkTable(t, "items.go", data.Items, mcdata.ItemNames())
}
