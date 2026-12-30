package anticheat

import (
	"testing"
	"time"
)

func TestCheckNames(t *testing.T) {
	cfg := DefaultConfig()
	for c := range checkCount {
		if c.String() == "" {
			t.Error("check without a name", int(c))
		}
		if l := cfg.Limits[c]; l.Correct <= 0 || l.Alert <= 0 || l.Kick <= 0 || l.Decay <= 0 {
			t.Errorf("%s: %+v", c, l)
		}
	}
}

func TestViolationLevels(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Limits[Fly] = Limit{Correct: 2, Alert: 3, Kick: 5, Decay: 1}
	var got []Violation
	var p *Player
	p = NewPlayer(func() Config { return cfg }, func(v Violation) {
		p.Level(v.Check) // the report runs unlocked
		got = append(got, v)
	})
	now := time.Unix(100, 0)
	flag := func(weight float64, after time.Duration) Action {
		now = now.Add(after)
		p.mu.Lock()
		defer p.unlock()
		return p.flag(cfg, now, Fly, weight, "d")
	}
	for i, c := range []struct {
		weight float64
		after  time.Duration
		want   Action
		level  float64
		alert  bool
	}{
		{1, 0, OK, 1, false},
		{1, 0, Correct, 2, false},
		{2, 0, Correct, 4, true},
		{1, 3 * time.Second, Correct, 2, false}, // decayed
		{9, time.Hour, Kick, 9, true},           // never below zero
	} {
		if a := flag(c.weight, c.after); a != c.want {
			t.Error(i, "action", a)
		}
		if v := got[i]; v.Level != c.level || v.Alert != c.alert || v.Kick != (c.want == Kick) || p.Level(Fly) != c.level {
			t.Errorf("%d: %+v", i, v)
		}
	}
	cfg.Limits[Fly].Kick = 0
	if flag(100, 0) != Correct {
		t.Error("Kick 0 never kicks")
	}
}

func TestSetPing(t *testing.T) {
	p := NewPlayer(nil, nil)
	p.SetPing(-time.Second)
	if p.ping != 0 {
		t.Fatal(p.ping)
	}
	p.SetPing(time.Second)
	if p.ping != time.Second || !p.cfg().Enabled {
		t.Fatal(p.ping)
	}
}
