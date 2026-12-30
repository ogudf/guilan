package containers

import (
	"testing"

	"github.com/ogudf/guilan/protocol"
)

func TestGrindExperience(t *testing.T) {
	st, s, mine := table("grindstone")
	a := item("iron_sword", 1)
	a.Enchants = []protocol.Enchant{{ID: "sharpness", Level: 3}, {ID: "vanishing_curse", Level: 1}}
	st.items[slotFirst] = a
	got, calls := 0, 0
	reward := func(n int) { got += n; calls++ }
	for range 2 {
		st.press(s, at(slotResult, modeShift, 0), mine, nil, reward)
	}
	if calls != 1 || got < 12 || got > 23 {
		t.Fatal(calls, got)
	}
}
