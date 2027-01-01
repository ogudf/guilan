package server

import "testing"

func TestTimeUpdate(t *testing.T) {
	w := &World{dayTime: DayLength + Noon, Rules: Rules{DayCycle: true}}
	if u := w.timeUpdate(); u.Time != Noon || w.Day() != 1 {
		t.Fatalf("running: %d, day %d", u.Time, w.Day())
	}
	w.Manual = true
	w.tickTime()
	if w.Time() != Noon+1 {
		t.Fatalf("stopped clock: %d", w.Time())
	}
	w.Rules.DayCycle = false
	w.SetTime(Sunrise)
	w.tickTime()
	if u := w.timeUpdate(); w.Time() != 0 || u.Time != -DayLength {
		t.Fatalf("frozen: %d, sent %d", w.Time(), u.Time)
	}
}
