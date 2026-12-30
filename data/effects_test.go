package data_test

import (
	"testing"

	"github.com/ogudf/guilan/data"
	"github.com/ogudf/guilan/mcdata"
)

func TestEffects(t *testing.T) {
	checkTable(t, "effects.go", data.Effects, mcdata.EffectNames())
}
