package data_test

import (
	"testing"

	"github.com/ogudf/guilan/data"
	"github.com/ogudf/guilan/mcdata"
)

func TestParticles(t *testing.T) {
	checkTable(t, "particles.go", data.Particles, mcdata.ParticleNames())
}
