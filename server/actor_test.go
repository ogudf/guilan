package server

import (
	"slices"
	"testing"
	"time"
)

func TestActor(t *testing.T) {
	a := newActor("t", quiet())
	var got []int
	var panics []any
	a.post(func() { got = append(got, 1) })
	a.start(nil, nil, func(r any) { panics = append(panics, r); panic("again") })
	a.start(nil, nil, nil) // only once
	a.post(func() { panic("boom") })
	a.post(func() { got = append(got, 2) })
	a.stop()
	a.wait(3 * time.Second)
	if !slices.Equal(got, []int{1, 2}) || len(panics) != 1 {
		t.Fatal(got, panics)
	}
	if a.post(func() {}) {
		t.Fatal("posted to a stopped actor")
	}
}

func TestActorNeverStarted(t *testing.T) {
	a := newActor("t", quiet())
	a.stop()
	a.wait(time.Hour) // returns at once
	if a.post(func() {}) {
		t.Fatal("accepted")
	}
}

func TestTimerSchedule(t *testing.T) {
	a := newActor("t", quiet())
	var ts timers
	var once, every, cancelled, added int
	ts.add(2, 0, func() {
		once++
		ts.add(0, 0, func() { added++ }) // at least one tick later
	})
	var cancel func()
	cancel = ts.add(1, 1, func() {
		if every++; every == 3 {
			cancel()
		}
	})
	ts.add(1, 0, func() { cancelled++ })()
	for range 6 {
		ts.tick(a, nil)
	}
	if once != 1 || every != 3 || cancelled != 0 || added != 1 || len(ts.list) != 0 {
		t.Fatal(once, every, cancelled, added, len(ts.list))
	}
}
