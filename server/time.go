package server

import "github.com/ogudf/guilan/protocol"

// Times of day, in ticks: a day has DayLength of them and starts at sunrise.
const (
	Sunrise   = 0
	Noon      = 6000
	Sunset    = 12000
	Midnight  = 18000
	DayLength = 24000
)

// Time of day, 0 to DayLength-1. A world starts at Noon.
func (w *World) Time() int64 { return w.dayTime % DayLength }

// Day counts the days that have passed, from 0.
func (w *World) Day() int64 { return w.dayTime / DayLength }

// SetTime moves the sun to a time of the current day and tells the players.
func (w *World) SetTime(t int64) {
	w.dayTime = w.Day()*DayLength + (t%DayLength+DayLength)%DayLength
	if !w.Manual {
		w.Broadcast(w.timeUpdate())
	}
}

func (w *World) timeUpdate() *protocol.TimeUpdate {
	t := w.Time()
	if w.Rules.NoDayCycle {
		// A negative time freezes the sun; zero has no sign, a whole day does.
		if t == 0 {
			t = DayLength
		}
		t = -t
	}
	return &protocol.TimeUpdate{Age: w.Age(), Time: t}
}

// tickTime runs the clock. Clients advance it themselves: every second is
// enough to keep them together.
func (w *World) tickTime() {
	if !w.Rules.NoDayCycle {
		w.dayTime++
	}
	if !w.Manual && w.Age()%TickRate == 0 {
		w.Broadcast(w.timeUpdate())
	}
}
