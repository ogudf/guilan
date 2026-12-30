package data_test

import (
	"testing"

	"github.com/ogudf/guilan/data"
	"github.com/ogudf/guilan/mcdata"
)

func TestEnchants(t *testing.T) {
	checkTable(t, "enchants.go", data.Enchants, mcdata.EnchantNames())
}
