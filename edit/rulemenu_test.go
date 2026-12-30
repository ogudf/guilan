package edit

import (
	"strings"
	"testing"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/server"
)

func TestDescribeRule(t *testing.T) {
	r := rule{ID: 2, World: customPrefix + "arena", Scope: scopeRegion, Max: pos{X: 1, Y: 2, Z: 3}, Event: evStep,
		Action: actLaunch, Text: "x", Seconds: 3, At: &[3]float64{1, 2, 3}, Dest: "spawn"}
	if got, want := r.describe(), "#2 [arena] região 0 0 0 a 1 2 3: pisar -> lancar x 3s (1 2 3) spawn"; got != want {
		t.Errorf("got %q", got)
	}
	r = rule{World: allWorlds, Scope: scopeType, Block: "stone"}
	if !strings.Contains(r.describe(), "[todos] tipo stone") {
		t.Error(r.describe())
	}
}

func TestRuleMenu(t *testing.T) {
	f := newStudio(t)
	f.build()
	at := pos{X: 2, Y: 64}
	f.do(func(w *server.World) {
		f.m.ruleMenu(f.p, f.s, pos{Y: 90}) // air: nothing
		if f.shown() != "" {
			t.Error("menu for air")
		}
		f.m.ruleMenu(f.p, f.s, at)
		f.press(9)  // allow
		f.press(12) // open for 3 s
		f.press(18) // launch up
		if n := len(f.m.rules.list()); n != 3 {
			t.Error("rules", n)
		}
		for scope := range ruleScopes {
			r, ok := f.m.ruleTarget(f.p, f.s, scope, at)
			name := mcdata.BlockName(w.Block(at))
			if !ok || scope == 2 && r.Block != name || scope == 3 && r.World != allWorlds || scope == 4 && r.Block != "*" {
				t.Errorf("scope %d: %+v", scope, r)
			}
		}
		f.press(0)
		f.press(1)
		if f.s.draft != (draft{1, 1}) {
			t.Error(f.s.draft)
		}
		f.press(27)
		f.press(0) // remove the first of the list
		if n := len(f.m.rules.list()); n != 2 {
			t.Error("rules", n)
		}
		f.m.ruleMenu(f.p, f.s, at)
		f.press(28)
		if n := len(f.m.rules.list()); n != 0 {
			t.Error("rules of the block kept", n)
		}
	})
}
