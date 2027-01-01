package v4_test

import (
	"testing"

	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110/v110test"
	_ "github.com/ogudf/guilan/protocol/v4"
)

// Every clientbound packet is laid out as the schema of 1.7 says.
func TestSchema(t *testing.T) {
	v110test.Older(t, map[int32]string{5: "1.7"}, []p.Packet{&p.SetCooldown{}, &p.BossBar{}, &p.ActionBar{},
		&p.Title{}, &p.Subtitle{}, &p.TitleTimes{}, &p.ClearTitles{}, &p.TabHeader{}, &p.Difficulty{},
		&p.DeathMessage{}, &p.Camera{}})
}
