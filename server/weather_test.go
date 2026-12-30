package server

import "testing"

func TestWeather(t *testing.T) {
	w := &World{Manual: true}
	for range clearMax {
		if w.tickWeather(); w.Weather() != Clear {
			break
		}
	}
	if w.Weather() == Clear {
		t.Fatal("the cycle never rained")
	}
	w.Rules.NoWeatherCycle = true
	for range rainMax {
		w.tickWeather()
	}
	if w.Weather() == Clear || w.rainLevel().Value != 1 {
		t.Fatalf("stopped cycle: %v at %v", w.Weather(), w.rainLevel().Value)
	}
	w.SetWeather(Clear)
	for range rainFade {
		w.tickWeather()
	}
	if w.Weather() != Clear || w.rainLevel().Value != 0 {
		t.Fatal("still raining")
	}
}

func TestThunder(t *testing.T) {
	w := &World{Manual: true, Rules: Rules{NoWeatherCycle: true}}
	w.SetWeather(Thunder, 2*rainFade)
	for range rainFade {
		w.tickWeather()
	}
	if w.Weather() != Thunder || w.thunderLevel().Value != 1 {
		t.Fatal("no storm")
	}
	for range rainFade {
		w.tickWeather()
	}
	if w.Weather() != Clear {
		t.Fatal("a timed storm did not end: ", w.Weather())
	}
}
