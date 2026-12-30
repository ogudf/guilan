package data_test

import (
	"testing"

	"github.com/ogudf/guilan/data"
	"github.com/ogudf/guilan/mcdata"
)

func TestBlocks(t *testing.T) {
	checkTable(t, "blocks.go", data.Blocks, mcdata.BlockNames())
}
