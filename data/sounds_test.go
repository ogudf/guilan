package data_test

import (
	"testing"

	"github.com/ogudf/guilan/data"
	"github.com/ogudf/guilan/mcdata"
)

func TestSounds(t *testing.T) {
	checkTable(t, "sounds.go", data.Sounds, mcdata.SoundNames())
}
