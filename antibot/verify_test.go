package antibot

import (
	"testing"
)

func TestVerifierAndGate(t *testing.T) {
	var real, fake Verifier
	y, v := 200.0, 0.0
	r := real.Move(y)
	real.Move(y)
	for range 20 {
		v = (v - 0.08) * 0.98
		y += v
		r = real.Move(y)
	}
	if r != Passed {
		t.Fatal("real client:", r)
	}
	for range 20 {
		r = fake.Move(200)
		r = fake.Move(199.9)
	}
	if r != Failed {
		t.Fatal("bot:", r)
	}
	var g Gate
	g.Move(0, 0, 0)
	if g.Allows("spam") || !g.Allows("/login x") {
		t.Fatal("closed gate")
	}
	g.Move(1, 0, 0)
	if !g.Allows("oi") {
		t.Fatal("open gate")
	}
}
