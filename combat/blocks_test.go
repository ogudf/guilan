package combat_test

import (
	"testing"
	"time"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/server"
)

func TestBlocksHurt(t *testing.T) {
	cases := []struct {
		name  string
		state uint16
		up    int32 // from the feet
		hurts bool
	}{
		{"campfire", mcdata.StateWith("campfire", "lit", "true"), 0, true},
		{"unlit campfire", mcdata.StateWith("campfire", "lit", "false"), 0, false},
		{"fire", mcdata.State("fire"), 0, true},
		{"lava", mcdata.State("lava"), 0, true},
		{"cactus", mcdata.State("cactus"), 0, true},
		{"suffocation", mcdata.State("stone"), 1, true},
		{"glass", mcdata.State("glass"), 1, false},
		{"wither rose", mcdata.State("wither_rose"), 0, true},
	}
	for _, k := range cases {
		t.Run(k.name, func(t *testing.T) {
			f := setup(t)
			f.do(func() { f.w.SetBlock(f.a.Location().Block().Add(0, k.up, 0), k.state) })
			time.Sleep(3 * time.Second)
			f.do(func() {
				if h := f.a.Health(); (h < 20) != k.hurts {
					t.Errorf("health %v", h)
				}
			})
		})
	}
}

func TestBlockContactCancelled(t *testing.T) {
	f := setup(t)
	seen := 0
	f.do(func() {
		f.s.Hooks.BlockContact.Add(func(*server.BlockContactEvent) bool { seen++; return false })
		f.w.SetBlock(f.a.Location().Block(), mcdata.State("lava"))
	})
	time.Sleep(time.Second)
	f.do(func() {
		if h := f.a.Health(); h != 20 || seen == 0 {
			t.Errorf("health %v, seen %d", h, seen)
		}
	})
}
