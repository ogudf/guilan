package server

import (
	"testing"

	"github.com/ogudf/guilan/protocol"
)

func TestActive(t *testing.T) {
	p := &Player{Entity: &Entity{}}
	p.loc = protocol.Location{Vec3: protocol.Vec3{X: 1}, Yaw: 90}
	for name, c := range map[string]struct {
		pk   protocol.Packet
		want bool
	}{
		"same place": {&protocol.PlayerMove{Pos: p.loc.Vec3, Yaw: 90, HasPos: true, HasRot: true}, false},
		"walk":       {&protocol.PlayerMove{Pos: protocol.Vec3{X: 2}, HasPos: true}, true},
		"look":       {&protocol.PlayerMove{Yaw: 100, HasRot: true}, true},
		"inventory":  {&protocol.ClickWindow{}, true},
		"keep-alive": {&protocol.KeepAliveResponse{}, false},
	} {
		if p.active(c.pk) != c.want {
			t.Errorf("%s: want %v", name, c.want)
		}
	}
}
