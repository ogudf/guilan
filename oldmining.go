package guilan

import (
	"fmt"
	"strings"
	"time"

	"github.com/ogudf/guilan/items"
	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

// oldDig adds up the attempts of a client that breaks a block sooner than it
// should, because its version shows an easier one in its place.
type oldDig struct {
	pos         protocol.BlockPos
	state       uint16
	need, mined time.Duration
	start, end  time.Time // of the running and of the last attempt
}

// oldDigGap is the longest pause, besides the ping, between two attempts of the
// same mining; oldDigSlack forgives the jitter of the packets.
const oldDigGap, oldDigSlack = time.Second, 100 * time.Millisecond

// begin starts an attempt, going on from the last one if it is the same block
// and it was not long ago.
func (d *oldDig) begin(now time.Time, pos protocol.BlockPos, state uint16, need, ping time.Duration) {
	if pos != d.pos || state != d.state || need != d.need || now.Sub(d.end) > oldDigGap+ping {
		*d = oldDig{pos: pos, state: state, need: need}
	}
	d.start = now
}

// finish ends the attempt at pos and returns how long is still missing; ok is
// false if that block is not being counted.
func (d *oldDig) finish(now time.Time, pos protocol.BlockPos, state uint16) (left time.Duration, ok bool) {
	if d.start.IsZero() || pos != d.pos || state != d.state {
		return 0, false
	}
	d.mined += now.Sub(d.start)
	d.start, d.end = time.Time{}, now
	if left = d.need - d.mined; left > oldDigSlack {
		return left, true
	}
	*d = oldDig{}
	return 0, true
}

// cancel forgets the mining if the player gave up on its block.
func (d *oldDig) cancel(pos protocol.BlockPos) {
	if pos == d.pos {
		*d = oldDig{}
	}
}

// shownState is the block a client of protocol proto has in place of state.
func shownState(proto int32, state uint16) uint16 {
	shown := mcdata.ShowState(proto, state)
	// Newer blocks that no Step declares.
	if mcdata.Origin(mcdata.BlockContent, mcdata.BlockName(shown)) > proto {
		shown = mcdata.Legacy(shown)
	}
	return shown
}

// clientBreakTime is how long the client of p takes to break what it sees in
// place of state; ok is false if that is not sooner than need. Blocks it breaks
// at once are left out: it sends no end of mining to count.
func clientBreakTime(proto int32, state uint16, tool protocol.ItemStack, need time.Duration) (time.Duration, bool) {
	shown := shownState(proto, state)
	if shown == state {
		return 0, false
	}
	ticks := items.BreakTicks(shown, tool)
	t := time.Duration(ticks) * time.Second / server.TickRate
	return t, ticks > 1 && t < need
}

func timeLeft(left time.Duration) protocol.Text {
	s := strings.Replace(fmt.Sprintf("%.1f", left.Seconds()), ".", ",", 1)
	return protocol.C("yellow", "Continue quebrando: faltam "+s+"s")
}
