package format

import (
	"math"
	"testing"
	"time"
)

func TestShort(t *testing.T) {
	for v, want := range map[int64]string{
		0: "0", 999: "999", 1000: "1K", 1599: "1.5K", 999999: "999.9K", 12_000_000: "12M",
		2_500_000_000: "2.5B", 3e12: "3T", -1500: "-1.5K", -7: "-7", math.MinInt64: "-9223372T",
	} {
		if got := Short(v); got != want {
			t.Errorf("Short(%d) = %q, want %q", v, got, want)
		}
	}
}

func TestClock(t *testing.T) {
	for d, want := range map[time.Duration]string{
		-time.Second: "0:00", 0: "0:00", time.Millisecond: "0:01", 65 * time.Second: "1:05", time.Hour: "1:00:00",
	} {
		if got := Clock(d); got != want {
			t.Errorf("Clock(%v) = %q, want %q", d, got, want)
		}
	}
}

func TestSpan(t *testing.T) {
	for d, want := range map[time.Duration]string{45 * time.Minute: "45min", 3 * time.Hour: "3h", 4*time.Hour + 5*time.Minute: "4h05"} {
		if got := Span(d); got != want {
			t.Errorf("Span(%v) = %q, want %q", d, got, want)
		}
	}
}
