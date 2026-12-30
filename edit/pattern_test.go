package edit

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
	_ "github.com/ogudf/guilan/protocol/v755"
)

func TestPatternMaskRules(t *testing.T) {
	p, err := parsePattern("50%stone,50%oak_stairs[facing=east,half=top]", "")
	if err != nil || len(p.states) != 2 {
		t.Fatal(p, err)
	}
	if _, err := parsePattern("-1%stone", ""); err == nil {
		t.Error("negative weight accepted")
	}
	m, err := parseMask("!stone", "")
	if err != nil || m.match(mcdata.State("stone")) || !m.match(0) {
		t.Error("mask", err)
	}
	at := pos{X: 1, Y: 2, Z: 3}
	door := mcdata.State("oak_door")
	rules := []rule{
		{ID: 1, World: "*", Scope: scopeType, Block: "portas", Event: evClick, Action: actDeny},
		{ID: 2, World: "w", Scope: scopeBlock, Min: at, Max: at, Event: evClick, Action: actAllow},
		{ID: 3, World: "w", Scope: scopeType, Block: "portas", Event: evClick, Action: actOpen},
	}
	if v := decide(rules, "w", evClick, at, door); v.deny || !v.allow || len(v.actions) != 1 {
		t.Errorf("specific block: %+v", v)
	}
	if v := decide(rules, "w", evClick, pos{}, door); !v.deny {
		t.Errorf("type: %+v", v)
	}
}
