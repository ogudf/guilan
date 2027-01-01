package server

import (
	"math"
	"testing"

	"github.com/ogudf/guilan/protocol"
)

func TestExperience(t *testing.T) {
	// Totals where vanilla reaches each level.
	for total, level := range map[int]int{0: 0, 7: 1, 352: 16, 394: 17, 1507: 31, 1628: 32} {
		if got, bar := levelOf(total); got != level || bar != 0 {
			t.Error(total, got, bar)
		}
	}
	_, w := stopped(t, Options{})
	p, l := add(w, "Ana")
	p.AddExperience(10)
	if total, level := p.Experience(); total != 10 || level != 1 {
		t.Fatal(total, level)
	}
	if x := sent[*protocol.SetExperience](l); len(x) != 1 || x[0].Total != 10 || x[0].Bar != 3.0/9 {
		t.Fatalf("%+v", x)
	}
	p.AddExperience(-100)
	p.xp = maxExperience - 1
	p.AddExperience(math.MaxInt)
	if total, _ := p.Experience(); total != maxExperience {
		t.Fatal("overflow", total)
	}
}
