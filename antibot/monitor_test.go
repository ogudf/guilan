package antibot

import (
	"testing"
	"time"

	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/world"
)

// run feeds the heights dy by dy and returns the worst verdict.
func run(m *Monitor, w Terrain, now *time.Time, y *float64, dys ...float64) (worst Verdict) {
	for _, dy := range dys {
		*now = now.Add(50 * time.Millisecond)
		*y += dy
		worst = max(worst, m.Move(DefaultConfig(), *now, w, protocol.Vec3{X: 0.5, Y: *y, Z: 0.5}, false, nil))
	}
	return worst
}

func fall(v float64, ticks int) (out []float64) {
	for range ticks {
		v = (v - 0.08) * 0.98
		out = append(out, v)
	}
	return out
}

func TestMonitorGravity(t *testing.T) {
	w := world.NewFlat(16, 63)
	now, y := time.Unix(1000, 0), 120.0
	var real Monitor
	run(&real, w, &now, &y, 0)
	// A fall with one server push in the middle, and a jump on the floor.
	if v := run(&real, w, &now, &y, fall(0, 20)...); v != Fine {
		t.Fatal("falling:", v)
	}
	if v := run(&real, w, &now, &y, append([]float64{0.4}, fall(0.4, 10)...)...); v != Fine {
		t.Fatal("pushed:", v)
	}
	real.Reset()
	y = 64
	for range 20 {
		jump := append([]float64{0, 0.42}, fall(0.42, 5)...)
		if v := run(&real, w, &now, &y, jump...); v != Fine {
			t.Fatal("jumping:", v)
		}
		real.Reset()
		y = 64
	}

	var hover Monitor
	y = 120
	if v := run(&hover, w, &now, &y, make([]float64, 15)...); v != Bot {
		t.Fatal("hovering:", v)
	}
}

func TestMonitorSilenceAndProbe(t *testing.T) {
	c, w := DefaultConfig(), world.NewFlat(16, 63)
	now := time.Unix(1000, 0)
	var m Monitor
	m.Seen(now)
	if m.Check(c, now.Add(20*time.Second), 0) != Fine || m.Check(c, now.Add(31*time.Second), 0) != Bot {
		t.Fatal("silence")
	}

	for name, c2 := range map[string]struct {
		rise float64
		want Verdict
	}{"obeys": {0.25, Fine}, "ignores": {0, Bot}} {
		var m Monitor
		now, got := now, Fine
		at := protocol.Vec3{X: 0.5, Y: 64, Z: 0.5}
		m.Move(c, now, w, at, false, nil)
		for range 2 {
			if _, ok := m.Probe(c, now, 0, w); !ok {
				continue
			}
			m.Move(c, now, w, at.Add(protocol.Vec3{Y: c2.rise}), false, nil)
			now = now.Add(6 * time.Second)
			m.Seen(now)
			got = max(got, m.Check(c, now, 0))
			m.Move(c, now, w, at, false, nil)
		}
		if got != c2.want {
			t.Fatal(name, got)
		}
	}
}

func TestFailedNeedsVerification(t *testing.T) {
	g, _ := setup()
	ip := pub(7)
	g.Verified(ip)
	g.Failed(ip)
	if !g.NeedsVerification(ip) {
		t.Fatal("no verification after failing")
	}
	g.Verified(ip)
	if g.NeedsVerification(ip) {
		t.Fatal("still required")
	}
}
