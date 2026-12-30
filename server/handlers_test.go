package server

import (
	"math"
	"testing"

	"github.com/ogudf/guilan/protocol"
)

func TestLook(t *testing.T) {
	from := protocol.Location{Yaw: 10, Pitch: 20}
	nan := float32(math.NaN())
	for _, c := range []struct {
		yaw, pitch, wantYaw, wantPitch float32
		ok                             bool
	}{
		{720, 90, 720, 90, true}, // the yaw has no limit
		{5, 180, 5, 90, false},
		{5, -360, 5, -90, false},
		{5, nan, 10, 20, false},
		{nan, 0, 10, 20, false},
	} {
		yaw, pitch, ok := look(from, c.yaw, c.pitch)
		if yaw != c.wantYaw || pitch != c.wantPitch || ok != c.ok {
			t.Errorf("look(%v, %v) = %v, %v, %v", c.yaw, c.pitch, yaw, pitch, ok)
		}
	}
}
