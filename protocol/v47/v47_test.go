package v47_test

import (
	"testing"

	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110/v110test"
	_ "github.com/ogudf/guilan/protocol/v47"
)

// Every clientbound packet is laid out as the schema of 1.8 says.
func TestSchema(t *testing.T) {
	v110test.Older(t, map[int32]string{47: "1.8"}, []p.Packet{&p.SetCooldown{}, &p.BossBar{}})
}
