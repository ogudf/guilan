// Package format writes amounts and times the short way games show them.
package format

import (
	"fmt"
	"strconv"
	"time"
)

// Short writes 950, 1.5K, 12M: one decimal, cut rather than rounded.
func Short(v int64) string {
	sign := ""
	u := uint64(v)
	if v < 0 {
		sign, u = "-", uint64(-v)
	}
	for _, unit := range []struct {
		n uint64
		s string
	}{{1e12, "T"}, {1e9, "B"}, {1e6, "M"}, {1e3, "K"}} {
		if u >= unit.n {
			whole, dec := u/unit.n, u%unit.n/(unit.n/10)
			if dec == 0 {
				return sign + strconv.FormatUint(whole, 10) + unit.s
			}
			return fmt.Sprintf("%s%d.%d%s", sign, whole, dec, unit.s)
		}
	}
	return sign + strconv.FormatUint(u, 10)
}

// Clock writes a countdown as 1:05 or 1:00:00, rounding seconds up.
func Clock(d time.Duration) string {
	s := int((max(0, d) + time.Second - 1) / time.Second)
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60)
	}
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

// Span writes a duration as 45min, 3h or 4h15.
func Span(d time.Duration) string {
	h, m := int(d.Hours()), int(d.Minutes())%60
	switch {
	case h == 0:
		return fmt.Sprintf("%dmin", m)
	case m == 0:
		return fmt.Sprintf("%dh", h)
	}
	return fmt.Sprintf("%dh%02d", h, m)
}
