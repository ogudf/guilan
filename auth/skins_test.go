package auth

import (
	"context"
	"testing"
)

func TestSkins(t *testing.T) {
	f, m := newFake(t)
	s, ctx := NewSkins(m, nil), context.Background()
	if got := s.Resolve(ctx, "someone", nil); got != nil {
		t.Fatal(got)
	}
	r := s.Command(ctx, "someone", nil, "Premium")
	if !r.Apply || len(r.Properties) != 1 || r.Properties[0].Signature != "c2ln" {
		t.Fatal(r)
	}
	if r := s.Command(ctx, "someone", nil, "reset"); r.Apply {
		t.Fatal("cooldown ignored")
	}
	f.down.Store(true)
	if got := s.Resolve(ctx, "Someone", nil); len(got) != 1 {
		t.Fatal("choice lost", got)
	}
	if r := s.Command(ctx, "other", nil, "nobody"); r.Apply {
		t.Fatal(r)
	}
	clear(s.last)
	if r := s.Command(ctx, "someone", nil, "reset"); !r.Apply || r.Properties != nil {
		t.Fatal(r)
	}
}
