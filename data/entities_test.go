package data_test

import (
	"testing"

	"github.com/ogudf/guilan/data"
	"github.com/ogudf/guilan/mcdata"
)

func TestEntities(t *testing.T) {
	checkTable(t, "entities.go", data.Entities, mcdata.EntityNames())
}
