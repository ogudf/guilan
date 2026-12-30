package server

import "testing"

func TestSubscribe(t *testing.T) {
	s, _ := stopped(t, Options{})
	ch, cancel := s.Subscribe(1)
	s.Publish(Event{Kind: EventChat, Message: "a"})
	s.Publish(Event{Kind: EventChat, Message: "dropped"}) // the buffer is full
	if e := <-ch; e.Message != "a" || e.Time.IsZero() {
		t.Fatalf("%+v", e)
	}
	cancel()
	s.Publish(Event{Kind: EventChat})
	if len(ch) != 0 {
		t.Fatal("delivered after cancel")
	}
}
