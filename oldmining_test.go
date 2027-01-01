package guilan

import (
	"testing"
	"time"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

func TestOldDig(t *testing.T) {
	var d oldDig
	now := time.Now()
	pos, other := protocol.BlockPos{X: 1}, protocol.BlockPos{X: 2}
	attempt := func(pause, length time.Duration) time.Duration {
		now = now.Add(pause)
		d.begin(now, pos, 1, 3*time.Second, 0)
		now = now.Add(length)
		left, ok := d.finish(now, pos, 1)
		if !ok {
			t.Fatal("not counted")
		}
		return left
	}
	if left := attempt(0, time.Second); left != 2*time.Second {
		t.Fatal("first", left)
	}
	d.cancel(other)
	if left := attempt(300*time.Millisecond, time.Second); left != time.Second {
		t.Fatal("second", left)
	}
	if left := attempt(300*time.Millisecond, time.Second); left != 0 {
		t.Fatal("third", left)
	}
	attempt(0, time.Second)
	if left := attempt(2*time.Second, time.Second); left != 2*time.Second {
		t.Fatal("pause did not reset", left)
	}
	d.cancel(pos)
	if left := attempt(0, time.Second); left != 2*time.Second {
		t.Fatal("cancel did not reset", left)
	}
}

func TestClientBreakTime(t *testing.T) {
	deepslate := mcdata.State("deepslate")
	if got := shownState(754, deepslate); got == deepslate {
		t.Fatal("1.16 has no deepslate")
	}
	var hand protocol.ItemStack
	if c, ok := clientBreakTime(754, deepslate, hand, time.Minute); !ok || c <= 0 {
		t.Fatal("old client", c, ok)
	}
	if _, ok := clientBreakTime(767, deepslate, hand, time.Minute); ok {
		t.Fatal("new client")
	}
}
