package all

import (
	"bytes"
	"testing"

	"github.com/ogudf/guilan/protocol"
)

// From 1.20.3 (765) HideNumbers must change the objective; before it cannot.
func TestHideScoreNumbers(t *testing.T) {
	for _, v := range protocol.Versions() {
		c, _ := protocol.NewCodec(v)
		encode := func(hide bool) []byte {
			out, err := c.Encode(protocol.StatePlay, &protocol.ScoreboardObjective{Name: "o", Title: protocol.T("t"), HideNumbers: hide})
			if err != nil {
				t.Fatalf("%d: %v", v, err)
			}
			return bytes.Join(out, nil)
		}
		if changed := !bytes.Equal(encode(false), encode(true)); changed != (v >= 765) {
			t.Errorf("%d: changed = %v", v, changed)
		}
	}
}
